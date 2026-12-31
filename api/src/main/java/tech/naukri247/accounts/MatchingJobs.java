package tech.naukri247.accounts;

import jakarta.annotation.PreDestroy;
import java.time.*;
import java.util.*;
import java.util.concurrent.*;
import org.springframework.stereotype.Service;
import org.springframework.transaction.support.TransactionTemplate;
import tools.jackson.databind.JsonNode;

/** On-demand ranking and private, single-process pagination. */
@Service
final class MatchingJobs {
  static final int CANDIDATE_CAP = 100_000;
  int candidateCap = CANDIDATE_CAP;
  static final int MAX_SNAPSHOTS = 64;
  static final int SNAPSHOTS_PER_USER = 4;
  static final Duration TTL = Duration.ofMinutes(30);
  private static final long BROWSE_WAIT_NANOS = Duration.ofMillis(200).toNanos();

  private final Jobs jobs;
  private final Profiles profiles;
  private final ProfileCatalog catalog;
  private final Matching scorer;
  private final MatchingJobsRead read;
  private final SearchPreferences searches;
  private final TransactionTemplate browseRead;
  private final Snapshots snapshots = new Snapshots();
  private final Semaphore active = new Semaphore(2);
  // One optional reader on the shared pool. The handoff never queues behind a slow JDBC call.
  private final ExecutorService browseScores =
      new ThreadPoolExecutor(
          1,
          1,
          0,
          TimeUnit.SECONDS,
          new SynchronousQueue<>(),
          Thread.ofPlatform().daemon().name("naukri247-browse-scores").factory());

  MatchingJobs(
      Jobs jobs,
      Profiles profiles,
      ProfileCatalog catalog,
      Matching scorer,
      MatchingJobsRead read,
      SearchPreferences searches) {
    this.jobs = jobs;
    this.profiles = profiles;
    this.catalog = catalog;
    this.scorer = scorer;
    this.read = read;
    this.searches = searches;
    browseRead = new TransactionTemplate(jobs.a.tx.getTransactionManager());
    browseRead.setReadOnly(true);
    // Bound JDBC statements even when the driver keeps running after the request stops waiting.
    browseRead.setTimeout(2);
  }

  record BrowseMatch(
      int percent,
      String band,
      boolean experienceUnverified,
      boolean experienceOutsideRange,
      String experience,
      String cardInformation,
      @com.fasterxml.jackson.annotation.JsonInclude(
              com.fasterxml.jackson.annotation.JsonInclude.Include.NON_NULL)
          Boolean judgeMoved) {}

  Map<Long, BrowseMatch> browseMatches(long user, Long[] ids) {
    if (ids.length == 0 || ids.length > Jobs.PAGE) return Map.of();
    var pageIds = ids.clone();
    long deadline = System.nanoTime() + BROWSE_WAIT_NANOS;
    Future<Map<Long, BrowseMatch>> result;
    try {
      result =
          browseScores.submit(
              () -> browseRead.execute(status -> scoreBrowse(user, pageIds, deadline)));
    } catch (RejectedExecutionException unavailable) {
      return Map.of();
    }
    try {
      var matches = result.get(deadline - System.nanoTime(), TimeUnit.NANOSECONDS);
      return System.nanoTime() - deadline < 0 ? matches : Map.of();
    } catch (InterruptedException interrupted) {
      result.cancel(true);
      Thread.currentThread().interrupt();
      return Map.of();
    } catch (TimeoutException timeout) {
      result.cancel(true);
      return Map.of();
    } catch (ExecutionException | CancellationException unavailable) {
      return Map.of();
    }
  }

