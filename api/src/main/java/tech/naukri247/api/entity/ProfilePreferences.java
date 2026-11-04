package tech.naukri247.api.entity;

import jakarta.persistence.Column;
import jakarta.persistence.Convert;
import jakarta.persistence.Entity;
import jakarta.persistence.Id;
import jakarta.persistence.Table;

import java.math.BigDecimal;

@Entity
@Table(name = "profile_preferences", schema = "app")
public class ProfilePreferences {

    @Id
    @Column(name = "user_id")
    private Long userId;

    @Convert(converter = StringArrayConverter.class)
    @Column(name = "target_roles", columnDefinition = "text[]")
    private String[] targetRoles; // sub-domains from taxonomy

    @Convert(converter = StringArrayConverter.class)
    @Column(name = "job_types", columnDefinition = "text[]")
    private String[] jobTypes; // full-time, internship, contract, part-time

    @Convert(converter = StringArrayConverter.class)
    @Column(name = "work_modes", columnDefinition = "text[]")
    private String[] workModes; // remote, hybrid, onsite

    @Convert(converter = StringArrayConverter.class)
    @Column(name = "preferred_locations", columnDefinition = "text[]")
    private String[] preferredLocations;

    @Column(name = "open_to_relocate", nullable = false)
    private boolean openToRelocate;

    @Column(name = "min_salary_lakhs", precision = 5, scale = 2)
    private BigDecimal minSalaryLakhs;

    @Column(name = "min_stipend_thousands", precision = 5, scale = 2)
    private BigDecimal minStipendThousands;

    @Convert(converter = StringArrayConverter.class)
    @Column(name = "company_types", columnDefinition = "text[]")
    private String[] companyTypes;

    public ProfilePreferences() {
        this.openToRelocate = false;
    }

    public ProfilePreferences(Long userId) {
        this();
        this.userId = userId;
    }

    public Long getUserId() {
        return userId;
    }

    public void setUserId(Long userId) {
        this.userId = userId;
    }

    public String[] getTargetRoles() {
        return targetRoles;
    }

    public void setTargetRoles(String[] targetRoles) {
        this.targetRoles = targetRoles;
    }

    public String[] getJobTypes() {
        return jobTypes;
    }

    public void setJobTypes(String[] jobTypes) {
        this.jobTypes = jobTypes;
    }

    public String[] getWorkModes() {
        return workModes;
    }

    public void setWorkModes(String[] workModes) {
        this.workModes = workModes;
    }

    public String[] getPreferredLocations() {
        return preferredLocations;
    }

    public void setPreferredLocations(String[] preferredLocations) {
        this.preferredLocations = preferredLocations;
    }

    public boolean isOpenToRelocate() {
        return openToRelocate;
    }

    public void setOpenToRelocate(boolean openToRelocate) {
        this.openToRelocate = openToRelocate;
    }

    public BigDecimal getMinSalaryLakhs() {
        return minSalaryLakhs;
    }

    public void setMinSalaryLakhs(BigDecimal minSalaryLakhs) {
        this.minSalaryLakhs = minSalaryLakhs;
    }

    public BigDecimal getMinStipendThousands() {
        return minStipendThousands;
    }

    public void setMinStipendThousands(BigDecimal minStipendThousands) {
        this.minStipendThousands = minStipendThousands;
    }

    public String[] getCompanyTypes() {
        return companyTypes;
    }

    public void setCompanyTypes(String[] companyTypes) {
        this.companyTypes = companyTypes;
    }
}
