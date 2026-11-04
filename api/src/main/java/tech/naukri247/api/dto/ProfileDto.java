package tech.naukri247.api.dto;

import java.math.BigDecimal;
import java.time.LocalDate;
import java.util.ArrayList;
import java.util.List;

public class ProfileDto {

    private Long userId;
    private String fullName;
    private String headline;
    private String currentCity;
    private String contactEmail;
    private String phone;
    private String githubUrl;
    private String linkedinUrl;
    private String portfolioUrl;
    private String leetcodeUrl;
    private String codeforcesUrl;
    private String otherUrl;
    private String summary;
    private BigDecimal yearsOfExperience;
    private boolean yoeOverride;
    private Integer noticePeriodDays;
    private LocalDate earliestJoiningDate;
    private LocalDate graduationDate;
    private boolean complete;

    private List<EducationDto> education = new ArrayList<>();
    private List<ExperienceDto> experience = new ArrayList<>();
    private List<ProjectDto> projects = new ArrayList<>();
    private List<SkillDto> skills = new ArrayList<>();
    private List<AchievementDto> achievements = new ArrayList<>();
    private List<CertificationDto> certifications = new ArrayList<>();
    private List<PublicationDto> publications = new ArrayList<>();
    private PreferencesDto preferences = new PreferencesDto();

    public static class EducationDto {
        private Long id;
        private String institute;
        private String degree;
        private String branch;
        private LocalDate startDate;
        private LocalDate endDate;
        private boolean current;
        private String cgpaOrPercent;
        private String[] coursework;
        private int sortOrder;

        public Long getId() { return id; }
        public void setId(Long id) { this.id = id; }
        public String getInstitute() { return institute; }
        public void setInstitute(String institute) { this.institute = institute; }
        public String getDegree() { return degree; }
        public void setDegree(String degree) { this.degree = degree; }
        public String getBranch() { return branch; }
        public void setBranch(String branch) { this.branch = branch; }
        public LocalDate getStartDate() { return startDate; }
        public void setStartDate(LocalDate startDate) { this.startDate = startDate; }
        public LocalDate getEndDate() { return endDate; }
        public void setEndDate(LocalDate endDate) { this.endDate = endDate; }
        public boolean isCurrent() { return current; }
        public void setCurrent(boolean current) { this.current = current; }
        public String getCgpaOrPercent() { return cgpaOrPercent; }
        public void setCgpaOrPercent(String cgpaOrPercent) { this.cgpaOrPercent = cgpaOrPercent; }
        public String[] getCoursework() { return coursework; }
        public void setCoursework(String[] coursework) { this.coursework = coursework; }
        public int getSortOrder() { return sortOrder; }
        public void setSortOrder(int sortOrder) { this.sortOrder = sortOrder; }
    }

    public static class ExperienceDto {
        private Long id;
        private String company;
        private String role;
        private String jobType; // full-time, internship, contract, freelance
        private LocalDate startDate;
        private LocalDate endDate;
        private boolean current;
        private String location;
        private String workMode;
        private String[] techUsed;
        private String[] bulletPoints;
        private int sortOrder;

        public Long getId() { return id; }
        public void setId(Long id) { this.id = id; }
        public String getCompany() { return company; }
        public void setCompany(String company) { this.company = company; }
        public String getRole() { return role; }
        public void setRole(String role) { this.role = role; }
        public String getJobType() { return jobType; }
        public void setJobType(String jobType) { this.jobType = jobType; }
        public LocalDate getStartDate() { return startDate; }
        public void setStartDate(LocalDate startDate) { this.startDate = startDate; }
        public LocalDate getEndDate() { return endDate; }
        public void setEndDate(LocalDate endDate) { this.endDate = endDate; }
        public boolean isCurrent() { return current; }
        public void setCurrent(boolean current) { this.current = current; }
        public String getLocation() { return location; }
        public void setLocation(String location) { this.location = location; }
        public String getWorkMode() { return workMode; }
        public void setWorkMode(String workMode) { this.workMode = workMode; }
        public String[] getTechUsed() { return techUsed; }
        public void setTechUsed(String[] techUsed) { this.techUsed = techUsed; }
        public String[] getBulletPoints() { return bulletPoints; }
        public void setBulletPoints(String[] bulletPoints) { this.bulletPoints = bulletPoints; }
        public int getSortOrder() { return sortOrder; }
        public void setSortOrder(int sortOrder) { this.sortOrder = sortOrder; }
    }

    public static class ProjectDto {
        private Long id;
        private String title;
        private String oneLiner;
        private String[] techStack;
        private String role;
        private boolean solo;
        private String dates;
        private String[] links;
        private String[] bulletPoints;
        private int sortOrder;

