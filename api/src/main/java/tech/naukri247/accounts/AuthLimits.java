package tech.naukri247.accounts;

import java.sql.Timestamp;
import java.time.*;
import java.util.*;
import org.springframework.stereotype.Service;

@Service
public class AuthLimits {
  final Accounts a;

  AuthLimits(Accounts a) {
    this.a = a;
  }

  record Admission(UUID id, long retry) {}

  Admission password(String identity, String ip) {
    return a.transaction(
        () -> {
          String key = a.crypto.mac("password:" + identity), ipHash = a.crypto.mac("ip:" + ip);
          a.lock("password:" + key, "password-ip:" + ipHash);
          Timestamp since = Timestamp.from(a.clock.instant().minus(Duration.ofHours(1)));
          var own =
              a.db.queryForList(
                  "SELECT attempted_at,failed FROM app.password_attempts WHERE identity_hash=? AND"
                      + " attempted_at>? ORDER BY attempted_at",
                  key,
                  since);
          var shared =
              a.db.queryForList(
                  """
                  SELECT attempted_at,failed FROM app.password_attempts
                    WHERE ip_hash=? AND attempted_at>?
                  UNION ALL SELECT attempted_at,failed FROM app.erased_account_ip_attempts
                    WHERE kind='password' AND ip_hash=? AND attempted_at>?
                  ORDER BY attempted_at
                  """,
                  ipHash,
                  since,
                  ipHash,
                  since);
          long retry = 0;
          for (var list : List.of(own, shared)) {
            var failures = list.stream().filter(r -> Boolean.TRUE.equals(r.get("failed"))).toList();
            if (!failures.isEmpty()) {
              long delay = Math.min(900, 2L << Math.min(9, failures.size() - 1));
              retry =
                  Math.max(
                      retry,
                      a.secondsUntil(
                          ((Timestamp) failures.getLast().get("attempted_at"))
                              .toInstant()
                              .plusSeconds(delay)));
            }
          }
          if (own.size() >= 10)
            retry =
                Math.max(
                    retry,
                    a.secondsUntil(
                        ((Timestamp) own.getFirst().get("attempted_at"))
                            .toInstant()
                            .plusSeconds(3600)));
          if (shared.size() >= 20)
            retry =
                Math.max(
                    retry,
                    a.secondsUntil(
                        ((Timestamp) shared.getFirst().get("attempted_at"))
                            .toInstant()
                            .plusSeconds(3600)));
          if (retry > 0) return new Admission(null, retry);
          UUID id = UUID.randomUUID();
          a.db.update(
              "INSERT INTO app.password_attempts VALUES (?,?,?,?,true)", id, key, ipHash, a.now());
          return new Admission(id, 0);
        });
  }

  void success(UUID id) {
    a.db.update("UPDATE app.password_attempts SET failed=false WHERE id=?", id);
  }

  long factor(String identity, String ip) {
    return a.transaction(
        () -> {
          String key = a.crypto.mac("factor:" + identity), ipHash = a.crypto.mac("ip:" + ip);
          a.lock("factor:" + key, "factor-ip:" + ipHash);
          Timestamp since = Timestamp.from(a.clock.instant().minus(Duration.ofMinutes(10)));
          var own =
              a.db.queryForList(
                  "SELECT attempted_at FROM app.factor_attempts WHERE identity_hash=? AND"
                      + " attempted_at>? ORDER BY attempted_at",
                  key,
                  since);
          var shared =
              a.db.queryForList(
                  """
                  SELECT attempted_at FROM app.factor_attempts WHERE ip_hash=? AND attempted_at>?
                  UNION ALL SELECT attempted_at FROM app.erased_account_ip_attempts
                    WHERE kind='factor' AND ip_hash=? AND attempted_at>?
                  ORDER BY attempted_at
                  """,
                  ipHash,
                  since,
                  ipHash,
                  since);
          long retry = 0;
          if (own.size() >= 5)
            retry =
                a.secondsUntil(
                    ((Timestamp) own.getFirst().get("attempted_at")).toInstant().plusSeconds(600));
          if (shared.size() >= 20)
            retry =
                Math.max(
                    retry,
                    a.secondsUntil(
                        ((Timestamp) shared.getFirst().get("attempted_at"))
                            .toInstant()
                            .plusSeconds(600)));
          if (retry == 0)
            a.db.update(
                "INSERT INTO app.factor_attempts VALUES (?,?,?,?)",
                UUID.randomUUID(),
                key,
                ipHash,
                a.now());
          return retry;
        });
  }

