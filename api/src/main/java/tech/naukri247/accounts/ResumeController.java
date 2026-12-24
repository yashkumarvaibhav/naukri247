package tech.naukri247.accounts;

import jakarta.servlet.http.*;
import java.util.*;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;

@RestController
@RequestMapping("/api/profile/resume")
class ResumeController {
  final Resumes resumes;
  final ResumeParser parser;

  ResumeController(Resumes resumes, ResumeParser parser) {
    this.resumes = resumes;
    this.parser = parser;
  }

  @GetMapping
  Object list(HttpServletRequest req, HttpServletResponse res) {
    var out = resumes.list(AccountController.session(req));
    AccountController.refresh(req, res);
    return out;
  }

  @PostMapping
  Object upload(HttpServletRequest req, HttpServletResponse res) throws java.io.IOException {
    if (!req.getParameterMap().keySet().stream().allMatch(k -> k.equals("saveVersion"))
        || req.getParameterValues("saveVersion") != null
            && req.getParameterValues("saveVersion").length != 1)
      throw new ApiError(400, "resume_invalid");
    String token = AccountController.session(req);
    long owner = resumes.admit(token);
    try (var lease = parser.acquire()) {
      if (req.getContentLengthLong() > Resumes.LIMIT) throw new ApiError(413, "resume_too_large");
      byte[] bytes = req.getInputStream().readNBytes(Resumes.LIMIT + 1);
      try {
        if (bytes.length > Resumes.LIMIT) throw new ApiError(413, "resume_too_large");
        var parsed = parser.parse(lease, bytes);
        Object out;
        if (req.getParameter("saveVersion") != null) {
          long version;
          try {
            version = Long.parseLong(req.getParameter("saveVersion"));
          } catch (NumberFormatException e) {
            throw new ApiError(400, "resume_invalid");
          }
          out = resumes.keep(token, owner, version, bytes, parsed.type());
        } else {
          resumes.check(token);
          out = new LinkedHashMap<>(parsed.draft());
        }
        AccountController.refresh(req, res);
        return out;
      } finally {
        Arrays.fill(bytes, (byte) 0);
      }
    }
  }

  @DeleteMapping("/{id}")
  Object delete(@PathVariable UUID id, HttpServletRequest req, HttpServletResponse res) {
    resumes.delete(AccountController.session(req), id);
    AccountController.refresh(req, res);
    return Map.of("deleted", true);
  }

  @ExceptionHandler(ApiError.class)
  ResponseEntity<?> expected(ApiError e) {
    return ResponseEntity.status(e.status)
        .headers(
            h -> {
              if (e.retryAfter > 0) h.set("Retry-After", Long.toString(e.retryAfter));
            })
        .body(Map.of("code", e.code, "retryAfter", e.retryAfter));
  }

  @ExceptionHandler(Exception.class)
  ResponseEntity<?> unexpected(Exception e) {
    return ResponseEntity.status(503).body(Map.of("code", "resume_unavailable"));
  }
}
