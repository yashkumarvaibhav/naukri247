package tech.naukri247.accounts;

import java.time.*;
import java.sql.Timestamp;
import java.util.*;
import java.util.function.Supplier;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.stereotype.Service;
import org.springframework.transaction.support.TransactionTemplate;

@Service
public class Accounts {
    static final Duration SESSION_LIFE = Duration.ofDays(30);
    static final Set<String> RESERVED = Set.of("admin", "administrator", "api", "auth", "accounts", "support", "help", "root", "naukri247", "www", "mail", "security", "null", "undefined", "jobs", "about", "login", "signup", "signin", "settings", "system", "u", "me", "terms", "privacy", "moderator", "staff", "contact", "abuse", "postmaster", "billing", "team", "oauth", "callback");
    final JdbcTemplate db;
    final TransactionTemplate tx;
    final Clock clock;
    final Crypto crypto;
    final EmailSender sender;
    Accounts(JdbcTemplate db, TransactionTemplate tx, Clock clock, Crypto crypto, EmailSender sender) {
        this.db = db; this.tx = tx; this.clock = clock; this.crypto = crypto; this.sender = sender;
    }
    <T> T transaction(Supplier<T> work) { return tx.execute(_ -> work.get()); }
    Timestamp now() { return Timestamp.from(clock.instant().truncatedTo(java.time.temporal.ChronoUnit.MICROS)); }
    Timestamp after(Duration duration) { return Timestamp.from(clock.instant().plus(duration).truncatedTo(java.time.temporal.ChronoUnit.MICROS)); }
    void lock(String... keys) {
        // Deterministic ordering across email, IP and identity locks. Hash collisions only serialize work.
        Arrays.stream(keys).map(k -> java.nio.ByteBuffer.wrap(java.util.Base64.getUrlDecoder().decode(Crypto.hash(k))).getLong())
            .distinct().sorted().forEach(key -> db.queryForList("SELECT pg_advisory_xact_lock(?)", key));
    }
    static String email(String input) {
        if (input == null) throw new ApiError(400, "invalid_email");
        String value = input.strip().toLowerCase(Locale.ROOT);
        if (value.length() > 254 || !value.matches("[a-z0-9.!#$%&'*+/=?^_`{|}~-]+@[a-z0-9](?:[a-z0-9.-]*[a-z0-9])?\\.[a-z]{2,63}"))
            throw new ApiError(400, "invalid_email");
        return value;
    }
    String csrf(String token) { return crypto.mac("csrf:" + token); }
    String newPreauth() {
        String token = crypto.token();
        db.update("INSERT INTO app.preauth VALUES (?,?)", Crypto.hash(token), after(Duration.ofMinutes(30)));
        return token;
    }
    boolean preauth(String raw) {
        return raw != null && raw.matches("[A-Za-z0-9_-]{43}") && Boolean.TRUE.equals(db.queryForObject(
            "SELECT EXISTS(SELECT 1 FROM app.preauth WHERE token_hash=? AND expires_at>?)", Boolean.class, Crypto.hash(raw), now()));
    }
    void csrfCheck(String session, String preauth, String supplied) {
        String bound = session != null ? session : preauth;
        if (bound == null || !Crypto.equal(csrf(bound), supplied) || (session == null && !preauth(preauth)))
            throw new ApiError(403, "csrf");
        // Session existence/status/expiry is checked transactionally by each protected operation.
    }
    record User(long id, String email, String username, String googleSub, String status) {}
    record Session(User user, String id, String token) {}
    User user(Map<String,Object> row) {
        return new User(((Number)row.get("id")).longValue(), (String)row.get("email"), (String)row.get("username"),
            (String)row.get("google_sub"), (String)row.get("status"));
    }
    User lockedUser(long id) {
        var rows = db.queryForList("SELECT * FROM app.users WHERE id=? FOR UPDATE", id);
        if (rows.isEmpty()) throw new ApiError(401,"signed_out");
        User user = user(rows.getFirst());
        if (!user.status.equals("active")) throw new ApiError(403, "account_unavailable");
        return user;
    }
    Session session(String raw, boolean complete) {
        if (raw == null || !raw.matches("[A-Za-z0-9_-]{43}")) throw new ApiError(401,"signed_out");
        var owner = db.queryForList("SELECT user_id FROM app.sessions WHERE token_hash=?", Crypto.hash(raw));
        if (owner.isEmpty()) throw new ApiError(401,"signed_out");
        User user = lockedUser(((Number)owner.getFirst().get("user_id")).longValue());
        var rows = db.queryForList("SELECT id FROM app.sessions WHERE token_hash=? AND expires_at>? FOR UPDATE", Crypto.hash(raw), now());
        if (rows.isEmpty()) throw new ApiError(401,"signed_out");
        if (complete && user.username == null) throw new ApiError(409,"username_required");
        db.update("UPDATE app.sessions SET last_seen_at=?,expires_at=? WHERE token_hash=?", now(), after(SESSION_LIFE), Crypto.hash(raw));
        return new Session(user, rows.getFirst().get("id").toString(), raw);
    }
    Map<String,Object> view(Session session) {
        var data = new LinkedHashMap<String,Object>();
        data.put("authenticated", true); data.put("email",session.user.email); data.put("username",session.user.username);
        data.put("googleLinked",session.user.googleSub != null); data.put("onboarding",session.user.username == null);
        data.put("csrf", csrf(session.token)); data.put("sessionId",session.id);
        if (session.user.username == null) data.put("suggestions", suggestions(session.user.email.split("@")[0]));
        return data;
    }
    Map<String,Object> me(String raw) { return transaction(() -> view(session(raw, false))); }
    void log(long id, String event) { db.update("INSERT INTO app.security_log(user_id,event,created_at) VALUES (?,?,?)", id,event,now()); }
    Session login(String normalizedEmail, String sub) {
        // Caller holds email lock. The sub lock additionally prevents two verified emails racing for one sub.
        if (sub != null) {
            var linked = db.queryForList("SELECT * FROM app.users WHERE google_sub=?", sub);
            if (!linked.isEmpty() && !normalizedEmail.equals(linked.getFirst().get("email"))) throw new ApiError(409,"identity_conflict");
        }
        db.update("INSERT INTO app.users(email,email_verified_at,created_at,last_login_at) VALUES (?,?,?,?) ON CONFLICT(email) DO NOTHING", normalizedEmail,now(),now(),now());
        long id = db.queryForObject("SELECT id FROM app.users WHERE email=?", Long.class, normalizedEmail);
        User user = lockedUser(id);
        if (sub != null && user.googleSub != null && !sub.equals(user.googleSub)) throw new ApiError(409,"identity_conflict");
        if (sub != null) db.update("UPDATE app.users SET google_sub=? WHERE id=?", sub,id);
        db.update("UPDATE app.users SET last_login_at=? WHERE id=?", now(),id);
        user = lockedUser(id);
        String token = crypto.token(); String sessionId = UUID.randomUUID().toString();
        db.update("INSERT INTO app.sessions VALUES (?,?::uuid,?,?,?,?)", Crypto.hash(token),sessionId,id,now(),now(),after(SESSION_LIFE));
        log(id,"signin");
        return new Session(user,sessionId,token);
    }
    long secondsUntil(Instant boundary) { return Math.max(0,(Duration.between(clock.instant(),boundary).toMillis()+999)/1000); }
    record CodeIssue(UUID id, String email, String code, long retry) {}
    record Result(int status, Map<String,Object> body, Session session) {}
    Result requestCode(String input, String ip) {
        String email = email(input); String ipHash = crypto.mac("ip:" + ip);
        CodeIssue issued = transaction(() -> {
            lock("email:" + email, "ip:" + ipHash);
            var emailTimes = db.queryForList("SELECT requested_at FROM app.code_requests WHERE email=? AND requested_at>? ORDER BY requested_at",email,Timestamp.from(clock.instant().minus(Duration.ofHours(1))));
            long retry = 0;
            if (!emailTimes.isEmpty()) retry = secondsUntil(((Timestamp)emailTimes.getLast().get("requested_at")).toInstant().plusSeconds(60));
            long emailCount = emailTimes.size();
            var ipTimes = db.queryForList("SELECT requested_at FROM app.code_requests WHERE ip_hash=? AND requested_at>? ORDER BY requested_at",ipHash,Timestamp.from(clock.instant().minus(Duration.ofHours(1))));
            if (emailCount >= 5) retry = Math.max(retry, secondsUntil(((Timestamp)emailTimes.getFirst().get("requested_at")).toInstant().plusSeconds(3600)));
            if (ipTimes.size() >= 5) retry = Math.max(retry, secondsUntil(((Timestamp)ipTimes.getFirst().get("requested_at")).toInstant().plusSeconds(3600)));
            if (retry > 0) return new CodeIssue(null,email,null,retry);
            UUID id = UUID.randomUUID(); String code = crypto.code();
            db.update("INSERT INTO app.code_requests VALUES (?,?,?,?)",id,email,ipHash,now());
            db.update("INSERT INTO app.email_codes VALUES (?,'signin',?,?,?,0,'pending') ON CONFLICT(email) DO UPDATE SET request_id=EXCLUDED.request_id,code_hash=EXCLUDED.code_hash,expires_at=EXCLUDED.expires_at,attempts=0,state='pending'",email,id,crypto.mac("code:" + id + ":" + code),after(Duration.ofMinutes(10)));
            return new CodeIssue(id,email,code,0);
        });
        if (issued.retry > 0) return new Result(429,Map.of("code","rate_limited","retryAfter",issued.retry),null);
        try { sender.send(issued.email,issued.code); }
        catch (Exception e) {
            db.update("UPDATE app.email_codes SET state='failed' WHERE request_id=? AND state='pending'", issued.id);
            return new Result(503,Map.of("code","email_unavailable","retryAfter",60),null);
        }
        db.update("UPDATE app.email_codes SET state='active' WHERE request_id=? AND state='pending'", issued.id);
        return new Result(200,Map.of("code","code_sent","retryAfter",60),null);
    }
    Result verifyCode(String input, String code) {
        String email = email(input);
        Result consumed = transaction(() -> {
            lock("email:" + email);
            var rows = db.queryForList("SELECT * FROM app.email_codes WHERE email=? FOR UPDATE",email);
            if (rows.isEmpty()) return new Result(400,Map.of("code","invalid_code","triesLeft",0),null);
            var row = rows.getFirst(); int attempts = ((Number)row.get("attempts")).intValue();
            if (!"active".equals(row.get("state")) || attempts >= 5) return new Result(400,Map.of("code","invalid_code","triesLeft",0),null);
            if (!((Timestamp)row.get("expires_at")).toInstant().isAfter(clock.instant())) return new Result(400,Map.of("code","code_expired"),null);
            if (code == null || !code.matches("[0-9]{6}") || !Crypto.equal((String)row.get("code_hash"),crypto.mac("code:" + row.get("request_id") + ":" + code))) {
                db.update("UPDATE app.email_codes SET attempts=attempts+1 WHERE email=?",email);
                return new Result(400,Map.of("code","invalid_code","triesLeft",4-attempts),null);
            }
            // Commit one-use consumption before account/session work, including a later database/provider failure.
            db.update("UPDATE app.email_codes SET state='used' WHERE email=?",email);
            return new Result(200,Map.of(),null);
        });
        if (consumed.status != 200) return consumed;
        return transaction(() -> {
            lock("email:" + email);
            try { Session session = login(email,null); return new Result(200,view(session),session); }
            catch (ApiError e) { return new Result(e.status,Map.of("code",e.code),null); }
        });
    }

