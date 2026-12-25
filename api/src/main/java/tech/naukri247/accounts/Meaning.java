package tech.naukri247.accounts;

import java.io.IOException;
import java.io.InputStream;
import java.util.Base64;
import java.util.Collection;
import java.util.HashMap;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Map;
import java.util.function.Supplier;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.core.env.Environment;
import org.springframework.stereotype.Component;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.json.JsonMapper;

/**
 * The profile side of matching by meaning: the switch, its three numbers and the profile vector.
 *
 * <p>A profile vector is a weighted sum of ready-made vectors for canonical skills and target
 * roles. It exists only while a search runs. It is never stored, logged or sent anywhere. {@link
 * JobVectors} holds the job side.
 */
@Component
final class Meaning {
  static final int SIZE = 384;
  static final String TABLE = "/meaning-table.json";
  private static final Logger LOG = LoggerFactory.getLogger(Meaning.class);

  /** Points per 1.0 of cosine, the cosine that changes nothing, and the most points either way. */
  record Rule(double step, double zero, int most, boolean combined) {
    Rule(double step, double zero, int most) {
      this(step, zero, most, false);
    }

    double adjustment(double cosine) {
      return Math.max(-most, Math.min(most, step * (cosine - zero)));
    }

    int points(double cosine) {
      return (int) Math.round(adjustment(cosine));
    }
  }

  /** A rule, or the reason why the feature is off. */
  record Setting(Rule rule, String off) {}

  private final Supplier<Table> source;
  private volatile Rule rule;
  private volatile Table table;
  private boolean unusable;

  @Autowired
  Meaning(Environment env) {
    this(env, Table::read);
  }

  Meaning(Environment env, Supplier<Table> source) {
    this.source = source;
    if (ScoringF.requested(env)) {
      rule = ScoringF.RULE;
      LOG.info("Scoring 2 requested");
      return;
    }
    var setting =
        setting(
            env.getProperty("NAUKRI247_MEANING_MATCH"),
            env.getProperty("NAUKRI247_MEANING_STEP"),
            env.getProperty("NAUKRI247_MEANING_ZERO"),
            env.getProperty("NAUKRI247_MEANING_MOST"));
    rule = setting.rule;
    if (rule == null) LOG.info("Match by meaning is off: {}", setting.off);
    else LOG.info("Match by meaning is on: {}", rule);
  }

  static Setting setting(String on, String step, String zero, String most) {
    if (on == null || !on.strip().equals("true"))
      return new Setting(null, "NAUKRI247_MEANING_MATCH is not true");
    Double a = number(step, 400);
    if (a == null) return new Setting(null, "NAUKRI247_MEANING_STEP is not a number from 0 to 400");
    Double b = number(zero, 1);
    if (b == null) return new Setting(null, "NAUKRI247_MEANING_ZERO is not a number from 0 to 1");
    Double c = number(most, 30);
    if (c == null || c != Math.rint(c))
      return new Setting(null, "NAUKRI247_MEANING_MOST is not a whole number from 0 to 30");
    return new Setting(new Rule(a, b, c.intValue()), null);
  }

  private static Double number(String raw, double highest) {
    if (raw == null || !raw.strip().matches("[0-9]{1,4}(\\.[0-9]{1,6})?")) return null;
    double value = Double.parseDouble(raw.strip());
    return value <= highest ? value : null;
  }

  /** Null while the feature is off. */
  Rule rule() {
    return rule;
  }

  /** For tests. The running API only reads its settings at the start. Off also drops the table. */
  void use(Rule next) {
    rule = next;
    if (next == null) table = null;
  }

  /**
   * Read on first use, so an API with the switch off does not keep it in memory. Null when the file
   * is unusable. That switches the feature off until the next start, with one warning.
   */
  Table table() {
    var known = table;
    if (known != null) return known;
    synchronized (this) {
      if (table != null || unusable) return table;
      try {
        table = source.get();
      } catch (IllegalStateException e) {
        unusable = true;
        rule = null;
        LOG.warn("Match by meaning is off: {}", e.getMessage());
      }
      return table;
    }
  }

  /**
   * What {@code crawler/tools/meaning/fit_table.py} wrote: one signed byte per number. Everything
   * in it is checked when it is read. One bad vector or number makes the whole table unusable.
   */
  static final class Table {
    final String model;
    final String recipe;
    final Map<String, byte[]> skills = new HashMap<>();
    final Map<String, byte[]> roles = new HashMap<>();
    private final Map<String, byte[]> firstRoles = new HashMap<>();
    private final byte[] bias;
    private final double biasScale, skillScale, roleScale, firstScale, skillPower, rolePower;

