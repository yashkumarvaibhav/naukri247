package tech.naukri247.accounts;

import java.util.*;
import java.util.regex.Pattern;
import org.springframework.stereotype.Component;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.json.JsonMapper;

/** Canonical names are stable string keys, never invented jobs.skills serial IDs. */
@Component
public class ProfileCatalog {
  final JsonNode document;
  final Map<String, String> canonical = new LinkedHashMap<>();
  final Map<String, String> aliases = new LinkedHashMap<>();
  final Set<String> roles = new HashSet<>();

  ProfileCatalog() {
    try (var in = getClass().getResourceAsStream("/profile-catalog.json")) {
      document = JsonMapper.builder().build().readTree(in);
      var ids = new HashSet<String>();
      for (var skill : document.get("skills")) {
        String name = skill.get("Name").asText();
        String id = skill.get("ID").asText();
        if (norm(name).isEmpty()
            || canonical.putIfAbsent(norm(name), name) != null
            || id.isBlank()
            || !ids.add(id)
            || skill.path("Category").asText().isBlank()
            || !skill.path("Aliases").isArray()
            || !skill.path("Families").isArray()
            || !skill.path("Implies").isArray()
            || !Set.of("technology", "practice", "standard", "certification")
                .contains(skill.path("Kind").asText()))
          throw new IllegalStateException("invalid skill");
      }
      for (var skill : document.get("skills")) {
        for (var alias : skill.get("Aliases")) {
          String key = norm(alias.asText());
          if (key.isEmpty()
              || canonical.containsKey(key)
              || aliases.putIfAbsent(key, skill.get("Name").asText()) != null)
            throw new IllegalStateException("ambiguous skill alias");
        }
      }
      for (var role : document.get("roles")) roles.add(role.get("id").asText());
      if (canonical.size() != document.path("skillCount").asInt()
          || roles.size() != 31
          || !document
              .path("sources")
              .path("crawler/internal/skills/registry.json")
              .asText()
              .matches("[0-9a-f]{64}")
          || !"Kubernetes".equals(resolve("k8s"))
          || !"Power BI".equals(resolve("PowerBI"))
          || !"Trino".equals(resolve("Trino"))
          || !"UVM".equals(resolve("UVM"))) throw new IllegalStateException("incomplete catalog");
    } catch (Exception e) {
      throw new IllegalStateException(
          "Profile catalog must be generated and parity checked in CI", e);
    }
  }

  private static final Pattern SEPARATORS = Pattern.compile("[^\\p{L}\\p{N}+#./]+");
  private static final Pattern SPACES = Pattern.compile("\\s+");

  static String norm(String value) {
    String lower = value.strip().toLowerCase(Locale.ROOT);
    String words = SEPARATORS.matcher(lower).replaceAll(" ").strip();
    return SPACES.matcher(words).replaceAll(" ");
  }

  String resolve(String value) {
    var key = norm(value);
    return canonical.containsKey(key) ? canonical.get(key) : aliases.get(key);
  }
}
