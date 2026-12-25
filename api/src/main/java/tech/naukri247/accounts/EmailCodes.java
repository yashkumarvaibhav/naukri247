package tech.naukri247.accounts;

import java.sql.Timestamp;
import java.time.Duration;
import java.util.*;
import org.springframework.stereotype.Service;

@Service
public class EmailCodes {
  final Accounts a;

  EmailCodes(Accounts a) {
    this.a = a;
  }

  record Issued(UUID id, String email, String code, long retry, String purpose) {}

  Accounts.Result request(String preauth, UUID flowId, String ip) {
    Issued issued =
        a.transaction(
            () -> {
              a.lock("flow:" + Crypto.hash(preauth));
              var rows =
                  a.db.queryForList(
                      "SELECT * FROM app.auth_flows WHERE id=? AND preauth_hash=? AND expires_at>?"
                          + " FOR UPDATE",
                      flowId,
                      Crypto.hash(preauth),
                      a.now());
              if (rows.isEmpty()) throw new ApiError(409, "flow_expired");
              var flow = rows.getFirst();
              if (!"verify".equals(flow.get("stage"))
                  || !("signup".equals(flow.get("kind")) || "reset".equals(flow.get("kind"))))
                throw new ApiError(409, "wrong_step");
              return issue((String) flow.get("email"), purpose(flow), flowId, ip);
            });
    return send(issued);
  }

  private String purpose(Map<String, Object> flow) {
    return "signup".equals(flow.get("kind")) ? "signup" : "reset";
  }

  // Called within the owning session or flow transaction. Every purpose shares these quotas.
  Issued issue(String email, String purpose, UUID flowId, String ip) {
    String ipHash = a.crypto.mac("ip:" + ip);
    a.lock("code-email:" + email, "code-ip:" + ipHash);
    Timestamp since = Timestamp.from(a.clock.instant().minus(Duration.ofHours(1)));
    var emailTimes =
        a.db.queryForList(
            "SELECT requested_at FROM app.code_requests WHERE email=? AND requested_at>?"
                + " ORDER BY requested_at",
            email,
            since);
    var ipTimes =
        a.db.queryForList(
            """
            SELECT requested_at FROM app.code_requests WHERE ip_hash=? AND requested_at>?
            UNION ALL SELECT attempted_at FROM app.erased_account_ip_attempts
              WHERE kind='email' AND ip_hash=? AND attempted_at>?
            ORDER BY requested_at
            """,
            ipHash,
            since,
            ipHash,
            since);
    long retry = 0;
    if (!emailTimes.isEmpty())
      retry =
          a.secondsUntil(
              ((Timestamp) emailTimes.getLast().get("requested_at")).toInstant().plusSeconds(60));
    if (emailTimes.size() >= 5)
      retry =
          Math.max(
              retry,
              a.secondsUntil(
                  ((Timestamp) emailTimes.getFirst().get("requested_at"))
                      .toInstant()
                      .plusSeconds(3600)));
    if (ipTimes.size() >= 5)
      retry =
          Math.max(
              retry,
              a.secondsUntil(
                  ((Timestamp) ipTimes.getFirst().get("requested_at"))
                      .toInstant()
                      .plusSeconds(3600)));
    if (retry > 0) return new Issued(null, email, null, retry, purpose);
    UUID id = UUID.randomUUID();
    String code = a.crypto.code();
    a.db.update("INSERT INTO app.code_requests VALUES (?,?,?,?)", id, email, ipHash, a.now());
    a.db.update(
        "INSERT INTO"
            + " app.email_codes(email,purpose,request_id,code_hash,expires_at,attempts,state,flow_id)"
            + " VALUES (?,?,?,?,?,0,'pending',?) ON CONFLICT(email,purpose) DO UPDATE SET"
            + " request_id=EXCLUDED.request_id,code_hash=EXCLUDED.code_hash,expires_at=EXCLUDED.expires_at,attempts=0,state='pending',flow_id=EXCLUDED.flow_id",
        email,
        purpose,
        id,
        a.crypto.mac("code:" + id + ":" + code),
        a.after(Duration.ofMinutes(10)),
        flowId);
    return new Issued(id, email, code, 0, purpose);
  }

  Accounts.Result send(Issued issued) {
    if (issued.retry > 0)
      return new Accounts.Result(
          429, Map.of("code", "rate_limited", "retryAfter", issued.retry), null);
    Long account = accountId(issued.email);
    String type = "signup".equals(issued.purpose) ? "verification" : "other";
    try {
      EmailContext.run(
          account, type, () -> a.sender.sendCode(issued.email, issued.purpose, issued.code));
    } catch (Exception e) {
      a.db.update(
          "UPDATE app.email_codes SET state='failed' WHERE request_id=? AND state='pending'",
          issued.id);
      return new Accounts.Result(503, Map.of("code", "email_unavailable", "retryAfter", 60), null);
    }
    a.db.update(
        "UPDATE app.email_codes SET state='active' WHERE request_id=? AND state='pending'",
        issued.id);
    return new Accounts.Result(200, Map.of("code", "code_sent", "retryAfter", 60), null);
  }

  private Long accountId(String email) {
    var ids = a.db.queryForList("SELECT id FROM app.users WHERE email=?", Long.class, email);
    return ids.isEmpty() ? null : ids.getFirst();
  }

  // Caller locks the initiating flow in the SAME committing transaction; failures return, never
  // roll back tries.
  Map<String, Object> consume(Map<String, Object> flow, String code) {
    return consume((String) flow.get("email"), purpose(flow), (UUID) flow.get("id"), code);
  }

  Map<String, Object> consume(String email, String purpose, UUID flowId, String code) {
    var rows =
        a.db.queryForList(
            "SELECT * FROM app.email_codes WHERE email=? AND purpose=? FOR UPDATE", email, purpose);
    if (rows.isEmpty()) return Map.of("code", "invalid_code", "triesLeft", 0);
    var row = rows.getFirst();
    int attempts = ((Number) row.get("attempts")).intValue();
    if (!Objects.equals(row.get("flow_id"), flowId)
        || !"active".equals(row.get("state"))
        || attempts >= 5) return Map.of("code", "invalid_code", "triesLeft", 0);
    if (!((Timestamp) row.get("expires_at")).toInstant().isAfter(a.clock.instant()))
      return Map.of("code", "code_expired");
    if (code == null
        || !code.matches("[0-9]{6}")
        || !Crypto.equal(
            (String) row.get("code_hash"),
            a.crypto.mac("code:" + row.get("request_id") + ":" + code))) {
      a.db.update(
          "UPDATE app.email_codes SET attempts=attempts+1 WHERE email=? AND purpose=?",
          email,
          purpose);
      return Map.of("code", "invalid_code", "triesLeft", 4 - attempts);
    }
    a.db.update(
        "UPDATE app.email_codes SET state='used' WHERE email=? AND purpose=?", email, purpose);
    return Map.of();
  }
}
