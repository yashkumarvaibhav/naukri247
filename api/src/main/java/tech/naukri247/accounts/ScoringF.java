package tech.naukri247.accounts;

import org.springframework.core.env.Environment;

/** MA-14. All marks stay fractional until the final percentage. */
final class ScoringF {
  static final Meaning.Rule RULE = new Meaning.Rule(250, 0.73, 30, true);

  static boolean requested(Environment env) {
    return "2".equals(env.getProperty("NAUKRI247_SCORING"));
  }

  record Marks(int percent, String reason) {
    int shown(boolean stated) {
      return stated ? percent : Math.min(percent, 59);
    }
  }

  static Marks marks(
      Matching.Components parts, double cosine, boolean hasRoles, Double level, Integer years) {
    double base =
        (45 * parts.skills() + 20 * parts.role() + 25 * parts.experience() + 10 * parts.location())
            / 1000.0;
    double meaning = 0;
    if (!Double.isNaN(cosine)) {
      if (!hasRoles) cosine = 0.86 * cosine + 0.169;
      meaning = RULE.adjustment(cosine);
    }
    double gap = years == null || level == null ? 0 : level - personLevel(years);
    double senior = 16 * Math.max(0, gap - 0.6);
    double junior = 12 * Math.max(0, -gap - 0.6);
    String reason = "";
    if (senior >= 5) reason = "The work looks more senior than your years.";
    if (junior >= 5) reason = "The work looks more junior than your years.";
    int percent = Math.clamp(Math.round(base + meaning - senior - junior - 13), 0, 100);
    return new Marks(percent, reason);
  }

  private static double personLevel(int years) {
    if (years == 0) return 0.7;
    if (years <= 1) return 1.2;
    if (years <= 3) return 1.7;
    if (years <= 5) return 2.4;
    return years <= 8 ? 3.0 : 3.6;
  }

  // Loaded.cosine divides two floats. Between 0.5 and 1 each float is an exact multiple of
  // 2^-24. Outside that interval either role setting saturates. Zero encodes no vector.
  // Retain every significant bit in the three bytes previously used for score, band and points.
  static void store(byte[] bytes, int index, double cosine) {
    int code =
        Double.isNaN(cosine) ? 0 : 1 + (int) ((Math.clamp(cosine, 0.5, 1) - 0.5) * (1 << 24));
    int offset = 3 * index;
    bytes[offset] = (byte) (code >>> 16);
    bytes[offset + 1] = (byte) (code >>> 8);
    bytes[offset + 2] = (byte) code;
  }

  static double restore(byte[] bytes, int index) {
    int offset = 3 * index;
    int code =
        (bytes[offset] & 255) << 16 | (bytes[offset + 1] & 255) << 8 | (bytes[offset + 2] & 255);
    return code == 0 ? Double.NaN : 0.5 + (code - 1) / 16777216.0;
  }
}
