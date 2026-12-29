package store_test

import (
	"slices"
	"strings"
	"testing"
)

func TestSharedPreviewEqualEdits(t *testing.T) {
	for _, key := range []string{"71204", "65bb14c68bf2a1c947b0d304"} {
		t.Run(key, func(t *testing.T) {
			runSharedStudy(t, sharedEditStudy(key))
		})
	}
}

func sharedEditStudy(nonUUID string) sharedStudy {
	jobs, keys := sharedJobs()
	const update = `"updatedAt":"` + sharedInstant + `"`
	for i := range jobs {
		jobs[i] = strings.Replace(jobs[i], `"createdAt":`, update+`,"createdAt":`, 1)
	}
	// Retain the non-UUID key in 047 as well. A missing lookup must not
	// masquerade as a refusal of an otherwise content-matched posting.
	jobs[8] = strings.Replace(jobs[8], keys[8], nonUUID, 1)
	keys[8] = nonUUID
	original := quillList(strings.Join(jobs, ","))

	// All four controls resolve to stored identities. The duplicate on
	// the stale source is present twice before ordinary list deduplication.
	const later = `"updatedAt":"2024-02-01T18:30:00.123457Z"`
	jobs[7] = strings.Replace(jobs[7], update, later, 1)
	id := func(i int) string { return `"id":"` + keys[i] + `"` }
	jobs[9] = strings.Replace(jobs[9], id(9), `"id":{"value":"`+keys[9]+`"}`, 1)
	jobs = append(jobs, jobs[10])
	list := func() string {
		rows := slices.Clone(jobs)
		slices.Reverse(rows[:7])
		return quillList(strings.Join(rows, ","))
	}
	review := list()

	// Leave four valid IDs. A differently spelled equal instant, a
	// flattened ID and a second UUID claim on a rejected object must
	// each fail independently, even though the ordinary reader finds
	// the original seven postings and their unchanged creation stamps.
	jobs[4] = strings.Replace(jobs[4], update, `"updatedAt":"2024-02-02T00:00:00.123456+05:30"`, 1)
	jobs[5] = strings.Replace(jobs[5], id(5), `"fields":{`+id(5)+`}`, 1)
	jobs = append(jobs, `{"metadata":{"node":{"postingId":"`+strings.ToUpper(keys[6])+`"}}}`)
	short := list()
	return sharedStudy{
		original: original, review: review, keys: keys, short: short,
		controls: [4]string{"shared_review", "shared_review", "shared_review", "duplicate"},
		changed: []string{
			strings.Replace(review, update, later, 1),
			strings.Replace(review, id(0), `"jobId":"`+keys[0]+`"`, 1),
			strings.Replace(review, later, `"updatedAt":"2024-02-03T00:00:00Z"`, 1),
			strings.Replace(review, `"jobs":[`, `"jobs":[{`+id(1)+`},`, 1),
			short,
		},
	}
}
