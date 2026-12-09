package tech.naukri247.accounts;

import java.sql.Timestamp;
import java.time.Instant;
import java.util.List;
import java.util.Map;
import java.util.UUID;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.stereotype.Component;
import org.springframework.transaction.PlatformTransactionManager;
import org.springframework.transaction.TransactionDefinition;
import org.springframework.transaction.support.TransactionTemplate;
import tools.jackson.databind.json.JsonMapper;

/** Append-only admin audit. Successful changes share the caller's transaction. */
@Component
class AdminAudit {
  private final JdbcTemplate db;
  private final java.time.Clock clock;
  private final TransactionTemplate independent;
  private final JsonMapper json = JsonMapper.builder().build();

  AdminAudit(JdbcTemplate db, java.time.Clock clock, PlatformTransactionManager tx) {
    this.db = db;
    this.clock = clock;
    independent = new TransactionTemplate(tx);
    independent.setPropagationBehavior(TransactionDefinition.PROPAGATION_REQUIRES_NEW);
  }

  void ok(
      AdminContext ctx,
      String action,
      String targetType,
      String targetId,
      String reason,
      Map<String, Object> summary) {
    write(ctx, action, targetType, targetId, reason, summary, "ok");
  }

  /** Denied and failed attempts commit even when the change rolls back. */
  void terminal(
      AdminContext ctx,
      String action,
      String targetType,
      String targetId,
      String reason,
      Map<String, Object> summary,
      String outcome) {
    independent.execute(
        ignored -> {
          write(ctx, action, targetType, targetId, reason, summary, outcome);
          return null;
        });
  }

  private void write(
      AdminContext ctx,
      String action,
      String targetType,
      String targetId,
      String reason,
      Map<String, Object> summary,
      String outcome) {
    String body;
    try {
      body = json.writeValueAsString(summary == null ? Map.of() : summary);
    } catch (Exception e) {
      throw new ApiError(500, "admin_unavailable");
    }
    db.update(
        """
        INSERT INTO jobs.admin_audit_events(
          at, actor_account_id, actor_roles, admin_session_id, action, target_type, target_id,
          reason, summary, outcome, request_id)
        VALUES (?,?,CASE WHEN ? = '' THEN ARRAY[]::text[] ELSE string_to_array(?, ',') END,?,?,?,?,?,CAST(? AS jsonb),?,?)
        """,
        Timestamp.from(clock.instant()),
        ctx == null ? null : ctx.accountId(),
        ctx == null || ctx.roles.isEmpty() ? "" : String.join(",", ctx.roles),
        ctx == null || ctx.roles.isEmpty() ? "" : String.join(",", ctx.roles),
        ctx == null ? null : ctx.adminSessionId,
        action,
        targetType,
        targetId,
        reason,
        body,
        outcome,
        ctx == null ? null : ctx.requestId);
  }

  Map<String, Object> page(
      Long actor, String action, String target, Instant from, Instant to, String cursor) {
    UUID cursorId = null;
    Instant cursorAt = null;
    if (cursor != null && !cursor.isBlank()) {
      try {
        String raw =
            new String(
                java.util.Base64.getUrlDecoder().decode(cursor),
                java.nio.charset.StandardCharsets.UTF_8);
        int split = raw.indexOf('|');
        cursorAt = Instant.ofEpochMilli(Long.parseLong(raw.substring(0, split)));
        cursorId = UUID.fromString(raw.substring(split + 1));
      } catch (Exception e) {
        throw new ApiError(422, "invalid");
      }
    }
    var rows =
        db.queryForList(
            """
            SELECT id, at, actor_account_id, actor_roles, admin_session_id, action, target_type,
                   target_id, reason, summary, outcome, request_id
            FROM jobs.admin_audit_events
            WHERE (?::bigint IS NULL OR actor_account_id = ?)
              AND (?::text IS NULL OR action = ?)
              AND (?::text IS NULL OR target_type = ? OR target_id = ?)
              AND (?::timestamptz IS NULL OR at >= ?)
              AND (?::timestamptz IS NULL OR at <= ?)
              AND (?::timestamptz IS NULL OR (at, id) < (?::timestamptz, ?::uuid))
            ORDER BY at DESC, id DESC
            LIMIT 51
            """,
            actor,
            actor,
            action,
            action,
            target,
            target,
            target,
            from == null ? null : Timestamp.from(from),
            from == null ? null : Timestamp.from(from),
            to == null ? null : Timestamp.from(to),
            to == null ? null : Timestamp.from(to),
            cursorAt == null ? null : Timestamp.from(cursorAt),
            cursorAt == null ? null : Timestamp.from(cursorAt),
            cursorId);
    boolean more = rows.size() > 50;
    if (more) rows = rows.subList(0, 50);
    var items = rows.stream().map(AdminAudit::view).toList();
    String next = null;
    if (more && !items.isEmpty()) {
      var last = rows.getLast();
      Instant at = AdminRows.instant(last.get("at"));
      next =
          java.util.Base64.getUrlEncoder()
              .withoutPadding()
              .encodeToString(
                  (at.toEpochMilli() + "|" + last.get("id"))
                      .getBytes(java.nio.charset.StandardCharsets.UTF_8));
    }
    var body = new java.util.LinkedHashMap<String, Object>();
    body.put("items", items);
    body.put("next", next);
    return body;
  }

