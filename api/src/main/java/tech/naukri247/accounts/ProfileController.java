package tech.naukri247.accounts;

import jakarta.servlet.http.*;
import java.util.*;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;
import tools.jackson.core.StreamReadConstraints;
import tools.jackson.core.StreamReadFeature;
import tools.jackson.core.json.JsonFactory;
import tools.jackson.databind.DeserializationFeature;
import tools.jackson.databind.json.JsonMapper;

@RestController
@RequestMapping("/api/profile")
public class ProfileController {
  final Profiles profiles;

  ProfileController(Profiles profiles) {
    this.profiles = profiles;
  }

  @GetMapping
  Map<String, Object> get(HttpServletRequest req, HttpServletResponse res) {
    var out = profiles.load(AccountController.session(req));
    AccountController.refresh(req, res);
    return out;
  }

  @GetMapping("/catalog")
  Object catalog(HttpServletRequest req, HttpServletResponse res) {
    profiles.a.transaction(() -> profiles.a.session(AccountController.session(req), true));
    AccountController.refresh(req, res);
    return profiles.catalog.document;
  }

  @PutMapping
  Map<String, Object> put(HttpServletRequest req, HttpServletResponse res)
      throws java.io.IOException {
    byte[] bytes = req.getInputStream().readNBytes(Profiles.LIMIT + 1);
    if (bytes.length > Profiles.LIMIT) throw new ApiError(413, "profile_too_large");
    tools.jackson.databind.JsonNode input;
    try {
      var factory =
          JsonFactory.builder()
              .enable(StreamReadFeature.STRICT_DUPLICATE_DETECTION)
              .streamReadConstraints(
                  StreamReadConstraints.builder()
                      .maxNestingDepth(20)
                      .maxStringLength(10000)
                      .build())
              .build();
      input =
          JsonMapper.builder(factory)
              .enable(DeserializationFeature.FAIL_ON_TRAILING_TOKENS)
              .build()
              .readTree(bytes);
    } catch (Exception e) {
      throw new ApiError(400, "invalid_profile_json");
    }
    var out = profiles.save(AccountController.session(req), input);
    AccountController.refresh(req, res);
    return out;
  }

  @ExceptionHandler(Profiles.Invalid.class)
  ResponseEntity<?> invalid(Profiles.Invalid e) {
    return ResponseEntity.badRequest().body(Map.of("code", e.code, "field", e.field));
  }

  @ExceptionHandler(ApiError.class)
  ResponseEntity<?> expected(ApiError e) {
    return ResponseEntity.status(e.status).body(Map.of("code", e.code));
  }

  @ExceptionHandler(Exception.class)
  ResponseEntity<?> unexpected(Exception e) {
    return ResponseEntity.status(503).body(Map.of("code", "unavailable"));
  }
}
