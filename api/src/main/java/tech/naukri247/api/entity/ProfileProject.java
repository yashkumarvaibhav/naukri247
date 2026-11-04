package tech.naukri247.api.entity;

import jakarta.persistence.Column;
import jakarta.persistence.Convert;
import jakarta.persistence.Entity;
import jakarta.persistence.GeneratedValue;
import jakarta.persistence.GenerationType;
import jakarta.persistence.Id;
import jakarta.persistence.Table;

@Entity
@Table(name = "profile_projects", schema = "app")
public class ProfileProject {

    @Id
    @GeneratedValue(strategy = GenerationType.IDENTITY)
    private Long id;

    @Column(name = "user_id", nullable = false)
    private Long userId;

    @Column(nullable = false)
    private String title;

    @Column(name = "one_liner")
    private String oneLiner;

    @Convert(converter = StringArrayConverter.class)
    @Column(name = "tech_stack", columnDefinition = "text[]")
    private String[] techStack;

    private String role;

    @Column(name = "is_solo", nullable = false)
    private boolean solo;

    private String dates;

    @Convert(converter = StringArrayConverter.class)
    @Column(name = "links", columnDefinition = "text[]")
    private String[] links;

    @Convert(converter = StringArrayConverter.class)
    @Column(name = "bullet_points", columnDefinition = "text[]")
    private String[] bulletPoints;

    @Column(name = "sort_order", nullable = false)
    private int sortOrder;

    public ProfileProject() {
        this.solo = false;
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

    public String getTitle() {
        return title;
    }

    public void setTitle(String title) {
        this.title = title;
    }

    public String getOneLiner() {
        return oneLiner;
    }

    public void setOneLiner(String oneLiner) {
        this.oneLiner = oneLiner;
    }

    public String[] getTechStack() {
        return techStack;
    }

    public void setTechStack(String[] techStack) {
        this.techStack = techStack;
    }

    public String getRole() {
        return role;
    }

    public void setRole(String role) {
        this.role = role;
    }

    public boolean isSolo() {
        return solo;
    }

    public void setSolo(boolean solo) {
        this.solo = solo;
    }

    public String getDates() {
        return dates;
    }

    public void setDates(String dates) {
        this.dates = dates;
    }

    public String[] getLinks() {
        return links;
    }

    public void setLinks(String[] links) {
        this.links = links;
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
