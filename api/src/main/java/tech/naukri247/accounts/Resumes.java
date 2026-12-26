package tech.naukri247.accounts;

import java.sql.Timestamp;
import java.util.*;
import org.springframework.stereotype.Service;

@Service
class Resumes {
  static final int LIMIT = 2097152;
  final Accounts a;
  final Profiles profiles;
  final ResumeStorage storage;

  Resumes(Accounts a, Profiles profiles, ResumeStorage storage) {
    this.a = a;
    this.profiles = profiles;
    this.storage = storage;
  }

  long admit(String token) {
    // Admission commits separately: rejected and failed parses cannot refund their attempt.
    var result =
        a.transaction(
            () -> {
              var user = a.session(token, true).user();
              var rows =
                  a.db.queryForList(
                      "SELECT window_start,attempts FROM app.resume_limits WHERE user_id=? FOR"
                          + " UPDATE",
                      user.id());
              if (!rows.isEmpty()) {
                var row = rows.getFirst();
                var start = ((Timestamp) row.get("window_start")).toInstant();
                if (start.plusSeconds(3600).isAfter(a.clock.instant())) {
                  if (((Number) row.get("attempts")).intValue() >= 10)
                    return new long[] {user.id(), a.secondsUntil(start.plusSeconds(3600))};
                  a.db.update(
                      "UPDATE app.resume_limits SET attempts=attempts+1 WHERE user_id=?",
                      user.id());
                  return new long[] {user.id(), 0};
                }
              }
              a.db.update(
                  "INSERT INTO app.resume_limits VALUES (?,?,1) ON CONFLICT(user_id) DO UPDATE SET"
                      + " window_start=EXCLUDED.window_start,attempts=1",
                  user.id(),
                  a.now());
              return new long[] {user.id(), 0};
            });
    if (result[1] > 0) throw new ApiError(429, "resume_rate_limited", result[1]);
    return result[0];
  }

  Map<String, Object> list(String token) {
    return a.transaction(
        () -> {
          var u = a.session(token, true).user();
          var rows =
              a.db.queryForList(
                  "SELECT id,media_type,size_bytes,profile_version,created_at,state FROM"
                      + " app.resume_uploads WHERE user_id=? ORDER BY created_at DESC",
                  u.id());
          return Map.of("storageEnabled", storage.enabled(), "copies", rows);
        });
  }

  void check(String token) {
    a.transaction(() -> a.session(token, true));
  }

  Map<String, Object> keep(String token, long admitted, long version, byte[] bytes, String type) {
    if (!storage.enabled()) throw new ApiError(409, "resume_storage_disabled");
    UUID id = UUID.randomUUID();
    String key = "resumes/" + UUID.randomUUID();
    // Record metadata before the external write. Even interrupted/ambiguous writes remain
    // deletable.
    a.transaction(
        () -> {
          var u = a.session(token, true).user();
          if (u.id() != admitted) throw new ApiError(403, "account_unavailable");
          var v = a.db.queryForList("SELECT version FROM app.profiles WHERE user_id=?", u.id());
          if (v.isEmpty() || ((Number) v.getFirst().get("version")).longValue() != version)
            throw new ApiError(409, "profile_conflict");
          if (a.db.queryForObject(
                  "SELECT count(*) FROM app.resume_uploads WHERE user_id=?", Integer.class, u.id())
              >= 5) throw new ApiError(409, "resume_copy_limit");
          a.db.update(
              "INSERT INTO app.resume_uploads"
                  + " (id,user_id,object_key,media_type,size_bytes,profile_version,created_at)"
                  + " VALUES (?,?,?,?,?,?,?)",
              id,
              u.id(),
              key,
              type,
              bytes.length,
              version,
              a.now());
          return null;
        });
    // Use the same account lock as delete so a concurrent delete cannot remove the
    // deletion handle before PUT finishes. The S3 call has a five-second deadline.
    a.transaction(
        () -> {
          a.session(token, true);
          var present =
              a.db.queryForList(
                  "SELECT id FROM app.resume_uploads WHERE id=? AND user_id=? FOR UPDATE",
                  id,
                  admitted);
          if (present.isEmpty()) throw new ApiError(409, "resume_not_found");
          storage.put(key, bytes, type);
          a.db.update(
              "UPDATE app.resume_uploads SET state='stored' WHERE id=? AND user_id=?",
              id,
              admitted);
          return null;
        });
    return Map.of("copyId", id.toString());
  }

  void delete(String token, UUID id) {
    a.transaction(
        () -> {
          var u = a.session(token, true).user();
          var rows =
              a.db.queryForList(
                  "SELECT object_key FROM app.resume_uploads WHERE id=? AND user_id=? FOR UPDATE",
                  id,
                  u.id());
          if (rows.isEmpty()) throw new ApiError(404, "resume_not_found");
          storage.delete((String) rows.getFirst().get("object_key"));
          // Clear public visibility before deleting the row so show_resume flips off immediately
          // instead of only nulling public_resume_id via the foreign key trigger.
          a.db.update(
              """
              UPDATE app.profile_visibility
              SET public_resume_id=NULL, show_resume=false, version=version+1, updated_at=?
              WHERE user_id=? AND public_resume_id=?
              """,
              a.now(),
              u.id(),
              id);
          a.db.update("DELETE FROM app.resume_uploads WHERE id=? AND user_id=?", id, u.id());
          return null;
        });
  }
}