        public Long getId() { return id; }
        public void setId(Long id) { this.id = id; }
        public String getTitle() { return title; }
        public void setTitle(String title) { this.title = title; }
        public String getOneLiner() { return oneLiner; }
        public void setOneLiner(String oneLiner) { this.oneLiner = oneLiner; }
        public String[] getTechStack() { return techStack; }
        public void setTechStack(String[] techStack) { this.techStack = techStack; }
        public String getRole() { return role; }
        public void setRole(String role) { this.role = role; }
        public boolean isSolo() { return solo; }
        public void setSolo(boolean solo) { this.solo = solo; }
        public String getDates() { return dates; }
        public void setDates(String dates) { this.dates = dates; }
        public String[] getLinks() { return links; }
        public void setLinks(String[] links) { this.links = links; }
        public String[] getBulletPoints() { return bulletPoints; }
        public void setBulletPoints(String[] bulletPoints) { this.bulletPoints = bulletPoints; }
        public int getSortOrder() { return sortOrder; }
        public void setSortOrder(int sortOrder) { this.sortOrder = sortOrder; }
    }

    public static class SkillDto {
        private Long id;
        private String skillName;
        private String category;
        private String level; // beginner, intermediate, advanced
        private BigDecimal years;

        public Long getId() { return id; }
        public void setId(Long id) { this.id = id; }
        public String getSkillName() { return skillName; }
        public void setSkillName(String skillName) { this.skillName = skillName; }
        public String getCategory() { return category; }
        public void setCategory(String category) { this.category = category; }
        public String getLevel() { return level; }
        public void setLevel(String level) { this.level = level; }
        public BigDecimal getYears() { return years; }
        public void setYears(BigDecimal years) { this.years = years; }
    }

    public static class AchievementDto {
        private Long id;
        private String title;
        private String description;
        private LocalDate date;
        private String url;
        private int sortOrder;

        public Long getId() { return id; }
        public void setId(Long id) { this.id = id; }
        public String getTitle() { return title; }
        public void setTitle(String title) { this.title = title; }
        public String getDescription() { return description; }
        public void setDescription(String description) { this.description = description; }
        public LocalDate getDate() { return date; }
        public void setDate(LocalDate date) { this.date = date; }
        public String getUrl() { return url; }
        public void setUrl(String url) { this.url = url; }
        public int getSortOrder() { return sortOrder; }
        public void setSortOrder(int sortOrder) { this.sortOrder = sortOrder; }
    }

    public static class CertificationDto {
        private Long id;
        private String name;
        private String issuer;
        private LocalDate issueDate;
        private String url;
        private int sortOrder;

        public Long getId() { return id; }
        public void setId(Long id) { this.id = id; }
        public String getName() { return name; }
        public void setName(String name) { this.name = name; }
        public String getIssuer() { return issuer; }
        public void setIssuer(String issuer) { this.issuer = issuer; }
        public LocalDate getIssueDate() { return issueDate; }
        public void setIssueDate(LocalDate issueDate) { this.issueDate = issueDate; }
        public String getUrl() { return url; }
        public void setUrl(String url) { this.url = url; }
        public int getSortOrder() { return sortOrder; }
        public void setSortOrder(int sortOrder) { this.sortOrder = sortOrder; }
    }

    public static class PublicationDto {
        private Long id;
        private String title;
        private String publisher;
        private LocalDate publishDate;
        private String url;
        private int sortOrder;

        public Long getId() { return id; }
        public void setId(Long id) { this.id = id; }
        public String getTitle() { return title; }
        public void setTitle(String title) { this.title = title; }
        public String getPublisher() { return publisher; }
        public void setPublisher(String publisher) { this.publisher = publisher; }
        public LocalDate getPublishDate() { return publishDate; }
        public void setPublishDate(LocalDate publishDate) { this.publishDate = publishDate; }
        public String getUrl() { return url; }
        public void setUrl(String url) { this.url = url; }
        public int getSortOrder() { return sortOrder; }
        public void setSortOrder(int sortOrder) { this.sortOrder = sortOrder; }
    }

    public static class PreferencesDto {
        private String[] targetRoles;
        private String[] jobTypes;
        private String[] workModes;
        private String[] preferredLocations;
        private boolean openToRelocate;
        private BigDecimal minSalaryLakhs;
        private BigDecimal minStipendThousands;
        private String[] companyTypes;

        public String[] getTargetRoles() { return targetRoles; }
        public void setTargetRoles(String[] targetRoles) { this.targetRoles = targetRoles; }
        public String[] getJobTypes() { return jobTypes; }
        public void setJobTypes(String[] jobTypes) { this.jobTypes = jobTypes; }
        public String[] getWorkModes() { return workModes; }
        public void setWorkModes(String[] workModes) { this.workModes = workModes; }
        public String[] getPreferredLocations() { return preferredLocations; }
        public void setPreferredLocations(String[] preferredLocations) { this.preferredLocations = preferredLocations; }
        public boolean isOpenToRelocate() { return openToRelocate; }
        public void setOpenToRelocate(boolean openToRelocate) { this.openToRelocate = openToRelocate; }
        public BigDecimal getMinSalaryLakhs() { return minSalaryLakhs; }
        public void setMinSalaryLakhs(BigDecimal minSalaryLakhs) { this.minSalaryLakhs = minSalaryLakhs; }
        public BigDecimal getMinStipendThousands() { return minStipendThousands; }
        public void setMinStipendThousands(BigDecimal minStipendThousands) { this.minStipendThousands = minStipendThousands; }
        public String[] getCompanyTypes() { return companyTypes; }
        public void setCompanyTypes(String[] companyTypes) { this.companyTypes = companyTypes; }
    }

