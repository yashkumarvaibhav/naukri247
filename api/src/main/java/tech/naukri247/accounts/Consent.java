package tech.naukri247.accounts;

import java.time.LocalDate;

final class Consent {
  private Consent() {}

  static final LocalDate TERMS = LocalDate.parse("2026-12-13");
  static final LocalDate PRIVACY = LocalDate.parse("2026-12-25");

  static void require(Object accepted) {
    if (!Boolean.TRUE.equals(accepted)) throw new ApiError(400, "acceptance_required");
  }

  static boolean pending(Accounts a, long id) {
    return !a.db.queryForObject(
        "SELECT EXISTS (SELECT FROM app.account_consent WHERE user_id=? AND terms_version=?)",
        Boolean.class,
        id,
        TERMS);
  }

  static void stage(Accounts a, Object flow) {
    a.db.update(
        "UPDATE app.auth_flows SET accepted_terms=?,accepted_privacy=?,accepted_at=? WHERE id=?",
        TERMS,
        PRIVACY,
        a.now(),
        flow);
  }

  static void complete(Accounts a, long id, Object flow) {
    int count =
        a.db.update(
            """
            INSERT INTO app.account_consent(user_id,terms_version,privacy_version,accepted_at,method)
            SELECT ?,accepted_terms,accepted_privacy,accepted_at,
                   CASE WHEN kind='google' THEN 'google' ELSE 'password' END
            FROM app.auth_flows WHERE id=? AND accepted_terms=? AND accepted_privacy=?
            """,
            id,
            flow,
            TERMS,
            PRIVACY);
    if (count != 1) throw new ApiError(409, "acceptance_required");
  }

  static void reaccept(Accounts a, String token) {
    a.transaction(
        () -> {
          long id = a.session(token, true).user().id();
          a.db.update(
              """
              INSERT INTO app.account_consent(user_id,terms_version,privacy_version,accepted_at,method)
              VALUES (?,?,?,?,'reaccept') ON CONFLICT (user_id,terms_version) DO NOTHING
              """,
              id,
              TERMS,
              PRIVACY,
              a.now());
          return null;
        });
  }
}
