package store

import (
	"bytes"
	"context"
	"fmt"
	"sync"
	"testing"
	"time"
)

// waitForJobLock returns once another session queues for the job-write lock.
func waitForJobLock(t *testing.T, s *Store) {
	t.Helper()
	for range 200 {
		var waiting bool
		if err := s.pool.QueryRow(context.Background(), `SELECT EXISTS (SELECT 1 FROM pg_locks
			WHERE locktype = 'advisory' AND classid = 247 AND objid = 13 AND NOT granted)`).Scan(&waiting); err != nil {
			t.Fatal(err)
		}
		if waiting {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatal("the second writer did not wait for the job-write lock")
}

// A reader remembers the highest revision it saw. A lower one that commits later would be lost
// for it. The writer that comes second must therefore get its number after the first commit.
func TestVectorRevisionsAppearInCommitOrder(t *testing.T) {
	ctx := context.Background()

	t.Run("crawl first, command second", func(t *testing.T) {
		s := testStore(t)
		vectorBoard(t, s, 2)
		fillVectors(t, s, 1)
		texts, err := s.VectorTexts(ctx, []int64{2})
		if err != nil {
			t.Fatal(err)
		}
		crawl, err := s.pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = crawl.Rollback(ctx) }()
		if err := lockJobWrites(ctx, crawl); err != nil {
			t.Fatal(err)
		}
		if _, err := crawl.Exec(ctx, `UPDATE jobs.jobs SET title = 'Backend Engineer' WHERE id = 1`); err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func() {
			_, err := s.SaveVectors(ctx, testModel, testRecipe, []JobVector{{ID: 2, Hash: texts[0].Hash, Vector: vectorOf(2)}})
			done <- err
		}()
		waitForJobLock(t, s)
		seen := readVectors(t, s, 0)
		if err := crawl.Commit(ctx); err != nil {
			t.Fatal(err)
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		checkSecondWriterIsHigher(t, s, seen, 1, 2)
	})

	t.Run("command first, crawl second", func(t *testing.T) {
		s := testStore(t)
		in := vectorBoard(t, s, 2)
		fillVectors(t, s, 1)
		texts, err := s.VectorTexts(ctx, []int64{2})
		if err != nil {
			t.Fatal(err)
		}
		command, err := s.pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = command.Rollback(ctx) }()
		if n, err := writeVectors(ctx, command, testModel, testRecipe, []JobVector{{ID: 2, Hash: texts[0].Hash, Vector: vectorOf(2)}}); err != nil || n != 1 {
			t.Fatalf("write: %d %v", n, err)
		}
		done := make(chan error, 1)
		go func() {
			in.Postings[0].Title = "Backend Engineer"
			_, err := s.ApplyBoard(ctx, in)
			done <- err
		}()
		waitForJobLock(t, s)
		seen := readVectors(t, s, 0)
		if err := command.Commit(ctx); err != nil {
			t.Fatal(err)
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		checkSecondWriterIsHigher(t, s, seen, 2, 1)
	})
}

func checkSecondWriterIsHigher(t *testing.T, s *Store, seen map[int64]vectorRow, first, second int64) {
	t.Helper()
	var highest int64
	for _, row := range seen {
		highest = max(highest, row.revision)
	}
	news := readVectors(t, s, highest)
	if len(news) != 2 {
		t.Fatalf("a reader at %d sees %d of 2 changes", highest, len(news))
	}
	if news[first].revision >= news[second].revision {
		t.Errorf("first writer %d, second writer %d", news[first].revision, news[second].revision)
	}
}

// Crawls, the command and a reader run at the same time. The reader only ever asks for higher
// revisions and must still end with exactly what the table holds.
func TestVectorReaderMissesNothingUnderConcurrentWrites(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	const jobs = 30
	in := vectorBoard(t, s, jobs)
	fillVectors(t, s, 1)

	stop := make(chan struct{})
	var writers, reader sync.WaitGroup
	writers.Add(2)
	go func() {
		defer writers.Done()
		for round := range 25 {
			for i := round % 3; i < jobs; i += 3 {
				in.Postings[i].Title = fmt.Sprintf("Engineer %d-%d", i, round)
			}
			if _, err := s.ApplyBoard(ctx, in); err != nil {
				t.Error(err)
				return
			}
		}
	}()
	go func() {
		defer writers.Done()
		for round := range 40 {
			ids, err := s.PendingVectors(ctx, testModel, testRecipe)
			if err != nil {
				t.Error(err)
				return
			}
			texts, err := s.VectorTexts(ctx, ids)
			if err != nil {
				t.Error(err)
				return
			}
			var vectors []JobVector
			for _, text := range texts {
				vectors = append(vectors, JobVector{ID: text.ID, Hash: text.Hash, Vector: vectorOf(byte(round + 2))})
			}
			if _, err := s.SaveVectors(ctx, testModel, testRecipe, vectors); err != nil {
				t.Error(err)
				return
			}
		}
	}()
	memory := map[int64][]byte{}
	var highest int64
	read := func() {
		rows, err := s.pool.Query(ctx, `SELECT job_id, revision, vector FROM jobs.published_job_vectors
			WHERE revision > $1 ORDER BY revision`, highest)
		if err != nil {
			t.Error(err)
			return
		}
		defer rows.Close()
		for rows.Next() {
			var id, revision int64
			var vector []byte
			if err := rows.Scan(&id, &revision, &vector); err != nil {
				t.Error(err)
				return
			}
			memory[id], highest = vector, revision
		}
		if err := rows.Err(); err != nil {
			t.Error(err)
		}
	}
	reader.Add(1)
	go func() {
		defer reader.Done()
		for {
			select {
			case <-stop:
				return
			default:
				read()
			}
		}
	}()
	writers.Wait()
	close(stop)
	reader.Wait()
	read()
	table := readVectors(t, s, 0)
	if len(table) != jobs || len(memory) != jobs {
		t.Fatalf("table %d, reader %d", len(table), len(memory))
	}
	for id, row := range table {
		if !bytes.Equal(memory[id], row.vector) || (memory[id] == nil) != (row.vector == nil) {
			t.Errorf("the reader missed the last change of job %d", id)
		}
	}
}
