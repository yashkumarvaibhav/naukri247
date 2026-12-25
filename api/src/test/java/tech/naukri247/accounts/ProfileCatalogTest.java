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
      for (var alias : skill.get("Aliases"))
        assertEquals(name, catalog.resolve(alias.asText()), alias.asText());
    }
  }

  @Test
  void jobWeightingKeepsProfileSpellingsAndStoredNames() {
    var catalog = new ProfileCatalog();
    assertEquals("SAP", catalog.resolve("SAP"));
    assertEquals("SAP ECC", catalog.resolve("SAP ERP Central Component"));
    assertEquals("SAP PP", catalog.resolve("SAP Production Planning"));
    assertEquals("SAP Security", catalog.resolve("SAP GRC"));
    assertEquals("Data modeling", catalog.resolve("database design"));
    assertEquals("User acceptance testing", catalog.resolve("UAT"));
    assertEquals("RDBMS", catalog.resolve("rdbms"));
    assertEquals("API design", catalog.resolve("api design"));
    assertEquals("Change data capture", catalog.resolve("change data capture"));
    assertEquals("CDC", catalog.resolve("CDC"));
    assertEquals("API development", catalog.resolve("building APIs"));
    assertEquals("Relational databases", catalog.resolve("relational database"));
    assertEquals("Root cause analysis", catalog.resolve("RCA"));
    assertEquals("Cybersecurity", catalog.resolve("cyber-security"));
    assertEquals("GD&T", catalog.resolve("GD&T"));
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
    assertEquals("Power BI", catalog.resolve("  POWER_bi "));
    assertEquals("Node.js", catalog.resolve("Node-JS"));
    assertEquals("C#", catalog.resolve("C sharp"));
    assertEquals(".NET", catalog.resolve(".NET"));
    assertEquals("CI/CD", catalog.resolve("CI/CD"));
    assertEquals("GitHub Copilot", catalog.resolve("GitHub-Copilot"));
    assertEquals("SAP S/4HANA", catalog.resolve("s/4hana"));
    assertEquals("Microsoft Certified Azure Fundamentals", catalog.resolve("AZ-900"));
    assertEquals("ASP.NET", catalog.resolve("ASP.NET"));
    assertEquals("JUnit", catalog.resolve("JUnit 5"));
    assertEquals("PCIe", catalog.resolve("PCIe Gen5"));
    assertEquals("DDR", catalog.resolve("DDR4"));
    assertEquals("DDR", catalog.resolve("DDR5"));
    assertEquals("Linux", catalog.resolve("Linux administration"));
    assertEquals("Data Structures", catalog.resolve("DSA"));
    assertEquals("IBM ACE", catalog.resolve("IBM App Connect Enterprise"));
    assertEquals("SAFe", catalog.resolve("Scaled Agile"));
    assertEquals("Azure Resource Manager", catalog.resolve("Azure ARM"));
    assertEquals("PCIe", catalog.resolve("PCIe Gen6"));
    assertEquals("HBM", catalog.resolve("HBM3"));
    assertEquals("USB", catalog.resolve("USB4"));
    assertEquals("ARM", catalog.resolve("ARMv8"));
    assertEquals("AXI", catalog.resolve("AXI4"));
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

  @Test
  void storedSkillsAndResumeListsUseTheSameCatalog() {
    var catalog = new ProfileCatalog();
    var profiles = new Profiles(null, catalog);
    var p = Profiles.JSON.createObjectNode();
    var list = p.putArray("projects").addObject().putArray("skills");
    list.addObject().put("name", "Tailwind").put("level", "advanced");
    list.addObject().put("name", "Tailwind CSS").put("level", "beginner").put("years", 4);
    list.addObject().put("name", "Collaborator").put("custom", false);
    var skills = profiles.storedProfile(p).get("projects").get(0).get("skills");
    assertEquals(2, skills.size());
    assertEquals("Tailwind CSS", skills.get(0).get("name").asText());
    assertEquals("advanced", skills.get(0).get("level").asText());
    assertEquals(4, skills.get(0).get("years").asInt());
    assertEquals(true, skills.get(1).get("custom").asBoolean());
    var resume = new ResumeRules(catalog).skills("HTML/CSS, PL/SQL, Embedded C/ C/ C++, EKS/GKE");
    assertEquals(8, resume.size());
    assertEquals("PL/SQL", resume.get(2).get("name").asText());
    assertEquals("Google Kubernetes Engine", resume.get(7).get("name").asText());
  }

  @Test
  void resumeServiceGroupsAndCompoundSlashes() {
    var rules = new ResumeRules(new ProfileCatalog());
    var grouped = rules.skills("AWS (Lambda, S3), CI/CD/PL/SQL, C#.NET, Node JS, HTML 5");
    assertEquals(8, grouped.size());
    assertEquals("AWS", grouped.get(0).get("name").asText());
    assertEquals("AWS Lambda", grouped.get(1).get("name").asText());
    assertEquals("Amazon S3", grouped.get(2).get("name").asText());
    assertEquals("CI/CD", grouped.get(3).get("name").asText());
    assertEquals("PL/SQL", grouped.get(4).get("name").asText());
    assertEquals("C#", grouped.get(5).get("name").asText());
    assertEquals("Node.js", grouped.get(6).get("name").asText());
    assertEquals("HTML", grouped.get(7).get("name").asText());
  }
}