  /** Five failed admin unlock codes lock that account for 15 minutes. */
  long adminUnlockRetry(long accountId) {
    return a.transaction(
        () -> {
          String key = a.crypto.mac("admin-unlock:" + accountId);
          a.lock("admin-unlock:" + key);
          Timestamp since = Timestamp.from(a.clock.instant().minus(Duration.ofMinutes(15)));
          var own =
              a.db.queryForList(
                  "SELECT attempted_at FROM app.factor_attempts WHERE identity_hash=? AND"
                      + " attempted_at>? ORDER BY attempted_at",
                  key,
                  since);
          if (own.size() < 5) return 0L;
          return a.secondsUntil(
              ((Timestamp) own.getFirst().get("attempted_at")).toInstant().plusSeconds(900));
        });
  }

  void adminUnlockFail(long accountId, String ip) {
    a.transaction(
        () -> {
          a.db.update(
              "INSERT INTO app.factor_attempts VALUES (?,?,?,?)",
              UUID.randomUUID(),
              a.crypto.mac("admin-unlock:" + accountId),
              a.crypto.mac("ip:" + ip),
              a.now());
          return null;
        });
  }

  void adminUnlockSuccess(long accountId) {
    a.db.update(
        "DELETE FROM app.factor_attempts WHERE identity_hash=?",
        a.crypto.mac("admin-unlock:" + accountId));
  }

  void forget(Accounts.User user) {
    a.db.update(
        """
        WITH removed AS (DELETE FROM app.code_requests WHERE email=? RETURNING ip_hash,requested_at)
        INSERT INTO app.erased_account_ip_attempts
          SELECT 'email',ip_hash,requested_at,false FROM removed
        """,
        user.email());
    a.db.update(
        """
        WITH removed AS (
          DELETE FROM app.password_attempts WHERE identity_hash IN (?,?,?,?,?)
          RETURNING ip_hash,attempted_at,failed
        )
        INSERT INTO app.erased_account_ip_attempts
          SELECT 'password',ip_hash,attempted_at,failed FROM removed
        """,
        a.crypto.mac("password:user:" + user.id()),
        a.crypto.mac("password:input:" + user.email()),
        a.crypto.mac("password:input:" + user.username()),
        a.crypto.mac("password:step-up:user:" + user.id()),
        a.crypto.mac("password:delete:user:" + user.id()));
    a.db.update(
        """
        WITH removed AS (
          DELETE FROM app.factor_attempts WHERE identity_hash IN (?,?,?) RETURNING ip_hash,attempted_at
        )
        INSERT INTO app.erased_account_ip_attempts
          SELECT 'factor',ip_hash,attempted_at,false FROM removed
        """,
        a.crypto.mac("factor:user:" + user.id()),
        a.crypto.mac("factor:email:" + user.email()),
        a.crypto.mac("admin-unlock:" + user.id()));
  }

  void claim(String ip) {
    String hash = a.crypto.mac("ip:" + ip);
    a.lock("claim-ip:" + hash);
    int count =
        a.db.queryForObject(
            "SELECT count(*) FROM app.claim_attempts WHERE ip_hash=? AND attempted_at>?",
            Integer.class,
            hash,
            Timestamp.from(a.clock.instant().minus(Duration.ofHours(1))));
    if (count >= 20) {
      Timestamp first =
          a.db.queryForObject(
              "SELECT MIN(attempted_at) FROM app.claim_attempts WHERE ip_hash=? AND attempted_at>?",
              Timestamp.class,
              hash,
              Timestamp.from(a.clock.instant().minus(Duration.ofHours(1))));
      throw new ApiError(429, "rate_limited", a.secondsUntil(first.toInstant().plusSeconds(3600)));
    }
    a.db.update("INSERT INTO app.claim_attempts VALUES (?,?,?)", UUID.randomUUID(), hash, a.now());
  }
}