    // Getters and Setters for ProfileDto
    public Long getUserId() { return userId; }
    public void setUserId(Long userId) { this.userId = userId; }
    public String getFullName() { return fullName; }
    public void setFullName(String fullName) { this.fullName = fullName; }
    public String getHeadline() { return headline; }
    public void setHeadline(String headline) { this.headline = headline; }
    public String getCurrentCity() { return currentCity; }
    public void setCurrentCity(String currentCity) { this.currentCity = currentCity; }
    public String getContactEmail() { return contactEmail; }
    public void setContactEmail(String contactEmail) { this.contactEmail = contactEmail; }
    public String getPhone() { return phone; }
    public void setPhone(String phone) { this.phone = phone; }
    public String getGithubUrl() { return githubUrl; }
    public void setGithubUrl(String githubUrl) { this.githubUrl = githubUrl; }
    public String getLinkedinUrl() { return linkedinUrl; }
    public void setLinkedinUrl(String linkedinUrl) { this.linkedinUrl = linkedinUrl; }
    public String getPortfolioUrl() { return portfolioUrl; }
    public void setPortfolioUrl(String portfolioUrl) { this.portfolioUrl = portfolioUrl; }
    public String getLeetcodeUrl() { return leetcodeUrl; }
    public void setLeetcodeUrl(String leetcodeUrl) { this.leetcodeUrl = leetcodeUrl; }
    public String getCodeforcesUrl() { return codeforcesUrl; }
    public void setCodeforcesUrl(String codeforcesUrl) { this.codeforcesUrl = codeforcesUrl; }
    public String getOtherUrl() { return otherUrl; }
    public void setOtherUrl(String otherUrl) { this.otherUrl = otherUrl; }
    public String getSummary() { return summary; }
    public void setSummary(String summary) { this.summary = summary; }
    public BigDecimal getYearsOfExperience() { return yearsOfExperience; }
    public void setYearsOfExperience(BigDecimal yearsOfExperience) { this.yearsOfExperience = yearsOfExperience; }
    public boolean isYoeOverride() { return yoeOverride; }
    public void setYoeOverride(boolean yoeOverride) { this.yoeOverride = yoeOverride; }
    public Integer getNoticePeriodDays() { return noticePeriodDays; }
    public void setNoticePeriodDays(Integer noticePeriodDays) { this.noticePeriodDays = noticePeriodDays; }
    public LocalDate getEarliestJoiningDate() { return earliestJoiningDate; }
    public void setEarliestJoiningDate(LocalDate earliestJoiningDate) { this.earliestJoiningDate = earliestJoiningDate; }
    public LocalDate getGraduationDate() { return graduationDate; }
    public void setGraduationDate(LocalDate graduationDate) { this.graduationDate = graduationDate; }
    public boolean isComplete() { return complete; }
    public void setComplete(boolean complete) { this.complete = complete; }

    public List<EducationDto> getEducation() { return education; }
    public void setEducation(List<EducationDto> education) { this.education = education != null ? education : new ArrayList<>(); }
    public List<ExperienceDto> getExperience() { return experience; }
    public void setExperience(List<ExperienceDto> experience) { this.experience = experience != null ? experience : new ArrayList<>(); }
    public List<ProjectDto> getProjects() { return projects; }
    public void setProjects(List<ProjectDto> projects) { this.projects = projects != null ? projects : new ArrayList<>(); }
    public List<SkillDto> getSkills() { return skills; }
    public void setSkills(List<SkillDto> skills) { this.skills = skills != null ? skills : new ArrayList<>(); }
    public List<AchievementDto> getAchievements() { return achievements; }
    public void setAchievements(List<AchievementDto> achievements) { this.achievements = achievements != null ? achievements : new ArrayList<>(); }
    public List<CertificationDto> getCertifications() { return certifications; }
    public void setCertifications(List<CertificationDto> certifications) { this.certifications = certifications != null ? certifications : new ArrayList<>(); }
    public List<PublicationDto> getPublications() { return publications; }
    public void setPublications(List<PublicationDto> publications) { this.publications = publications != null ? publications : new ArrayList<>(); }
    public PreferencesDto getPreferences() { return preferences; }
    public void setPreferences(PreferencesDto preferences) { this.preferences = preferences != null ? preferences : new PreferencesDto(); }
}
