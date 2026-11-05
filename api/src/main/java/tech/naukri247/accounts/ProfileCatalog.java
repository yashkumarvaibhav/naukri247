package tech.naukri247.accounts;

import java.util.*;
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
      for (var skill : document.get("skills"))
        canonical.put(norm(skill.get("Name").asText()), skill.get("Name").asText());
      // Preserve classifier-first source order. Explicit canonical selection always wins.
      for (var skill : document.get("skills")) {
        if (skill.get("Aliases").isArray())
          for (var alias : skill.get("Aliases"))
            aliases.putIfAbsent(norm(alias.asText()), skill.get("Name").asText());
      }
      for (var role : document.get("roles")) roles.add(role.get("id").asText());
      if (canonical.size() < 2000 || roles.size() != 31)
        throw new IllegalStateException("incomplete catalog");
    } catch (Exception e) {
      throw new IllegalStateException(
          "Profile catalog must be generated and parity checked in CI", e);
    }
  }

  static String norm(String value) {
    return value
        .strip()
        .toLowerCase(Locale.ROOT)
        .replaceAll("[^\\p{L}\\p{N}+#./]+", " ")
        .strip()
        .replaceAll("\\s+", " ");
  }

  String resolve(String value) {
    var key = norm(value);
    return canonical.containsKey(key) ? canonical.get(key) : aliases.get(key);
  }
}
