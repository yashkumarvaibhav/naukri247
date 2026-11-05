package tech.naukri247.accounts;

import java.util.Map;
import org.springframework.boot.info.BuildProperties;
import org.springframework.http.ResponseEntity;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.web.bind.annotation.*;

@RestController
public class HealthController {
  private final JdbcTemplate database;
  private final String sha;

  HealthController(JdbcTemplate database, BuildProperties build, Settings settings) {
    this.database = database;
    this.sha = build.get("sha");
    if (settings.production && (sha == null || !sha.matches("[a-f0-9]{40}")))
      throw new IllegalStateException("Production requires an Actions release SHA");
  }

  @GetMapping("/api/health")
  ResponseEntity<Map<String, Object>> health() {
    boolean reachable;
    try {
      reachable = Integer.valueOf(1).equals(database.queryForObject("SELECT 1", Integer.class));
    } catch (Exception ignored) {
      reachable = false;
    }
    return ResponseEntity.status(reachable ? 200 : 503)
        .body(Map.of("sha", sha, "databaseReachable", reachable));
  }
}
