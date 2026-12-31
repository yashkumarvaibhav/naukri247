package tech.naukri247.accounts;

import java.sql.ResultSet;
import java.sql.SQLException;
import java.time.OffsetDateTime;

/** The companion view owns source selection, including creation-day reclassification. */
record Publication(
    String kind, String source, String value, String precision, boolean approximate) {
  // Keep this a set join. In particular, never run creation_clusters once per candidate.
  // YYYY, YYYY-MM and YYYY-MM-DD compare as prefixes with zero for absent components.
  // Two disjoint numeric ranges retain the old opaque cursor grammar at microsecond precision.
  static final long VERSION = 10_000_000_000_000_000L;
  // Reject a mislabeled edit as well as respecting the private legacy exclusions in 048.
  static final String EDIT_SOURCE =
      "(^|[._:/ -])(last[_ -]?)?(date[_ -]?)?(updated|modified|edit|edited)"
          + "([_ -]?(at|on|date|time|gmt))?($|[.+:/ -])";

  // A literal day can be encoded as UTC midnight after discovery in India. Only
  // instants and legacy stamps are comparable with the discovery clock itself.
  private static final String PROJECTION_SQL =
      """
       (
         SELECT id, date_kind, date_source, date_value, date_period, date_precision, approximate,
                first_seen_at AS discovery, NOT accepted AS use_discovery,
                CASE WHEN confirmed AND posted_within_eligible THEN effective_posted_at END AS posting,
                confirmed AND newness_eligible AS can_notify,
                CASE WHEN confirmed AND freshness_eligible THEN
                  20000000000000000 + (extract(epoch FROM effective_posted_at)*1000000)::bigint
                ELSE 10000000000000000 + CASE WHEN accepted AND date_period IS NOT NULL
                  THEN rpad(replace(date_period,'-',''),8,'0')::bigint
                  ELSE extract(year FROM evidence_day)::bigint*10000
                     + extract(month FROM evidence_day)::bigint*100 + extract(day FROM evidence_day)::bigint
                  END
                END AS publication_order
         FROM (
           SELECT checked.*,
                  accepted AND date_kind='posted' AND NOT approximate AND NOT creation_cluster
                    AND date_precision IN ('day','instant','unknown')
                    AND effective_posted_at IS NOT NULL AS confirmed,
                  CASE WHEN accepted THEN date_value ELSE seen_day END AS evidence_day
           FROM (
             SELECT facts.*,
                    (NOT after_first_seen AND date_kind IN ('posted','online_since')
                     AND date_source <> 'first_seen_at'
                     AND length(btrim(date_source)) BETWEEN 1 AND 256
                     AND (date_source='legacy.posted_at' OR date_source !~* '%s')
                     AND CASE
                       WHEN date_precision IN ('year','month') THEN
                         effective_posted_at IS NULL AND date_value IS NULL
                         AND (approximate OR date_kind='posted')
                         AND left(date_period,4) <> '0000'
                         AND date_period <= to_char(seen_day,'YYYY-MM')
                         AND CASE WHEN date_precision='year' THEN date_period ~ '^[0-9]{4}$'
                                  ELSE date_period ~ '^[0-9]{4}-(0[1-9]|1[0-2])$' END
                       WHEN approximate THEN date_precision IN ('day','week')
                         AND effective_posted_at IS NULL AND date_value <= seen_day
                       WHEN date_kind='online_since' THEN
                         date_precision IN ('instant','day') AND date_value <= seen_day
                       WHEN date_precision='day' THEN
                         date_value=(effective_posted_at AT TIME ZONE 'UTC')::date AND date_value <= seen_day
                       ELSE date_precision IN ('instant','unknown') AND effective_posted_at <= first_seen_at
                         AND date_value=(effective_posted_at AT TIME ZONE 'Asia/Kolkata')::date
                     END) IS TRUE AS accepted
             FROM (
               SELECT %s,date_kind,date_source,date_value,date_period,date_precision,approximate,
                      first_seen_at,after_first_seen,creation_cluster,effective_posted_at,
                      posted_within_eligible,freshness_eligible,newness_eligible,
                      (first_seen_at AT TIME ZONE 'Asia/Kolkata')::date AS seen_day
               %s
             ) facts%s
           ) checked
         ) evidence
       ) dates
      """;

  private static String projection(String fence) {
    return PROJECTION_SQL.formatted(EDIT_SOURCE, "id", "FROM jobs.published_job_dates", fence);
  }

  static final String PROJECTION = projection("");

  // Ranking already scans the whole companion. Keep PostgreSQL from pulling up
  // checked and repeating accepted in posting and the order key. Leave keyed reads
  // unfenced so their ID restrictions can still reach the publication view.
  static final String RANKING_KEYS =
      "SELECT id,posting,publication_order FROM " + projection(" OFFSET 0");

  static final String OPENING_KEYS =
      "SELECT id,posting,date_value,discovery FROM " + projection(" OFFSET 0");

  // Compute one key per distinct set of browse inputs before expanding the IDs.
  // Notification eligibility is unused here. OFFSET 0 keeps expansion after projection.
  static final String BROWSE_KEYS =
      """
      SELECT unnest(d.ids) AS id,p.* FROM (
        SELECT array_agg(id) AS ids,date_kind,date_source,date_value,date_period,date_precision,
               approximate,first_seen_at,after_first_seen,creation_cluster,effective_posted_at,
               posted_within_eligible,freshness_eligible,NULL::boolean AS newness_eligible
        FROM jobs.published_job_dates
        GROUP BY date_kind,date_source,date_value,date_period,date_precision,approximate,
                 first_seen_at,after_first_seen,creation_cluster,effective_posted_at,
                 posted_within_eligible,freshness_eligible
      ) d CROSS JOIN LATERAL (
      SELECT publication_order,CASE WHEN posting IS NOT NULL THEN date_value END AS verified,
             (discovery AT TIME ZONE 'Asia/Kolkata')::date AS discovered FROM %s OFFSET 0) p
      """
          .formatted(PROJECTION_SQL.formatted(EDIT_SOURCE, "NULL::bigint AS id", "", " OFFSET 0"));

  // A written day cannot establish publication after a checkpoint on that same day.
  // Compare in India before considering the ID and original discovery window.
  static final String NEW_POST =
      """
       can_notify AND discovery > ? AND
       CASE WHEN date_precision='day' THEN date_value > (?::timestamptz AT TIME ZONE 'Asia/Kolkata')::date
            ELSE posting > ? END
      """;
  static final String JOIN = " JOIN " + PROJECTION + " USING (id) ";
  static final String COLUMNS =
      "posting,date_kind,date_source,date_value,date_period,date_precision,approximate,discovery,use_discovery";
  static final String ORDER = " ORDER BY publication_order DESC, id DESC";

  static Publication read(ResultSet rs) throws SQLException {
    String kind = rs.getString("date_kind");
    if (kind == null) return null;
    if (rs.getBoolean("use_discovery")) {
      var seen = rs.getObject("discovery", OffsetDateTime.class);
      return new Publication(
          "first_seen",
          "first_seen_at",
          seen.atZoneSameInstant(java.time.ZoneId.of("Asia/Kolkata")).toLocalDate().toString(),
          "instant",
          false);
    }
    var date = rs.getObject("date_value", java.time.LocalDate.class);
    return new Publication(
        kind,
        rs.getString("date_source"),
        date == null ? rs.getString("date_period") : date.toString(),
        rs.getString("date_precision"),
        rs.getBoolean("approximate"));
  }
}