  private Map<Long, BrowseMatch> scoreBrowse(long user, Long[] ids, long deadline) {
    if (System.nanoTime() - deadline >= 0) return Map.of();
    LocalDate today = LocalDate.ofInstant(jobs.a.clock.instant(), ZoneOffset.UTC);
    var profile = searches.matchingProfile(user, today);
    if (profile == null || System.nanoTime() - deadline >= 0) return Map.of();
    var query = searches.effectiveDefault(user, profile, today).search();
    var prepared = scorer.prepare(Matching.ProfileSignals.fromDocument(profile.document()), today);
    if (System.nanoTime() - deadline >= 0) return Map.of();
    var matches = new HashMap<Long, BrowseMatch>();
    var points = read.points(prepared, query);
    var judge = read.judge.load(user, points != null && points.combined(), prepared, query);
    for (var row : read.browseOpenings(ids, points != null, points != null && points.combined())) {
      var opening = row.opening();
      var score =
          scorer.scorePrepared(
              prepared, query, opening, JobVectors.Signal.of(points, opening.id(), row.text()));
      boolean outsideRange = score.experienceOutsideRange(query);
      String band = outsideRange ? Matching.band(Math.min(score.score(), 59)) : score.band();
      boolean moved = judge.moved(opening.id(), row.text(), Matching.bandRank(band));
      matches.put(
          opening.id(),
          new BrowseMatch(
              score.score(),
              moved ? "Good match" : band,
              !score.experienceVerified(),
              outsideRange,
              publicReasons(score.reasons(), query).experience(),
              Matching.cardInformation(opening, score),
              moved ? true : null));
    }
    read.judge.submit(user, profile.source(), judge, List.of(), null);
    return matches;
  }

  @PreDestroy
  void stopBrowseScoring() {
    browseScores.shutdownNow();
  }

  Page search(long user, JsonNode filters, String cursor) {
    jobs.admit("matching:" + user, Jobs.LIST_PER_MINUTE);
    if (!active.tryAcquire()) throw new ApiError(429, "too_many_searches", 1);
    try {
      return searchAdmitted(user, filters, cursor);
    } finally {
      active.release();
    }
  }

  private Page searchAdmitted(long user, JsonNode filters, String cursor) {
    Instant now = jobs.a.clock.instant();
    Position position = cursor == null ? null : position(cursor, user);
    Snapshot snapshot = position == null ? null : snapshots.get(position.key, now);
    if (snapshot != null && (snapshot.user != user || position.index >= snapshot.ids.length))
      throw invalidCursor();

    var profilesFound =
        jobs.a.db.query(
            "SELECT version, document::text,"
                + MatchJudge.DEFAULT_VERSION
                + " FROM app.profiles p WHERE user_id=?",
            (rs, i) ->
                new Saved(rs.getLong(1), Profiles.JSON.readTree(rs.getString(2)), rs.getLong(3)),
            user);
    Saved saved = profilesFound.isEmpty() ? null : profilesFound.getFirst();
    if (snapshot != null && (saved == null || saved.version != snapshot.profileVersion))
      throw new ApiError(409, "matching_profile_changed");
    if (saved == null) throw new ApiError(409, "matching_profile_required");
    LocalDate asOf = snapshot == null ? LocalDate.ofInstant(now, ZoneOffset.UTC) : snapshot.asOf;
    if (!Profiles.readyForMatching(saved.doc)) throw new Profiles.SkillsRequired();
    var computed = profiles.computed(saved.doc, asOf);

    var inputs =
        MatchingFilters.parse(
            filters,
            saved.doc.path("preferences"),
            ((Number) computed.get("effectiveYears")).doubleValue(),
            asOf,
            catalog);
    String filterKey =
        jobs.a.crypto.mac("matching-filters:" + Profiles.JSON.writeValueAsString(inputs));
    if (snapshot != null && !Crypto.equal(filterKey, snapshot.filterKey))
      throw new ApiError(409, "matching_filters_changed");

    var query = inputs.search();
    var person = Matching.ProfileSignals.fromDocument(saved.doc);
    var prepared = scorer.prepare(person, query.asOf());
    // Pin the policy before constructing even the first SQL predicate. A continuation uses
    // its original scale even if a refresh has paused or resumed scoring since the ranking.
    var points = snapshot == null ? read.points(prepared, query) : null;
    boolean combined = snapshot == null ? points != null && points.combined() : snapshot.combined();
    var where = read.filters(user, query, person, combined);
    var judge = read.judge.load(user, combined, prepared, query);
    if (snapshot == null) {
      jobs.admit("matching-rank:" + user, 8);
      String key = jobs.a.crypto.token();
      snapshot =
          rank(
              user,
              new MatchJudge.Source(saved.version, saved.preference),
              inputs,
              filterKey,
              prepared,
              where,
              now,
              points,
              judge);
      Page page = page(snapshot, key, 0, prepared, query, where, false, judge);
      if (page.next != null) snapshots.put(key, snapshot, now);
      return page;
    }

    read.judge.submit(
        user, new MatchJudge.Source(saved.version, saved.preference), judge, List.of(), null);
    return page(
        snapshot,
        position.key,
        position.index,
        prepared,
        query,
        where,
        read.newJobs(where, snapshot.seenThrough),
        judge);
  }