    boolean validUsername(String name) { return name != null && name.matches("[a-z0-9._-]{3,30}") && !RESERVED.contains(name); }
    List<String> suggestions(String seed) {
        String base = seed.toLowerCase(Locale.ROOT).replaceAll("[^a-z0-9._-]", "");
        if (base.length() < 3 || RESERVED.contains(base)) base = "member";
        base = base.substring(0,Math.min(23,base.length()));
        var list = new ArrayList<String>();
        for (int i=0; i<100 && list.size()<3; i++) {
            String candidate = base + (i==0 ? "" : Integer.toString(i));
            if (!Boolean.TRUE.equals(db.queryForObject("SELECT EXISTS(SELECT 1 FROM app.users WHERE username=?)",Boolean.class,candidate))) list.add(candidate);
        }
        while (list.size()<3) {
            String candidate=base+"-"+crypto.token().substring(0,6).toLowerCase(Locale.ROOT);
            if (!Boolean.TRUE.equals(db.queryForObject("SELECT EXISTS(SELECT 1 FROM app.users WHERE username=?)",Boolean.class,candidate)) && !list.contains(candidate)) list.add(candidate);
        }
        return list;
    }
    Map<String,Object> availability(String raw, String name) {
        return transaction(() -> { Session s=session(raw,false); boolean available = validUsername(name) && !Boolean.TRUE.equals(db.queryForObject("SELECT EXISTS(SELECT 1 FROM app.users WHERE username=?)",Boolean.class,name));
            return Map.of("available",available,"suggestions",suggestions(s.user.email.split("@")[0])); });
    }
    Map<String,Object> chooseUsername(String raw, String name) {
        if (!validUsername(name)) throw new ApiError(400,"invalid_username");
        return transaction(() -> {
            Session s=session(raw,false);
            if (s.user.username != null) throw new ApiError(409,"username_immutable");
            // Cross-user lock prevents unique violations aborting this transaction under a collision.
            lock("username:" + name);
            if (Boolean.TRUE.equals(db.queryForObject("SELECT EXISTS(SELECT 1 FROM app.users WHERE username=?)",Boolean.class,name))) throw new ApiError(409,"username_taken");
            db.update("UPDATE app.users SET username=? WHERE id=?",name,s.user.id); log(s.user.id,"username_chosen");
            return view(new Session(lockedUser(s.user.id),s.id,s.token));
        });
    }
    List<Map<String,Object>> sessions(String raw) {
        return transaction(() -> { Session s=session(raw,true);
            return db.queryForList("SELECT id,created_at,last_seen_at,expires_at FROM app.sessions WHERE user_id=? AND expires_at>? ORDER BY created_at",s.user.id,now()).stream().map(row -> Map.<String,Object>of(
                "id",row.get("id").toString(),"current",s.id.equals(row.get("id").toString()),"createdAt",row.get("created_at").toString(),"lastSeenAt",row.get("last_seen_at").toString(),"expiresAt",row.get("expires_at").toString())).toList();
        });
    }
    boolean revoke(String raw, String id) {
        UUID sessionId;
        try { sessionId=UUID.fromString(id); } catch (Exception e) { throw new ApiError(400,"invalid_session"); }
        return transaction(() -> { Session s=session(raw,true); db.update("DELETE FROM app.sessions WHERE id=? AND user_id=?",sessionId,s.user.id); log(s.user.id,"session_revoked"); return s.id.equals(id); });
    }
    void logout(String raw) {
        if (raw==null || !raw.matches("[A-Za-z0-9_-]{43}")) return;
        transaction(() -> {
            var rows=db.queryForList("SELECT user_id FROM app.sessions WHERE token_hash=?",Crypto.hash(raw));
            if (rows.isEmpty()) return null;
            long id=((Number)rows.getFirst().get("user_id")).longValue();
            db.queryForList("SELECT id FROM app.users WHERE id=? FOR UPDATE",id);
            // Signing out is safe even when the identity is locked, deleting or expired.
            if (db.update("DELETE FROM app.sessions WHERE token_hash=? AND user_id=?",Crypto.hash(raw),id)>0) log(id,"signout");
            return null;
        });
    }
}