    private Table(JsonNode document) {
      model = document.path("model").asText();
      recipe = document.path("recipe").asText();
      if (document.path("size").asInt() != SIZE || model.isBlank() || recipe.isBlank())
        throw new IllegalStateException("incomplete meaning table");
      bias = vector(document.path("bias"));
      var scales = document.path("scales");
      biasScale = positive(scales.path("bias"));
      skillScale = positive(scales.path("skill"));
      roleScale = positive(scales.path("role"));
      firstScale = positive(scales.path("first"));
      skillPower = finite(document.path("powers").path("skill"));
      rolePower = finite(document.path("powers").path("role"));
      for (String quality : List.of("mean", "lowest_5_percent"))
        finite(document.path("closeness").path(quality));
      for (var skill : document.path("skills").properties())
        skills.put(Matching.canonicalKey(skill.getKey()), vector(skill.getValue()));
      for (var role : document.path("roles").properties()) {
        roles.put(role.getKey(), vector(role.getValue().path(0)));
        firstRoles.put(role.getKey(), vector(role.getValue().path(1)));
      }
      if (skills.isEmpty() || roles.isEmpty())
        throw new IllegalStateException("incomplete meaning table");
    }

    static Table read() {
      try (var in = Meaning.class.getResourceAsStream(TABLE)) {
        if (in == null) throw new IllegalStateException("meaning table is missing");
        return read(in);
      } catch (IOException e) {
        throw new IllegalStateException("unreadable meaning table", e);
      }
    }

    /** Whatever is wrong with the content, the failure is an {@link IllegalStateException}. */
    static Table read(InputStream in) {
      try {
        return new Table(JsonMapper.builder().build().readTree(in));
      } catch (IllegalStateException e) {
        throw e;
      } catch (RuntimeException e) {
        throw new IllegalStateException("unreadable meaning table", e);
      }
    }

    /**
     * Unit vector for canonical skill keys and target roles in their order. Names without a vector
     * are left out. Null when nothing is left. Whole numbers are summed first, so the order of the
     * skills cannot change the result.
     */
    float[] profile(Collection<String> skillKeys, List<String> targetRoles) {
      var skillSum = new int[SIZE];
      int knownSkills = 0;
      for (String key : skillKeys) if (add(skillSum, skills.get(key))) knownSkills++;
      var roleSum = new int[SIZE];
      byte[] first = null;
      int knownRoles = 0;
      for (String role : new LinkedHashSet<>(targetRoles)) {
        if (!add(roleSum, roles.get(role))) continue;
        if (knownRoles++ == 0) first = firstRoles.get(role);
      }
      if (knownSkills == 0 && knownRoles == 0) return null;
      double skillWeight = knownSkills == 0 ? 0 : skillScale / Math.pow(knownSkills, skillPower);
      // Same arithmetic as profile_vectors in fit_table.py.
      double roleWeight = knownRoles == 0 ? 0 : roleScale / Math.pow(knownRoles, rolePower);
      var sum = new double[SIZE];
      double square = 0;
      for (int i = 0; i < SIZE; i++) {
        sum[i] = bias[i] * biasScale + skillSum[i] * skillWeight + roleSum[i] * roleWeight;
        if (first != null) sum[i] += first[i] * firstScale;
        square += sum[i] * sum[i];
      }
      if (!(square > 0 && square < Double.POSITIVE_INFINITY)) return null;
      var unit = new float[SIZE];
      double length = Math.sqrt(square);
      for (int i = 0; i < SIZE; i++) unit[i] = (float) (sum[i] / length);
      return unit;
    }

    private static boolean add(int[] sum, byte[] vector) {
      if (vector == null) return false;
      for (int i = 0; i < SIZE; i++) sum[i] += vector[i];
      return true;
    }

    private static byte[] vector(JsonNode node) {
      byte[] vector = Base64.getDecoder().decode(node.asText());
      if (vector.length != SIZE) throw new IllegalStateException("wrong vector size");
      for (byte value : vector) if (value != 0) return vector;
      throw new IllegalStateException("empty vector in the meaning table");
    }

    private static double positive(JsonNode node) {
      double value = finite(node);
      if (!(value > 0)) throw new IllegalStateException("incomplete meaning table");
      return value;
    }

    private static double finite(JsonNode node) {
      if (!node.isNumber() || !Double.isFinite(node.asDouble()))
        throw new IllegalStateException("incomplete meaning table");
      return node.asDouble();
    }
  }
}