  private Snapshot rank(
      long user,
      MatchJudge.Source source,
      MatchingFilters inputs,
      String filterKey,
      Matching.PreparedSkills prepared,
      MatchingJobsRead.Where where,
      Instant now,
      JobVectors.Points signals,
      MatchJudge.Decision judge) {
    var query = inputs.search();
    var ranking = new Ranking(scorer, prepared, inputs, signals);
    boolean moved = signals != null;
    var batch = read.candidates(where, candidateCap, moved, ranking::add);
    ranking.review(read.judge, user, source, judge, null);
    var siblings = new BitSet();
    var ranked = jobs.a.openings.ranked(jobs.read, user).arrange(ranking.sorted(), siblings);
    long[] ids = new long[ranked.size()];
    // MA-14 always recomputes the card, so its three bytes can all hold the cosine.
    byte[] scores = where.combined ? null : new byte[ranked.size()];
    byte[] bands = where.combined ? null : new byte[ranked.size()];
    byte[] points = moved ? new byte[ranked.size() * (where.combined ? 3 : 1)] : null;
    long[] texts = moved ? new long[ranked.size()] : null;
    for (int i = 0; i < ranked.size(); i++) {
      var row = ranked.get(i);
      ids[i] = row.id;
      if (where.combined) {
        ScoringF.store(points, i, row.signal.cosine());
      } else {
        scores[i] = row.score;
        bands[i] = (byte) row.band;
        if (moved) points[i] = (byte) row.signal.points();
      }
      if (moved) texts[i] = row.text;
    }
    return new Snapshot(
        user,
        source.profile(),
        filterKey,
        query.asOf(),
        batch.seenThrough(),
        now,
        ids,
        scores,
        bands,
        points,
        texts,
        batch.narrowed(),
        ranking.showMore,
        siblings);
  }

  private Page page(
      Snapshot snapshot,
      String key,
      int start,
      Matching.PreparedSkills prepared,
      Matching.SearchQuery query,
      MatchingJobsRead.Where where,
      boolean newJobs,
      MatchJudge.Decision judge) {
    var live = read.page(snapshot.ids, start, where, snapshot.points != null, snapshot.siblings);
    var cards = new ArrayList<Map<String, Object>>();
    int end = Math.min(Jobs.PAGE, live.size());
    for (int i = 0; i < end; i++) {
      var job = live.get(i);
      var current =
          scorer.scorePrepared(
              prepared, query, job.opening(), snapshot.signal(job.position(), job.text()));
      boolean currentFacts =
          where.combined
              || read.labels.enabled()
              || (snapshot.texts != null && snapshot.texts[job.position()] != job.text());
      int score = currentFacts ? current.score() : snapshot.scores[job.position()];
      var card = job.card();
      var labels = job.opening().subdomains();
      card.put("subdomains", labels);
      if (where.combined || read.labels.enabled()) {
        var fields = read.labels.fields(labels, List.of());
        if (!fields.isEmpty()) card.put("domains", fields);
      }
      card.put("workMode", job.opening().workMode().isEmpty() ? null : job.opening().workMode());
      card.put("pay", job.pay());
      card.put("stipend", job.stipend());
      card.put("matchPercent", score);
      int band = currentFacts ? Matching.bandRank(current.band()) : snapshot.bands[job.position()];
      if (!current.experienceVerified()) band = Math.max(band, Matching.bandRank("Possible match"));
      if (judge.moved(job.opening().id(), job.text(), band)) {
        band = Matching.bandRank("Good match");
        card.put("judgeMoved", true);
      }
      card.put("band", Matching.bandAt(band));
      card.put("cardInformation", Matching.cardInformation(job.opening(), current));
      card.put("experienceUnverified", !current.experienceVerified());
      // A listing can be edited during paging. Only explain a score supported by its current facts.
      card.put(
          "reasons", current.score() == score ? publicReasons(current.reasons(), query) : null);
      cards.add(card);
    }
    String next =
        live.size() > Jobs.PAGE
            ? cursor(
                new Position(key, snapshot.siblings.nextClearBit(live.get(end - 1).position() + 1)),
                snapshot.user)
            : null;
    return new Page(
        cards,
        next,
        snapshot.ids.length - snapshot.siblings.cardinality(),
        snapshot.siblings.isEmpty() ? null : snapshot.ids.length,
        snapshot.narrowed,
        snapshot.hasShowMore,
        newJobs,
        snapshot.createdAt.toString());
  }

