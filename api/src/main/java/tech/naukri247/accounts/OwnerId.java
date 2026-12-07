package tech.naukri247.accounts;

/**
 * The one optional server setting that may read the owner dashboard. A client header, cookie or
 * query cannot supply it. Missing, blank and non-canonical values deny access and do not stop the
 * rest of the API.
 */
final class OwnerId {
  static final String PROPERTY = "NAUKRI247_OWNER_ACCOUNT_ID";

  private OwnerId() {}

  /** A canonical positive long, with no sign, spaces, leading zero or exponent. */
  static Long parse(String raw) {
    if (raw == null || !raw.matches("[1-9][0-9]{0,18}")) return null;
    try {
      long id = Long.parseLong(raw);
      return id > 0 ? id : null;
    } catch (NumberFormatException e) {
      return null;
    }
  }

  static boolean matches(String raw, long sessionUser) {
    Long owner = parse(raw);
    return owner != null && owner.longValue() == sessionUser;
  }
}
