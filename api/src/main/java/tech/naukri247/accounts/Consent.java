package tech.naukri247.accounts;

import java.time.LocalDate;
import org.springframework.core.env.Environment;

final class Consent {
  private Consent() {}

  // Keep these two lines verbatim: web/src/legal.test.ts checks them against the live notice.
  static final LocalDate TERMS = LocalDate.parse("2026-12-13");
  static final LocalDate PRIVACY = LocalDate.parse("2026-12-25");

  // Single place for the new Terms and Privacy versions when NAUKRI247_PUBLIC_PROFILES=on.
  // Replace both dates with the actual release day when launching.
  static final LocalDate PUBLIC_PROFILES_TERMS = LocalDate.parse("2027-01-15");
  static final LocalDate PUBLIC_PROFILES_PRIVACY = LocalDate.parse("2027-01-15");

  static LocalDate activeTerms(Environment env) {
    return PublicProfiles.enabled(env) ? PUBLIC_PROFILES_TERMS : TERMS;
  }

  static LocalDate activePrivacy(Environment env) {
    return PublicProfiles.enabled(env) ? PUBLIC_PROFILES_PRIVACY : PRIVACY;
  }

  static void require(Object accepted) {
    if (!Boolean.TRUE.equals(accepted)) throw new ApiError(400, "acceptance_required");
  }

  static boolean pending(Accounts a, long id) {
    if (!PublicProfiles.enabled(a.environment)) {
      // Accept >= TERMS so users who signed up or accepted while the switch was on are never
      // locked out or asked again after switching back off.
      return !Boolean.TRUE.equals(
          a.db.queryForObject(
              "SELECT EXISTS (SELECT FROM app.account_consent WHERE user_id=? AND"
                  + " terms_version>=?)",
              Boolean.class,
              id,
              TERMS));
    }
    return pending(a, id, PUBLIC_PROFILES_TERMS, PUBLIC_PROFILES_PRIVACY);
  }

  static boolean pending(Accounts a, long id, LocalDate terms, LocalDate privacy) {
    return !Boolean.TRUE.equals(
        a.db.queryForObject(
            """
            SELECT EXISTS (
              SELECT 1 FROM app.account_consent
              WHERE user_id=? AND terms_version>=? AND privacy_version>=?
            ) OR EXISTS (
              SELECT 1 FROM app.account_privacy_consent
              WHERE user_id=? AND terms_version>=? AND privacy_version>=?
            )
            """,
            Boolean.class,
            id,
            terms,
            privacy,
            id,
            terms,
            privacy));
  }

  static void stage(Accounts a, Object flow) {
    a.db.update(
        "UPDATE app.auth_flows SET accepted_terms=?,accepted_privacy=?,accepted_at=? WHERE id=?",
        activeTerms(a.environment),
        activePrivacy(a.environment),
        a.now(),
        flow);
  }

  static void complete(Accounts a, long id, Object flow) {
    boolean pp = PublicProfiles.enabled(a.environment);
    LocalDate terms = activeTerms(a.environment);
    LocalDate privacy = activePrivacy(a.environment);
    if (!pp) {
      int count =
          a.db.update(
              """
              INSERT INTO app.account_consent(user_id,terms_version,privacy_version,accepted_at,method)
              SELECT ?,accepted_terms,accepted_privacy,accepted_at,
                     CASE WHEN kind='google' THEN 'google' ELSE 'password' END
              FROM app.auth_flows WHERE id=? AND accepted_terms>=? AND accepted_privacy>=?
              """,
              id,
              flow,
              terms,
              privacy);
      if (count != 1) throw new ApiError(409, "acceptance_required");
      return;
    }
    int recorded =
        a.db.update(
            """
            INSERT INTO app.account_privacy_consent(user_id,terms_version,privacy_version,accepted_at,method)
            SELECT ?,accepted_terms,accepted_privacy,accepted_at,
                   CASE WHEN kind='google' THEN 'google' ELSE 'password' END
            FROM app.auth_flows WHERE id=? AND accepted_terms=? AND accepted_privacy=?
            """,
            id,
            flow,
            terms,
            privacy);
    if (recorded != 1) throw new ApiError(409, "acceptance_required");
    a.db.update(
        """
        INSERT INTO app.account_consent(user_id,terms_version,privacy_version,accepted_at,method)
        SELECT ?,accepted_terms,accepted_privacy,accepted_at,
               CASE WHEN kind='google' THEN 'google' ELSE 'password' END
        FROM app.auth_flows WHERE id=? AND accepted_terms=? AND accepted_privacy=?
        ON CONFLICT (user_id,terms_version) DO NOTHING
        """,
        id,
        flow,
        terms,
        privacy);
    EmailAlerts.startDefaultInTx(a, id);
  }

  static void reaccept(Accounts a, String token) {
    reaccept(a, token, activeTerms(a.environment), activePrivacy(a.environment));
  }

  static void reaccept(Accounts a, String token, LocalDate terms, LocalDate privacy) {
    a.transaction(
        () -> {
          long id = a.session(token, true).user().id();
          var now = a.now();
          a.db.update(
              """
              INSERT INTO app.account_consent(user_id,terms_version,privacy_version,accepted_at,method)
              VALUES (?,?,?,?,'reaccept') ON CONFLICT (user_id,terms_version) DO NOTHING
              """,
              id,
              terms,
              privacy,
              now);
          if (PublicProfiles.enabled(a.environment)) {
            a.db.update(
                """
                INSERT INTO app.account_privacy_consent(user_id,terms_version,privacy_version,accepted_at,method)
                VALUES (?,?,?,?,'reaccept') ON CONFLICT (user_id,terms_version,privacy_version) DO NOTHING
                """,
                id,
                terms,
                privacy,
                now);
            if (terms.equals(PUBLIC_PROFILES_TERMS) && privacy.equals(PUBLIC_PROFILES_PRIVACY)) {
              EmailAlerts.startDefaultInTx(a, id);
            }
          }
          return null;
        });
  }
}