  private static Matching.Reasons publicReasons(
      Matching.Reasons reasons, Matching.SearchQuery query) {
    // Show the employer range and fit without revealing search years derived from the profile.
    String experience =
        reasons
            .experience()
            .replace("your " + Matching.searchYears(query), "your search")
            .replaceFirst("(?m), [0-9]+ years? outside your search\\.$", ", outside your search.");
    String location = reasons.location().replace("; you're open to relocate", "");
    return new Matching.Reasons(
        reasons.matchedSkills(), reasons.missingSkills(), experience, location, reasons.role());
  }

  private String cursor(Position position, long user) {
    String payload = position.key + "." + position.index;
    return payload + "." + signature(payload, user);
  }

  private Position position(String raw, long user) {
    if (!raw.matches("[A-Za-z0-9_-]{43}\\.[1-9][0-9]{0,4}\\.[A-Za-z0-9_-]{43}"))
      throw invalidCursor();
    int dot = raw.lastIndexOf('.');
    String payload = raw.substring(0, dot);
    if (!Crypto.equal(signature(payload, user), raw.substring(dot + 1))) throw invalidCursor();
    int split = payload.indexOf('.');
    return new Position(
        payload.substring(0, split), Integer.parseInt(payload.substring(split + 1)));
  }

  private String signature(String payload, long user) {
    return jobs.a.crypto.mac("matching-cursor:" + user + ":" + payload);
  }

  private static ApiError invalidCursor() {
    return new ApiError(400, "invalid_cursor");
  }

  record Page(
      List<Map<String, Object>> jobs,
      String next,
      int snapshotCount,
      @com.fasterxml.jackson.annotation.JsonInclude(
              com.fasterxml.jackson.annotation.JsonInclude.Include.NON_NULL)
          Integer openingTotal,
      boolean narrowed,
      boolean hasShowMore,
      boolean newJobsAvailable,
      String snapshotAt) {}

  private record Saved(long version, JsonNode doc, long preference) {}

  /** {@code text} is the full version of the text the points belong to. */
  record Ranked(long id, byte score, int band, JobVectors.Signal signal, long text) {}

  /**
   * Feed candidates in SQL order (publication evidence, then descending ID) before the stable sort.
   */
  static final class Ranking {
    private final Matching.RankingScorer scorer;
    private final MatchingFilters inputs;
    private final JobVectors.Points points;
    private final List<Ranked> ranked = new ArrayList<>();
    private boolean showMore;

    /** Without points every job keeps its rule-based score. */
    Ranking(
        Matching scorer,
        Matching.PreparedSkills prepared,
        MatchingFilters inputs,
        JobVectors.Points points) {
      this.scorer = scorer.new RankingScorer(prepared, inputs.search());
      this.inputs = inputs;
      this.points = points;
    }

    void add(Matching.JobOpening opening, long text) {
      var query = inputs.search();
      var moved = JobVectors.Signal.of(points, opening.id(), text);
      var score = scorer.rank(opening, moved);
      if (query.minimumMatchPercent() != null && score.score() < query.minimumMatchPercent())
        return;
      int band = Matching.bandRank(score.band());
      if (!inputs.showMore() && band == Matching.bandRank("Show more")) {
        showMore = true;
        return;
      }
      // Only Best match compares the pre-cap percentage. Combined cards always rescore.
      ranked.add(new Ranked(opening.id(), (byte) score.rankPercent(), band, moved, text));
    }

