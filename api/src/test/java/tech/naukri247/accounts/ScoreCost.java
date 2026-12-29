package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.time.Instant;
import java.time.ZoneId;
import java.util.*;

/** Checks the two production ranking paths against the original HTTP fixture, after both budgets. */
final class ScoreCost {
  private final MatchingJobsRead read;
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
    this.read = read;
    this.scorer = scorer;
    this.user = user;
    this.profile = profile;
    this.inputs = inputs;
    this.cap = cap;
    prepared = scorer.prepare(profile, inputs.search().asOf());
    combined = read.points(prepared, inputs.search());
  }

  void compare(List<Map<String, Object>> originals) {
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
            Map.of("kind", "posted", "source", "legacy.posted_at", "value", day,
                "precision", "unknown", "approximate", false),
            card.get("publication"));
      }
    }
    for (boolean active : List.of(false, true)) {
      var where = read.filters(user, inputs.search(), profile, active);
      var ranking = new MatchingJobs.Ranking(scorer, prepared, inputs, active ? combined : null);
      var openings = new Matching.JobOpening[cap];
      int[] count = {0};
      MatchingJobsRead.Batch batch;
      try (var gate = SqlGate.counter("FROM jobs.published_matching_jobs JOIN publication_keys")) {
        batch =
            read.candidates(
                where,
                cap,
                active,
                (job, text) -> {
                  openings[count[0]++] = job;
                  ranking.add(job, text);
                });
        assertEquals(1, gate.seen());
        assertEquals(active, gate.statement().contains("text_version,job_level"));
        assertEquals(active, gate.statement().contains("role_labels"));
        assertTrue(gate.statement().contains(Publication.RANKING_KEYS));
        assertTrue(gate.statement().contains(Publication.ORDER));
      }
      assertTrue(batch.narrowed());
      assertEquals(cap, count[0]);
      var ranked = ranking.sorted();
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
        if (active && i < 5) assertTrue(Math.abs(row.score() - 67) <= 1);
        else assertEquals(active ? 37 : 85, (int) row.score());
      }
      var page = read.page(ids, 0, where, active);
      assertEquals(Jobs.PAGE + 1, page.size());
      for (int i = 0; i < page.size(); i++) {
        var live = page.get(i);
        assertEquals(i, live.position());
        assertEquals(openings[i], live.opening());
        assertEquals(evidence, live.card().get("publication"));
        assertEquals(posting.toString(), live.card().get("postedAt"));
        assertEquals(ranked.get(i).text(), live.text());
      }
    }
    System.out.println("SCORE COST verified 20000 ordered IDs and postings, scores and 21 live rows per arm");
  }
}
