package tech.naukri247.accounts;

import java.util.Map;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;

/** Landing-page totals for the Worker (D-069). Gateway key required; no session, no job data. */
@RestController
@RequestMapping("/api/stats")
public class StatsController {
  final Jobs jobs;

  StatsController(Jobs jobs) {
    this.jobs = jobs;
  }

  @GetMapping
  Map<String, Object> stats() {
    return jobs.stats();
  }

  @ExceptionHandler(Exception.class)
  ResponseEntity<?> unexpected(Exception e) {
    return ResponseEntity.status(503).body(Map.of("code", "stats_unavailable"));
  }
}
