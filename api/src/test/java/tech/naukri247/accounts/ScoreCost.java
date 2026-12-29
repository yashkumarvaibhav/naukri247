package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.time.Instant;
import java.time.ZoneId;
import java.util.*;

/**
 * Checks the two production ranking paths against the original HTTP fixture, after both budgets.
 */
final class ScoreCost {
  private final Matching scorer;
  private final long user;
  private final Matching.ProfileSignals profile;
  private final MatchingFilters inputs;
  private final Matching.PreparedSkills prepared;
  private final JobVectors.Points combined;
  private final int cap;

  ScoreCost(
      MatchingJobsRead read,
      Matching scorer,
      long user,
      Matching.ProfileSignals profile,
      MatchingFilters inputs,
      int cap) {
    this.scorer = scorer;
    this.user = user;
    this.profile = profile;
    this.inputs = inputs;
    this.cap = cap;
    prepared = scorer.prepare(profile, inputs.search().asOf());
    combined = read.points(prepared, inputs.search());
  }

  void compare(List<Map<String, Object>> originals, MatchingJobsRead read) {
    assertNotNull(combined);
    assertTrue(combined.combined());
    assertFalse(read.labels.enabled());
    assertFalse(read.judge.enabled(user));
    assertEquals(14, originals.size());
    var first = JobsIntegrationTest.jobs(originals.getFirst()).getFirst();
    var posting = Instant.parse((String) first.get("postedAt"));
    var day = posting.atZone(ZoneId.of("Asia/Kolkata")).toLocalDate().toString();
    var evidence = new Publication("posted", "legacy.posted_at", day, "unknown", false);
    for (var original : originals) {
      var cards = JobsIntegrationTest.jobs(original);
      assertEquals(Jobs.PAGE, cards.size());
      for (int i = 0; i < cards.size(); i++) {
        var card = cards.get(i);
        assertEquals(String.valueOf(120005 - i), card.get("slug"));
        assertEquals(posting.toString(), card.get("postedAt"));
        assertEquals(
            Map.of(
                "kind",
                "posted",
                "source",
                "legacy.posted_at",
                "value",
                day,
                "precision",
                "unknown",
                "approximate",
                false),
            card.get("publication"));
      }
    }
    var timer = new ScoreQueryClock(read);
    for (int round = 0; round < 14; round++) {
      boolean active = round % 2 == 1;
      var where = read.filters(user, inputs.search(), profile, active);
      var ranking = new MatchingJobs.Ranking(scorer, prepared, inputs, active ? combined : null);
      var openings = new Matching.JobOpening[cap];
      int[] count = {0};
      MatchingJobsRead.Batch batch;
      long scan;
      try (var gate = SqlGate.counter("FROM jobs.published_matching_jobs JOIN publication_keys")) {
        long start = System.nanoTime();
        batch =
            read.candidates(
                where,
                cap,
                active,
                (job, text) -> {
                  timer.add(ranking, job, text);
                  openings[count[0]++] = job;
                });
        scan = System.nanoTime() - start;
        assertEquals(1, gate.seen());
        assertEquals(active, gate.statement().contains("text_version,job_level"));
        assertEquals(active, gate.statement().contains("role_labels"));
        assertTrue(gate.statement().contains(Publication.RANKING_KEYS));
        assertTrue(gate.statement().contains(Publication.ORDER));
      }
      assertTrue(batch.narrowed());
      assertEquals(cap, count[0]);
      long start = System.nanoTime();
      var ranked = ranking.sorted();
      long sort = System.nanoTime() - start;
      assertEquals(cap, ranked.size());
      long[] ids = new long[cap];
      // 100003 is five days older. All retained postings tie down to the microsecond.
      for (int i = 0; i < cap; i++) {
        assertEquals(120005L - i, openings[i].id());
        assertEquals(posting, openings[i].postedAt());
        assertEquals(active ? 2.4 : null, openings[i].jobLevel());
        var row = ranked.get(i);
        ids[i] = row.id();
        assertEquals(openings[i].id(), ids[i]);
        assertEquals(active, row.signal().combined());
        assertEquals(active, Double.isFinite(row.signal().cosine()));
        if (active && i < 5) assertTrue(Math.abs(row.score() - 67) <= 1);
        else assertEquals(active ? 37 : 85, (int) row.score());
      }
      start = System.nanoTime();
      var page = read.page(ids, 0, where, active);
      long pageRead = System.nanoTime() - start;
      assertEquals(Jobs.PAGE + 1, page.size());
      var rescored = new int[Jobs.PAGE];
      start = System.nanoTime();
      for (int i = 0; i < Jobs.PAGE; i++) {
        var opening = page.get(i).opening();
        var signal = ranked.get(i).signal();
        rescored[i] = scorer.scorePrepared(prepared, inputs.search(), opening, signal).score();
      }
      long rescore = System.nanoTime() - start;
      var original = JobsIntegrationTest.jobs(originals.get(round));
      for (int i = 0; i < page.size(); i++) {
        if (i < Jobs.PAGE)
          assertEquals(((Number) original.get(i).get("matchPercent")).intValue(), rescored[i]);
        var live = page.get(i);
        assertEquals(i, live.position());
        assertEquals(openings[i], live.opening());
        assertEquals(evidence, live.card().get("publication"));
        assertEquals(posting.toString(), live.card().get("postedAt"));
        assertEquals(ranked.get(i).text(), live.text());
      }
      timer.report(round, cap, scan, sort, pageRead, rescore);
      timer.explain(round, read.filters(user, inputs.search(), profile, active), cap);
    }
    System.out.println(
        "SCORE COST verified 20000 ordered IDs and postings, scores and 21 live rows per arm");
  }
}
