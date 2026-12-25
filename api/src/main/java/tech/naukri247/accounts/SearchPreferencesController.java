package tech.naukri247.accounts;

import jakarta.servlet.http.HttpServletRequest;
import java.util.Map;
import java.util.Set;
import java.util.UUID;
import java.util.function.BiFunction;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;
import tools.jackson.databind.JsonNode;

@RestController
@RequestMapping("/api/search")
final class SearchPreferencesController {
  private final Jobs jobs;
  private final SearchPreferences searches;

  SearchPreferencesController(Jobs jobs, SearchPreferences searches) {
    this.jobs = jobs;
    this.searches = searches;
  }

  @GetMapping("/preferences")
  SearchPreferences.Library load(HttpServletRequest request) {
    return searches.load(user(request, false));
  }

  @PutMapping("/default")
  SearchPreferences.Saved saveDefault(HttpServletRequest request) {
    return write(
        request,
        (user, body) -> searches.saveDefault(user, version(body), body.path("filters")),
        "version",
        "filters");
  }

  @DeleteMapping("/default")
  SearchPreferences.ProfileDefaults resetDefault(HttpServletRequest request) {
    return write(request, (user, body) -> searches.resetDefault(user, version(body)), "version");
  }

  @PostMapping("/saved")
  ResponseEntity<SearchPreferences.Saved> create(HttpServletRequest request) {
    return write(
        request,
        (user, body) ->
            ResponseEntity.status(201)
                .body(searches.create(user, name(body), body.path("filters"))),
        "name",
        "filters");
  }

  @PutMapping("/saved")
  SearchPreferences.Saved update(HttpServletRequest request) {
    return write(
        request,
        (user, body) -> {
          if (!body.has("name") && !body.has("filters")) throw invalid();
          return searches.saveNamed(
              user,
              id(body),
              version(body),
              body.has("name") ? name(body) : null,
              body.get("filters"));
        },
        "id",
        "version",
        "name",
        "filters");
  }

  @DeleteMapping("/saved")
  ResponseEntity<Void> delete(HttpServletRequest request) {
    return write(
        request,
        (user, body) -> {
          searches.deleteNamed(user, id(body), version(body));
          return ResponseEntity.noContent().build();
        },
        "id",
        "version");
  }

  private <T> T write(
      HttpServletRequest request, BiFunction<Long, JsonNode, T> operation, String... fields) {
    // jobs.user locks the owner and session. Keep that lock through write admission and commit.
    return jobs.a.transaction(
        () -> {
          long user = user(request, true);
          return operation.apply(user, input(request, fields));
        });
  }

  private long user(HttpServletRequest request, boolean write) {
    if (request.getQueryString() != null) throw invalid();
    long user = jobs.user(AccountController.session(request));
    jobs.admit((write ? "search-write:" : "search-read:") + user, write ? 24 : 60);
    return user;
  }

  private static JsonNode input(HttpServletRequest request, String... fields) {
    var body = MatchingJobsController.input(request, "invalid_search", "search_request_too_large");
    if (body == null || !body.isObject() || !Set.of(fields).containsAll(body.propertyNames()))
      throw invalid();
    return body;
  }

  private static UUID id(JsonNode body) {
    try {
      var value = body.path("id");
      if (!value.isString() || value.asText().length() != 36) throw invalid();
      return UUID.fromString(value.asText());
    } catch (IllegalArgumentException e) {
      throw invalid();
    }
  }

  private static String name(JsonNode body) {
    var value = body.path("name");
    if (!value.isString()
        || value.asText().length() > 60
        || value.asText().codePoints().anyMatch(Character::isISOControl))
      throw new ApiError(400, "invalid_search_name");
    String name = value.asText().strip();
    if (name.isEmpty() || name.equalsIgnoreCase("Default search"))
      throw new ApiError(400, "invalid_search_name");
    return name;
  }

  private static long version(JsonNode body) {
    var version = body.path("version");
    if (!version.isIntegralNumber() || !version.canConvertToLong() || version.asLong() < 0)
      throw invalid();
    return version.asLong();
  }

  private static ApiError invalid() {
    return new ApiError(400, "invalid_search");
  }

  @ExceptionHandler(ApiError.class)
  ResponseEntity<?> expected(ApiError e) {
    var reply = ResponseEntity.status(e.status);
    if (e.retryAfter > 0) reply.header("Retry-After", Long.toString(e.retryAfter));
    if (e instanceof Profiles.SkillsRequired) reply.header("X-Matching-Needs-Skills", "1");
    return reply.body(Map.of("code", e.code));
  }

  @ExceptionHandler(Exception.class)
  ResponseEntity<?> unavailable() {
    return ResponseEntity.status(503).body(Map.of("code", "search_unavailable"));
  }
}