  String csv(Long actor, String action, String target, Instant from, Instant to) {
    var page = page(actor, action, target, from, to, null);
    @SuppressWarnings("unchecked")
    var items = (List<Map<String, Object>>) page.get("items");
    var out = new StringBuilder();
    out.append(
        "id,at,actor_account_id,actor_roles,admin_session_id,action,target_type,target_id,reason,outcome,request_id,summary\n");
    for (var row : items) out.append(line(row));
    return out.toString();
  }

  private static String line(Map<String, Object> row) {
    return java.util.stream.Stream.of(
                row.get("id"),
                row.get("at"),
                row.get("actorAccountId"),
                row.get("actorRoles"),
                row.get("adminSessionId"),
                row.get("action"),
                row.get("targetType"),
                row.get("targetId"),
                row.get("reason"),
                row.get("outcome"),
                row.get("requestId"),
                row.get("summary"))
            .map(AdminAudit::cell)
            .reduce((a, b) -> a + "," + b)
            .orElse("")
        + "\n";
  }

  private static String cell(Object value) {
    String text = value == null ? "" : value.toString();
    return "\"" + text.replace("\"", "\"\"") + "\"";
  }

  private static Map<String, Object> view(Map<String, Object> row) {
    var body = new java.util.LinkedHashMap<String, Object>();
    body.put("id", row.get("id").toString());
    body.put("at", AdminRows.instant(row.get("at")).toString());
    body.put("actorAccountId", row.get("actor_account_id"));
    body.put("actorRoles", AdminRows.texts(row.get("actor_roles")));
    body.put(
        "adminSessionId",
        row.get("admin_session_id") == null ? null : row.get("admin_session_id").toString());
    body.put("action", row.get("action"));
    body.put("targetType", row.get("target_type"));
    body.put("targetId", row.get("target_id"));
    body.put("reason", row.get("reason"));
    body.put("outcome", row.get("outcome"));
    body.put("requestId", row.get("request_id"));
    body.put("summary", row.get("summary") == null ? Map.of() : row.get("summary").toString());
    return body;
  }
}

final class AdminRows {
  private AdminRows() {}

  static java.time.Instant instant(Object value) {
    if (value instanceof java.sql.Timestamp ts) return ts.toInstant();
    if (value instanceof java.time.OffsetDateTime odt) return odt.toInstant();
    if (value instanceof java.time.Instant instant) return instant;
    throw new IllegalStateException("timestamp");
  }

  static UUID uuid(Object value) {
    if (value instanceof UUID id) return id;
    return UUID.fromString(value.toString());
  }

  static List<String> texts(Object value) {
    if (value == null) return List.of();
    if (value instanceof String[] array) return List.of(array);
    if (value instanceof java.sql.Array array) {
      try {
        Object raw = array.getArray();
        if (raw instanceof String[] items) return List.of(items);
      } catch (Exception e) {
        throw new IllegalStateException("roles");
      }
    }
    if (value instanceof String text) {
      if (text.isBlank() || text.equals("{}")) return List.of();
      String body = text.startsWith("{") ? text.substring(1, text.length() - 1) : text;
      if (body.isBlank()) return List.of();
      return List.of(body.split(","));
    }
    return List.of();
  }

  static long num(Object value) {
    return ((Number) value).longValue();
  }
}
