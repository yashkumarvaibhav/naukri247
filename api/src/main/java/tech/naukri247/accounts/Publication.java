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
  static final String PROJECTION =
      """
       (
         SELECT id, date_kind, date_source, date_value, date_period, date_precision, approximate,
                first_seen_at AS discovery, after_first_seen,
                CASE WHEN confirmed AND posted_within_eligible THEN effective_posted_at END AS posting,
                confirmed AND newness_eligible AS can_notify,
                CASE WHEN confirmed AND freshness_eligible THEN
                  20000000000000000 + (extract(epoch FROM effective_posted_at)*1000000)::bigint
                ELSE 10000000000000000 + CASE WHEN date_value IS NULL AND date_period IS NOT NULL
                  THEN rpad(replace(date_period,'-',''),8,'0')::bigint
                  ELSE extract(year FROM evidence_day)::bigint*10000
                     + extract(month FROM evidence_day)::bigint*100 + extract(day FROM evidence_day)::bigint
                  END
                END AS publication_order
         FROM (
           SELECT id,date_kind,date_source,date_value,date_period,date_precision,approximate,
                  first_seen_at,after_first_seen,effective_posted_at,posted_within_eligible,
                  freshness_eligible,newness_eligible,
                  CASE WHEN after_first_seen OR date_value IS NULL
                       THEN (first_seen_at AT TIME ZONE 'Asia/Kolkata')::date ELSE date_value END AS evidence_day,
                  date_kind='posted' AND NOT approximate AND effective_posted_at IS NOT NULL
                    AND NOT after_first_seen AND NOT creation_cluster AS confirmed
           FROM jobs.published_job_dates
         ) evidence
       ) dates
      """;
  static final String JOIN = " JOIN " + PROJECTION + " USING (id) ";
  static final String COLUMNS =
      "posting,date_kind,date_source,date_value,date_period,date_precision,approximate,discovery,after_first_seen";
  static final String ORDER = " ORDER BY publication_order DESC, id DESC";

  static Publication read(ResultSet rs) throws SQLException {
    String kind = rs.getString("date_kind");
    if (kind == null) return null;
    if (rs.getBoolean("after_first_seen") || kind.equals("first_seen")) {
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
