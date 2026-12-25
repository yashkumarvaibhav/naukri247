package tech.naukri247.accounts;

import java.util.*;
import org.springframework.core.env.Environment;
import org.springframework.stereotype.Component;

/** Shared by the SQL filters, the scorer and the ranked cards. */
@Component
final class RoleLabels {
  private final Map<String, List<String>> byField = new LinkedHashMap<>();
  private volatile boolean enabled;

  RoleLabels(ProfileCatalog catalog, Environment env) {
    enabled = !ScoringF.requested(env) && "on".equals(env.getProperty("NAUKRI247_READ_ROLES"));
    for (var role : catalog.document.get("roles")) {
      for (var field : role.get("domains")) {
        byField
            .computeIfAbsent(field.asText(), key -> new ArrayList<>())
            .add(role.get("id").asText());
      }
    }
  }

  boolean enabled() {
    return enabled;
  }

  // Integration tests alternate settings. Production reads the environment only at startup.
  void use(boolean on) {
    enabled = on;
  }

  List<String> inField(String field) {
    return byField.getOrDefault(field, List.of());
  }

  List<String> fields(List<String> labels, List<String> fallback) {
    var fields = new ArrayList<String>(2);
    byField.forEach(
        (field, roles) -> {
          if (!Collections.disjoint(roles, labels)) fields.add(field);
        });
    return fields.isEmpty() ? fallback : fields;
  }

  private static List<String> neighbors(String role) {
    return switch (role) {
      case "full_stack" -> List.of("backend", "frontend");
      case "backend", "frontend" -> List.of("full_stack");
      default -> List.of();
    };
  }

  static Set<String> includingNear(List<String> wanted) {
    var accepted = new LinkedHashSet<>(wanted);
    for (var role : wanted) accepted.addAll(neighbors(role));
    return accepted;
  }

  static String nearTarget(String label, Collection<String> wanted) {
    for (String target : neighbors(label)) if (wanted.contains(target)) return target;
    return null;
  }
}
