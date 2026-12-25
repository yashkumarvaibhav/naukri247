package tech.naukri247.accounts;

import java.util.*;

/** Only registry strings may reach this projection. Never format a value from the document. */
final class JudgeFacts {
  private JudgeFacts() {}

  // facts-1 labels differ from some editor labels.
  private static final Map<String, String> ROLES =
      Map.ofEntries(
          Map.entry("software_general", "Software engineering"),
          Map.entry("backend", "Backend"),
          Map.entry("frontend", "Frontend"),
          Map.entry("full_stack", "Full stack"),
          Map.entry("mobile", "Mobile"),
          Map.entry("ai_ml", "AI and machine learning"),
          Map.entry("data_science", "Data science"),
          Map.entry("data_engineering", "Data engineering"),
          Map.entry("data_analytics", "Data analytics"),
          Map.entry("devops_cloud", "DevOps and cloud"),
          Map.entry("qa_test", "QA and testing"),
          Map.entry("security", "Security"),
          Map.entry("it_systems", "IT systems"),
          Map.entry("product_management", "Product management"),
          Map.entry("ui_ux", "UI and UX design"),
          Map.entry("technical_program", "Technical program management"),
          Map.entry("engineering_management", "Engineering management"),
          Map.entry("solutions_architecture", "Solutions architecture"),
          Map.entry("devrel_techwriting", "Developer relations and technical writing"),
          Map.entry("embedded_firmware", "Embedded and firmware"),
          Map.entry("hardware_general", "Hardware engineering"),
          Map.entry("asic_digital_design", "ASIC and digital design"),
          Map.entry("design_verification", "Design verification"),
          Map.entry("physical_design", "Physical design"),
          Map.entry("dft", "DFT"),
          Map.entry("analog_mixed_signal", "Analog and mixed signal"),
          Map.entry("post_silicon_validation", "Post-silicon validation"),
          Map.entry("fpga", "FPGA"),
          Map.entry("board_hardware", "Board hardware"),
          Map.entry("semiconductor_process", "Semiconductor process"),
          Map.entry("cad_eda", "CAD and EDA"));

