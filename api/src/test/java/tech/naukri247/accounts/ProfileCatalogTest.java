package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.assertEquals;

import org.junit.jupiter.api.Test;

class ProfileCatalogTest {
  @Test
  void everyExportedCrawlerSkillResolvesToItsCanonicalName() {
    var catalog = new ProfileCatalog();
    for (var skill : catalog.document.get("skills")) {
      String name = skill.get("Name").asText();
      assertEquals(name, catalog.resolve(name), name);
    }
  }
}
