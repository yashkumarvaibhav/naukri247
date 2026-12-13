package tech.naukri247.accounts;

/** For tests that insert users directly instead of signing up. */
final class ConsentFixture {
  static void accepted(Accounts a, long id) {
    a.db.update(
        "INSERT INTO app.account_consent VALUES (?,?,?,?,'password') ON CONFLICT DO NOTHING",
        id,
        Consent.TERMS,
        Consent.PRIVACY,
        a.now());
  }
}