  // Exact aliases from crawler/internal/filter/location.go, no substring matching.
  private static final Map<String, String> CITIES =
      Map.ofEntries(
          Map.entry("new delhi", "Delhi NCR"),
          Map.entry("delhi ncr", "Delhi NCR"),
          Map.entry("greater noida", "Noida"),
          Map.entry("navi mumbai", "Navi Mumbai"),
          Map.entry("thiruvananthapuram", "Thiruvananthapuram"),
          Map.entry("trivandrum", "Thiruvananthapuram"),
          Map.entry("visakhapatnam", "Visakhapatnam"),
          Map.entry("secunderabad", "Hyderabad"),
          Map.entry("gandhinagar", "Gandhinagar"),
          Map.entry("bhubaneswar", "Bhubaneswar"),
          Map.entry("coimbatore", "Coimbatore"),
          Map.entry("puducherry", "Puducherry"),
          Map.entry("pondicherry", "Puducherry"),
          Map.entry("vijayawada", "Vijayawada"),
          Map.entry("mangaluru", "Mangaluru"),
          Map.entry("mangalore", "Mangaluru"),
          Map.entry("kozhikode", "Kozhikode"),
          Map.entry("bangalore", "Bengaluru"),
          Map.entry("bengaluru", "Bengaluru"),
          Map.entry("hyderabad", "Hyderabad"),
          Map.entry("gurugram", "Gurugram"),
          Map.entry("gurgaon", "Gurugram"),
          Map.entry("mumbai", "Mumbai"),
          Map.entry("bombay", "Mumbai"),
          Map.entry("chennai", "Chennai"),
          Map.entry("madras", "Chennai"),
          Map.entry("kolkata", "Kolkata"),
          Map.entry("calcutta", "Kolkata"),
          Map.entry("ahmedabad", "Ahmedabad"),
          Map.entry("vadodara", "Vadodara"),
          Map.entry("baroda", "Vadodara"),
          Map.entry("chandigarh", "Chandigarh"),
          Map.entry("indore", "Indore"),
          Map.entry("jaipur", "Jaipur"),
          Map.entry("lucknow", "Lucknow"),
          Map.entry("nagpur", "Nagpur"),
          Map.entry("mysuru", "Mysuru"),
          Map.entry("mysore", "Mysuru"),
          Map.entry("noida", "Noida"),
          Map.entry("faridabad", "Faridabad"),
          Map.entry("ghaziabad", "Ghaziabad"),
          Map.entry("pune", "Pune"),
          Map.entry("poona", "Pune"),
          Map.entry("surat", "Surat"),
          Map.entry("kochi", "Kochi"),
          Map.entry("cochin", "Kochi"),
          Map.entry("calicut", "Kozhikode"),
          Map.entry("vizag", "Visakhapatnam"),
          Map.entry("panaji", "Panaji"),
          Map.entry("guwahati", "Guwahati"),
          Map.entry("bhopal", "Bhopal"),
          Map.entry("patna", "Patna"),
          Map.entry("ranchi", "Ranchi"),
          Map.entry("dehradun", "Dehradun"),
          Map.entry("mohali", "Mohali"),
          Map.entry("madurai", "Madurai"),
          Map.entry("nashik", "Nashik"),
          Map.entry("rajkot", "Rajkot"),
          Map.entry("agra", "Agra"),
          Map.entry("varanasi", "Varanasi"),
          Map.entry("prayagraj", "Prayagraj"),
          Map.entry("allahabad", "Prayagraj"),
          Map.entry("amritsar", "Amritsar"),
          Map.entry("ludhiana", "Ludhiana"),
          Map.entry("kanpur", "Kanpur"),
          Map.entry("jamshedpur", "Jamshedpur"),
          Map.entry("raipur", "Raipur"),
          Map.entry("cuttack", "Cuttack"),
          Map.entry("shimla", "Shimla"),
          Map.entry("srinagar", "Srinagar"),
          Map.entry("siliguri", "Siliguri"),
          Map.entry("thane", "Thane"),
          Map.entry("goa", "Goa"),
          Map.entry("delhi", "Delhi NCR"),
          Map.entry("hosur", "Hosur"),
          Map.entry("sriperumbudur", "Sriperumbudur"),
          Map.entry("oragadam", "Oragadam"),
          Map.entry("manesar", "Manesar"),
          Map.entry("sanand", "Sanand"),
          Map.entry("chakan", "Chakan"),
          Map.entry("ranjangaon", "Ranjangaon"),
          Map.entry("bawal", "Bawal"),
          Map.entry("neemrana", "Neemrana"),
          Map.entry("dharwad", "Dharwad"),
          Map.entry("hubballi", "Hubballi"),
          Map.entry("hubli", "Hubballi"),
          Map.entry("belagavi", "Belagavi"),
          Map.entry("belgaum", "Belagavi"),
          Map.entry("vellore", "Vellore"),
          Map.entry("tiruchirappalli", "Tiruchirappalli"),
          Map.entry("trichy", "Tiruchirappalli"),
          Map.entry("tirupati", "Tirupati"),
          Map.entry("sri city", "Sri City"),
          Map.entry("dahej", "Dahej"),
          Map.entry("halol", "Halol"),
          Map.entry("pithampur", "Pithampur"),
          Map.entry("aurangabad", "Aurangabad"),
          Map.entry("kakkanad", "Kakkanad"),
          Map.entry("bommasandra", "Bommasandra"),
          Map.entry("attibele", "Attibele"),
          Map.entry("siruseri", "Siruseri"),
          Map.entry("sholinganallur", "Sholinganallur"),
          Map.entry("thoraipakkam", "Thoraipakkam"),
          Map.entry("ncr", "Delhi NCR"));

  static String render(
      ProfileCatalog catalog, Matching.PreparedSkills skills, Matching.SearchQuery q) {
    var held =
        new TreeSet<String>(
            (a, b) -> Arrays.compare(a.codePoints().toArray(), b.codePoints().toArray()));
    for (var key : skills.strength().keySet()) {
      if (!key.startsWith("k:")) continue;
      var name = catalog.canonical.get(key.substring(2));
      if (name != null) held.add(name);
    }
    var roles = q.roles().stream().map(ROLES::get).filter(Objects::nonNull).toList();
    var cities = new TreeSet<String>();
    if (!Matching.anywhereInIndia(q.locations())) {
      for (String place : q.locations()) {
        var name = CITIES.get(place.toLowerCase(Locale.ROOT));
        if (name != null) cities.add(name);
      }
    }
    var modes = q.workModes().stream().map(Matching::mode).filter(s -> !s.isEmpty()).toList();
    return "Target roles: "
        + join(roles, "no preference")
        + "\nSkills: "
        + String.join(", ", held)
        + "\nExperience searched: "
        + years(q.experienceMin(), q.experienceMax())
        + "\nCities: "
        + join(cities, "any in India")
        + ". Work mode: "
        + join(modes, "no preference")
        + ". Remote from India: "
        + (q.remoteIndia() ? "yes." : "no.");
  }

  private static String join(Collection<String> names, String empty) {
    return names.isEmpty() ? empty : String.join(", ", names);
  }

  private static String years(Integer min, Integer max) {
    if (max == null) return min == null ? "any years" : min + "+ years";
    int start = min == null ? 0 : min;
    return (start == max ? String.valueOf(start) : start + " to " + max) + " years";
  }
}
