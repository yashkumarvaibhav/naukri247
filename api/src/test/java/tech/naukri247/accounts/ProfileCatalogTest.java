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

  @Test
  void registryAliasesAndProfileStrength() {
    var catalog = new ProfileCatalog();
    assertEquals("SQL Server", catalog.resolve("MS SQL"));
    assertEquals("Node.js", catalog.resolve("Node JS"));
    assertEquals("HTML", catalog.resolve("HTML 5"));
    assertEquals("C#", catalog.resolve("C#.NET"));
    assertEquals("Redshift", catalog.resolve("AWS Redshift"));
    assertEquals("Tailwind CSS", catalog.resolve("Tailwind"));
    assertEquals("CKA", catalog.resolve("Certified Kubernetes Administrator"));
    assertEquals("Trino", catalog.resolve("Trino"));
    assertEquals("Power BI", catalog.resolve("PowerBI"));
    assertEquals("PL/SQL", catalog.resolve("PL/SQL"));
    assertEquals("C++", catalog.resolve("C++"));
    var p = Profiles.JSON.createObjectNode();
    var skills = p.putArray("skills");
    skills.addObject().put("name", "AWS Redshift").put("level", "beginner").put("years", 5);
    skills.addObject().put("name", "Redshift").put("level", "advanced").put("years", 2);
    var merged = new Profiles(null, catalog).skills(p, "skills");
    assertEquals(1, merged.size());
    assertEquals("Redshift", merged.get(0).get("name").asText());
    assertEquals("advanced", merged.get(0).get("level").asText());
    assertEquals(5, merged.get(0).get("years").asInt());
  }
}
