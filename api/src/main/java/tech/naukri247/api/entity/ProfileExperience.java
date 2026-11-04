package tech.naukri247.api.entity;

import jakarta.persistence.Column;
import jakarta.persistence.Convert;
import jakarta.persistence.Entity;
import jakarta.persistence.GeneratedValue;
import jakarta.persistence.GenerationType;
import jakarta.persistence.Id;
import jakarta.persistence.Table;

import java.time.LocalDate;

@Entity
@Table(name = "profile_experience", schema = "app")
public class ProfileExperience {

    @Id
    @GeneratedValue(strategy = GenerationType.IDENTITY)
    private Long id;

    @Column(name = "user_id", nullable = false)
    private Long userId;

    @Column(nullable = false)
    private String company;

    @Column(nullable = false)
    private String role;

    @Column(name = "job_type", nullable = false)
    private String jobType; // full-time, internship, contract, freelance

    @Column(name = "start_date")
    private LocalDate startDate;

    @Column(name = "end_date")
    private LocalDate endDate;

    @Column(name = "is_current", nullable = false)
    private boolean current;

    private String location;

    @Column(name = "work_mode")
    private String workMode; // onsite, hybrid, remote

    @Convert(converter = StringArrayConverter.class)
    @Column(name = "tech_used", columnDefinition = "text[]")
    private String[] techUsed;

    @Convert(converter = StringArrayConverter.class)
    @Column(name = "bullet_points", columnDefinition = "text[]")
    private String[] bulletPoints;

    @Column(name = "sort_order", nullable = false)
    private int sortOrder;

    public ProfileExperience() {
        this.jobType = "full-time";
        this.current = false;
        this.sortOrder = 0;
    }

    public Long getId() {
        return id;
    }

    public void setId(Long id) {
        this.id = id;
    }

    public Long getUserId() {
        return userId;
    }

    public void setUserId(Long userId) {
        this.userId = userId;
    }

    public String getCompany() {
        return company;
    }

    public void setCompany(String company) {
        this.company = company;
    }

    public String getRole() {
        return role;
    }

    public void setRole(String role) {
        this.role = role;
    }

    public String getJobType() {
        return jobType;
    }

    public void setJobType(String jobType) {
        this.jobType = jobType;
    }

    public LocalDate getStartDate() {
        return startDate;
    }

    public void setStartDate(LocalDate startDate) {
        this.startDate = startDate;
    }

    public LocalDate getEndDate() {
        return endDate;
    }

    public void setEndDate(LocalDate endDate) {
        this.endDate = endDate;
    }

    public boolean isCurrent() {
        return current;
    }

    public void setCurrent(boolean current) {
        this.current = current;
    }

    public String getLocation() {
        return location;
    }

    public void setLocation(String location) {
        this.location = location;
    }

    public String getWorkMode() {
        return workMode;
    }

    public void setWorkMode(String workMode) {
        this.workMode = workMode;
    }

    public String[] getTechUsed() {
        return techUsed;
    }

    public void setTechUsed(String[] techUsed) {
        this.techUsed = techUsed;
    }

    public String[] getBulletPoints() {
        return bulletPoints;
    }

    public void setBulletPoints(String[] bulletPoints) {
        this.bulletPoints = bulletPoints;
    }

    public int getSortOrder() {
        return sortOrder;
    }

    public void setSortOrder(int sortOrder) {
        this.sortOrder = sortOrder;
    }
}
