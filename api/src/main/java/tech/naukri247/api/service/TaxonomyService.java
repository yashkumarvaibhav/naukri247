package tech.naukri247.api.service;

import org.springframework.stereotype.Service;

import java.util.List;
import java.util.Map;

@Service
public class TaxonomyService {

    public record SubDomain(String id, String name, String domain) {}
    public record Domain(String id, String name, List<SubDomain> subdomains) {}

    private final List<Domain> domains = List.of(
            new Domain("software_it", "Software & IT", List.of(
                    new SubDomain("software_general", "Software engineering (general)", "software_it"),
                    new SubDomain("backend", "Backend", "software_it"),
                    new SubDomain("frontend", "Frontend", "software_it"),
                    new SubDomain("full_stack", "Full stack", "software_it"),
                    new SubDomain("mobile", "Mobile", "software_it"),
                    new SubDomain("ai_ml", "AI / ML", "software_it"),
                    new SubDomain("data_science", "Data science", "software_it"),
                    new SubDomain("data_engineering", "Data engineering", "software_it"),
                    new SubDomain("data_analytics", "Data / BI analytics", "software_it"),
                    new SubDomain("devops_cloud", "DevOps / Cloud / SRE", "software_it"),
                    new SubDomain("qa_test", "QA / Test", "software_it"),
                    new SubDomain("security", "Security", "software_it"),
                    new SubDomain("it_systems", "IT support & enterprise systems", "software_it"),
                    new SubDomain("product_management", "Product management", "software_it"),
                    new SubDomain("ui_ux", "UI / UX design", "software_it"),
                    new SubDomain("technical_program", "Technical program / project management", "software_it"),
                    new SubDomain("engineering_management", "Engineering leadership", "software_it"),
                    new SubDomain("solutions_architecture", "Solutions / technical architecture", "software_it"),
                    new SubDomain("devrel_techwriting", "DevRel / technical writing", "software_it")
            )),
            new Domain("hardware_electronics", "Chips & Electronics", List.of(
                    new SubDomain("hardware_general", "Hardware / electronics (general)", "hardware_electronics"),
                    new SubDomain("asic_digital_design", "Digital / ASIC / RTL design", "hardware_electronics"),
                    new SubDomain("design_verification", "Design verification", "hardware_electronics"),
                    new SubDomain("physical_design", "Physical design / STA", "hardware_electronics"),
                    new SubDomain("dft", "DFT / test", "hardware_electronics"),
                    new SubDomain("analog_mixed_signal", "Analog / mixed-signal / RF", "hardware_electronics"),
                    new SubDomain("post_silicon_validation", "Post-silicon validation", "hardware_electronics"),
                    new SubDomain("fpga", "FPGA / prototyping", "hardware_electronics"),
                    new SubDomain("embedded_firmware", "Embedded / firmware", "hardware_electronics"),
                    new SubDomain("board_hardware", "Board / electronics hardware", "hardware_electronics"),
                    new SubDomain("semiconductor_process", "Semiconductor process & devices", "hardware_electronics"),
                    new SubDomain("cad_eda", "CAD / EDA", "hardware_electronics")
            ))
    );

    private final Map<String, SubDomain> subDomainIndex;

    public TaxonomyService() {
        var map = new java.util.HashMap<String, SubDomain>();
        for (Domain d : domains) {
            for (SubDomain s : d.subdomains()) {
                map.put(s.id(), s);
            }
        }
        this.subDomainIndex = Map.copyOf(map);
    }

    public List<Domain> getDomains() {
        return domains;
    }

    public boolean isValidSubDomain(String id) {
        return id != null && subDomainIndex.containsKey(id.trim().toLowerCase());
    }

    public SubDomain getSubDomain(String id) {
        return id == null ? null : subDomainIndex.get(id.trim().toLowerCase());
    }
}
