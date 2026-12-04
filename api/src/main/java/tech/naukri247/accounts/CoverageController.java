package tech.naukri247.accounts;

import java.sql.ResultSet;
import java.sql.SQLException;
import java.time.OffsetDateTime;
import java.util.*;
import javax.sql.DataSource;
import org.springframework.dao.DataAccessException;
import org.springframework.http.ResponseEntity;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.web.bind.annotation.*;

/** Public directory and aggregate totals for the Worker. The gateway requires its normal key. */
@RestController
@RequestMapping("/api/coverage")
public class CoverageController {
  private static final String SQL =
      """
      WITH totals AS (
        SELECT count(*) AS active_jobs,
               count(*) FILTER (WHERE job_type = 'full-time') AS full_time,
               count(*) FILTER (WHERE job_type = 'internship') AS internships
        FROM jobs.published_jobs
      )
      SELECT b.domain, b.company, b.platform, b.boards, t.*, c.refreshed_at
      FROM jobs.published_coverage_boards AS b
      CROSS JOIN totals AS t
      CROSS JOIN jobs.catalog_status AS c
      ORDER BY lower(b.company), b.company, b.domain, b.platform
      """;

  private final JdbcTemplate read;

  CoverageController(DataSource dataSource) {
    read = new JdbcTemplate(dataSource);
    read.setQueryTimeout(3);
  }

  record Company(String name, List<String> systems) {}

  record SystemBoards(String platform, long boards) {}

  record Coverage(
      int companyCount,
      long activeJobs,
      long fullTime,
      long internships,
      String updatedAt,
      List<SystemBoards> systems,
      List<Company> companies) {}

  @GetMapping
  ResponseEntity<?> coverage() {
    try {
      Coverage data = read.query(SQL, CoverageController::summarize);
      if (data != null) return ResponseEntity.ok(data);
    } catch (DataAccessException e) {
      // The Worker can still serve its last public snapshot.
    }
    return ResponseEntity.status(503).body(Map.of("code", "coverage_unavailable"));
  }

  private static Coverage summarize(ResultSet rows) throws SQLException {
    if (!rows.next()) return null;
    long activeJobs = rows.getLong("active_jobs");
    long fullTime = rows.getLong("full_time");
    long internships = rows.getLong("internships");
    var refreshedAt = rows.getObject("refreshed_at", OffsetDateTime.class);
    var companies = new LinkedHashMap<String, Company>();
    var boards = new TreeMap<String, Long>();
    do {
      String domain = rows.getString("domain");
      if (domain == null) continue; // The roster was published and has zero active boards.
      String company = rows.getString("company");
      String platform = rows.getString("platform");
      companies
          .computeIfAbsent(domain, _ -> new Company(company, new ArrayList<>()))
          .systems()
          .add(platform);
      boards.merge(platform, rows.getLong("boards"), Long::sum);
    } while (rows.next());
    return new Coverage(
        companies.size(),
        activeJobs,
        fullTime,
        internships,
        refreshedAt == null ? null : refreshedAt.toInstant().toString(),
        boards.entrySet().stream().map(e -> new SystemBoards(e.getKey(), e.getValue())).toList(),
        List.copyOf(companies.values()));
  }
}