    void review(
        MatchJudge service,
        long user,
        MatchJudge.Source source,
        MatchJudge.Decision decision,
        java.sql.Timestamp refresh) {
      if (decision == MatchJudge.Decision.OFF) return;
      var needs = new ArrayList<MatchJudge.Need>();
      for (int i = 0; i < ranked.size(); i++) {
        var row = ranked.get(i);
        if (row.band != 0) continue;
        if (decision.moved(row.id, row.text, row.band)) {
          ranked.set(
              i,
              new Ranked(row.id, row.score, Matching.bandRank("Good match"), row.signal, row.text));
        } else if (decision.missing(row.id, row.text)) {
          needs.add(new MatchJudge.Need(new MatchJudge.Job(row.id, row.text), row.score));
        }
      }
      service.submit(user, source, decision, needs, refresh);
    }

    List<Ranked> sorted() {
      Comparator<Ranked> order = Comparator.comparingInt(Ranked::band);
      if (MatchingFilters.BEST_MATCH.equals(inputs.sort()))
        order = order.thenComparing(Comparator.comparingInt(Ranked::score).reversed());
      ranked.sort(order);
      return ranked;
    }
  }

  private record Position(String key, int index) {}

  record Snapshot(
      long user,
      long profileVersion,
      String filterKey,
      LocalDate asOf,
      MatchingJobsRead.Watermark seenThrough,
      Instant createdAt,
      long[] ids,
      byte[] scores,
      byte[] bands,
      byte[] points,
      long[] texts,
      boolean narrowed,
      boolean hasShowMore,
      BitSet siblings) {
    Snapshot(
        long user,
        long profileVersion,
        String filterKey,
        LocalDate asOf,
        MatchingJobsRead.Watermark seenThrough,
        Instant createdAt,
        long[] ids,
        byte[] scores,
        byte[] bands,
        byte[] points,
        long[] texts,
        boolean narrowed,
        boolean hasShowMore) {
      this(
          user,
          profileVersion,
          filterKey,
          asOf,
          seenThrough,
          createdAt,
          ids,
          scores,
          bands,
          points,
          texts,
          narrowed,
          hasShowMore,
          new BitSet());
    }

    boolean combined() {
      return scores == null;
    }

    JobVectors.Signal signal(int index, long text) {
      if (texts == null) return JobVectors.Signal.PLAIN;
      boolean same = texts[index] == text;
      if (combined())
        return new JobVectors.Signal(0, true, same ? ScoringF.restore(points, index) : Double.NaN);
      return new JobVectors.Signal(same ? points[index] : 0, false, Double.NaN);
    }
  }

  /**
   * Private process memory. Up to 64 lists share 1,280,000 entries of one long and two bytes. With
   * matching by meaning one byte for the points and one long for the text version come on top.
   * Account, version, and filter MAC stay internal. No profile documents, cards, or explanations.
   */
  static final class Snapshots {
    static final int MAX_ENTRIES = 1_280_000;
    private final SequencedMap<String, Snapshot> entries = new LinkedHashMap<>();

    synchronized Snapshot get(String key, Instant now) {
      discardExpired(now);
      Snapshot value = entries.get(key);
      if (value == null) throw new ApiError(410, "matching_snapshot_expired");
      return value;
    }

    synchronized void put(String key, Snapshot snapshot, Instant now) {
      discardExpired(now);
      var owned =
          entries.entrySet().stream()
              .filter(entry -> entry.getValue().user == snapshot.user)
              .map(Map.Entry::getKey)
              .toList();
      if (owned.size() >= SNAPSHOTS_PER_USER) entries.remove(owned.getFirst());
      int total = snapshot.ids.length;
      for (var value : entries.values()) total += value.ids.length;
      while (entries.size() >= MAX_SNAPSHOTS || total > MAX_ENTRIES) {
        total -= entries.pollFirstEntry().getValue().ids.length;
      }
      entries.put(key, snapshot);
    }

    private void discardExpired(Instant now) {
      entries
          .values()
          .removeIf(
              value ->
                  !now.isBefore(value.createdAt.plus(TTL))
                      || !Jobs.istDay(now).equals(Jobs.istDay(value.createdAt)));
    }
  }
}
