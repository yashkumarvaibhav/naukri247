package tech.naukri247.api.service;

import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;
import tech.naukri247.api.dto.ProfileDto;
import tech.naukri247.api.entity.*;
import tech.naukri247.api.repository.*;

import java.math.BigDecimal;
import java.math.RoundingMode;
import java.time.Instant;
import java.time.LocalDate;
import java.time.temporal.ChronoUnit;
import java.util.ArrayList;
import java.util.List;
import java.util.Optional;

@Service
public class ProfileService {

    private final ProfileRepository profileRepository;
    private final ProfileEducationRepository educationRepository;
    private final ProfileExperienceRepository experienceRepository;
    private final ProfileProjectRepository projectRepository;
    private final ProfileSkillRepository skillRepository;
    private final ProfileAchievementRepository achievementRepository;
    private final ProfileCertificationRepository certificationRepository;
    private final ProfilePublicationRepository publicationRepository;
    private final ProfilePreferencesRepository preferencesRepository;

    public ProfileService(
            ProfileRepository profileRepository,
            ProfileEducationRepository educationRepository,
            ProfileExperienceRepository experienceRepository,
            ProfileProjectRepository projectRepository,
            ProfileSkillRepository skillRepository,
            ProfileAchievementRepository achievementRepository,
            ProfileCertificationRepository certificationRepository,
            ProfilePublicationRepository publicationRepository,
            ProfilePreferencesRepository preferencesRepository) {
        this.profileRepository = profileRepository;
        this.educationRepository = educationRepository;
        this.experienceRepository = experienceRepository;
        this.projectRepository = projectRepository;
        this.skillRepository = skillRepository;
        this.achievementRepository = achievementRepository;
        this.certificationRepository = certificationRepository;
        this.publicationRepository = publicationRepository;
        this.preferencesRepository = preferencesRepository;
    }

    @Transactional(readOnly = true)
    public Optional<ProfileDto> getProfile(Long userId) {
        Optional<Profile> pOpt = profileRepository.findByUserId(userId);
        if (pOpt.isEmpty()) {
            return Optional.empty();
        }
        Profile p = pOpt.get();
        ProfileDto dto = toDto(p);

        // Load related sections
        dto.setEducation(educationRepository.findAllByUserIdOrderBySortOrderAscStartDateDesc(userId).stream().map(this::toDto).toList());
        dto.setExperience(experienceRepository.findAllByUserIdOrderBySortOrderAscStartDateDesc(userId).stream().map(this::toDto).toList());
        dto.setProjects(projectRepository.findAllByUserIdOrderBySortOrderAsc(userId).stream().map(this::toDto).toList());
        dto.setSkills(skillRepository.findAllByUserIdOrderByIdAsc(userId).stream().map(this::toDto).toList());
        dto.setAchievements(achievementRepository.findAllByUserIdOrderBySortOrderAscDateDesc(userId).stream().map(this::toDto).toList());
        dto.setCertifications(certificationRepository.findAllByUserIdOrderBySortOrderAscIssueDateDesc(userId).stream().map(this::toDto).toList());
        dto.setPublications(publicationRepository.findAllByUserIdOrderBySortOrderAscPublishDateDesc(userId).stream().map(this::toDto).toList());

        preferencesRepository.findByUserId(userId).ifPresent(pref -> dto.setPreferences(toDto(pref)));

        return Optional.of(dto);
    }

    @Transactional
    public ProfileDto saveProfile(Long userId, ProfileDto input) {
        Profile profile = profileRepository.findByUserId(userId).orElseGet(() -> {
            Profile p = new Profile();
            p.setUserId(userId);
            return p;
        });

        profile.setFullName(input.getFullName() != null ? input.getFullName().trim() : "");
        profile.setHeadline(input.getHeadline());
        profile.setCurrentCity(input.getCurrentCity());
        profile.setContactEmail(input.getContactEmail());
        profile.setPhone(input.getPhone());
        profile.setGithubUrl(input.getGithubUrl());
        profile.setLinkedinUrl(input.getLinkedinUrl());
        profile.setPortfolioUrl(input.getPortfolioUrl());
        profile.setLeetcodeUrl(input.getLeetcodeUrl());
        profile.setCodeforcesUrl(input.getCodeforcesUrl());
        profile.setOtherUrl(input.getOtherUrl());
        profile.setSummary(input.getSummary());
        profile.setNoticePeriodDays(input.getNoticePeriodDays());
        profile.setEarliestJoiningDate(input.getEarliestJoiningDate());
        profile.setGraduationDate(input.getGraduationDate());
        profile.setYoeOverride(input.isYoeOverride());

        // Replace education
        educationRepository.deleteAllByUserId(userId);
        if (input.getEducation() != null) {
            int order = 0;
            for (var ed : input.getEducation()) {
                ProfileEducation entity = new ProfileEducation();
                entity.setUserId(userId);
                entity.setInstitute(ed.getInstitute() != null ? ed.getInstitute().trim() : "");
                entity.setDegree(ed.getDegree() != null ? ed.getDegree().trim() : "");
                entity.setBranch(ed.getBranch());
                entity.setStartDate(ed.getStartDate());
                entity.setEndDate(ed.getEndDate());
                entity.setCurrent(ed.isCurrent());
                entity.setCgpaOrPercent(ed.getCgpaOrPercent());
                entity.setCoursework(ed.getCoursework());
                entity.setSortOrder(order++);
                educationRepository.save(entity);
            }
        }

        // Replace experience & compute YOE
        experienceRepository.deleteAllByUserId(userId);
        if (input.getExperience() != null) {
            int order = 0;
            for (var exp : input.getExperience()) {
                ProfileExperience entity = new ProfileExperience();
                entity.setUserId(userId);
                entity.setCompany(exp.getCompany() != null ? exp.getCompany().trim() : "");
                entity.setRole(exp.getRole() != null ? exp.getRole().trim() : "");
                entity.setJobType(exp.getJobType() != null ? exp.getJobType().trim().toLowerCase() : "full-time");
                entity.setStartDate(exp.getStartDate());
                entity.setEndDate(exp.getEndDate());
                entity.setCurrent(exp.isCurrent());
                entity.setLocation(exp.getLocation());
                entity.setWorkMode(exp.getWorkMode());
                entity.setTechUsed(exp.getTechUsed());
                entity.setBulletPoints(exp.getBulletPoints());
                entity.setSortOrder(order++);
                experienceRepository.save(entity);
            }
        }

        // PR-2: compute YOE from full-time experience unless override is set
        if (input.isYoeOverride() && input.getYearsOfExperience() != null) {
            profile.setYearsOfExperience(input.getYearsOfExperience());
        } else {
            profile.setYearsOfExperience(computeYoe(input.getExperience()));
        }

        // Replace projects
        projectRepository.deleteAllByUserId(userId);
        if (input.getProjects() != null) {
            int order = 0;
            for (var proj : input.getProjects()) {
                ProfileProject entity = new ProfileProject();
                entity.setUserId(userId);
                entity.setTitle(proj.getTitle() != null ? proj.getTitle().trim() : "");
                entity.setOneLiner(proj.getOneLiner());
                entity.setTechStack(proj.getTechStack());
                entity.setRole(proj.getRole());
                entity.setSolo(proj.isSolo());
                entity.setDates(proj.getDates());
                entity.setLinks(proj.getLinks());
                entity.setBulletPoints(proj.getBulletPoints());
                entity.setSortOrder(order++);
                projectRepository.save(entity);
            }
        }

        // Replace skills
        skillRepository.deleteAllByUserId(userId);
        if (input.getSkills() != null) {
            for (var sk : input.getSkills()) {
                if (sk.getSkillName() != null && !sk.getSkillName().isBlank()) {
                    ProfileSkill entity = new ProfileSkill();
                    entity.setUserId(userId);
                    entity.setSkillName(sk.getSkillName().trim());
                    entity.setCategory(sk.getCategory() != null ? sk.getCategory().trim().toLowerCase() : "tool");
                    entity.setLevel(sk.getLevel());
                    entity.setYears(sk.getYears());
                    skillRepository.save(entity);
                }
            }
        }

        // Replace achievements
        achievementRepository.deleteAllByUserId(userId);
        if (input.getAchievements() != null) {
            int order = 0;
            for (var ach : input.getAchievements()) {
                ProfileAchievement entity = new ProfileAchievement();
                entity.setUserId(userId);
                entity.setTitle(ach.getTitle() != null ? ach.getTitle().trim() : "");
                entity.setDescription(ach.getDescription());
                entity.setDate(ach.getDate());
                entity.setUrl(ach.getUrl());
                entity.setSortOrder(order++);
                achievementRepository.save(entity);
            }
        }

        // Replace certifications
        certificationRepository.deleteAllByUserId(userId);
        if (input.getCertifications() != null) {
            int order = 0;
            for (var cert : input.getCertifications()) {
                ProfileCertification entity = new ProfileCertification();
                entity.setUserId(userId);
                entity.setName(cert.getName() != null ? cert.getName().trim() : "");
                entity.setIssuer(cert.getIssuer());
                entity.setIssueDate(cert.getIssueDate());
                entity.setUrl(cert.getUrl());
                entity.setSortOrder(order++);
                certificationRepository.save(entity);
            }
        }

        // Replace publications
        publicationRepository.deleteAllByUserId(userId);
        if (input.getPublications() != null) {
            int order = 0;
            for (var pub : input.getPublications()) {
                ProfilePublication entity = new ProfilePublication();
                entity.setUserId(userId);
                entity.setTitle(pub.getTitle() != null ? pub.getTitle().trim() : "");
                entity.setPublisher(pub.getPublisher());
                entity.setPublishDate(pub.getPublishDate());
                entity.setUrl(pub.getUrl());
                entity.setSortOrder(order++);
                publicationRepository.save(entity);
            }
        }

        // Save preferences
        if (input.getPreferences() != null) {
            ProfilePreferences pref = preferencesRepository.findByUserId(userId).orElseGet(() -> {
                ProfilePreferences p = new ProfilePreferences();
                p.setUserId(userId);
                return p;
            });
            var pIn = input.getPreferences();
            pref.setTargetRoles(pIn.getTargetRoles());
            pref.setJobTypes(pIn.getJobTypes());
            pref.setWorkModes(pIn.getWorkModes());
            pref.setPreferredLocations(pIn.getPreferredLocations());
            pref.setOpenToRelocate(pIn.isOpenToRelocate());
            pref.setMinSalaryLakhs(pIn.getMinSalaryLakhs());
            pref.setMinStipendThousands(pIn.getMinStipendThousands());
            pref.setCompanyTypes(pIn.getCompanyTypes());
            preferencesRepository.save(pref);
        }

        // PR-5: Complete enough check
        boolean isComplete = checkCompleteness(profile, input);
        profile.setComplete(isComplete);
        profile.setUpdatedAt(Instant.now());
        profileRepository.save(profile);

        return getProfile(userId).orElseThrow();
    }

    public boolean checkCompleteness(Profile p, ProfileDto dto) {
        // PR-5: basics, at least one of experience/projects/education, >=5 skills, and work preferences
        boolean hasBasics = p.getFullName() != null && !p.getFullName().isBlank();
        boolean hasSection = (dto.getEducation() != null && !dto.getEducation().isEmpty()) ||
                (dto.getExperience() != null && !dto.getExperience().isEmpty()) ||
                (dto.getProjects() != null && !dto.getProjects().isEmpty());
        boolean hasSkills = dto.getSkills() != null && dto.getSkills().size() >= 5;

        boolean hasPreferences = false;
        if (dto.getPreferences() != null) {
            var pref = dto.getPreferences();
            hasPreferences = (pref.getTargetRoles() != null && pref.getTargetRoles().length > 0) ||
                    (pref.getPreferredLocations() != null && pref.getPreferredLocations().length > 0) ||
                    (pref.getJobTypes() != null && pref.getJobTypes().length > 0);
        }

        return hasBasics && hasSection && hasSkills && hasPreferences;
    }

    private BigDecimal computeYoe(List<ProfileDto.ExperienceDto> experiences) {
        if (experiences == null || experiences.isEmpty()) {
            return BigDecimal.ZERO.setScale(1);
        }
        long totalMonths = 0;
        for (var exp : experiences) {
            if ("full-time".equalsIgnoreCase(exp.getJobType()) && exp.getStartDate() != null) {
                LocalDate start = exp.getStartDate();
                LocalDate end = exp.isCurrent() || exp.getEndDate() == null ? LocalDate.now() : exp.getEndDate();
                long months = ChronoUnit.MONTHS.between(start, end);
                if (months > 0) totalMonths += months;
            }
        }
        return BigDecimal.valueOf(totalMonths).divide(BigDecimal.valueOf(12), 1, RoundingMode.HALF_UP);
    }

    private ProfileDto toDto(Profile p) {
        ProfileDto dto = new ProfileDto();
        dto.setUserId(p.getUserId());
        dto.setFullName(p.getFullName());
        dto.setHeadline(p.getHeadline());
        dto.setCurrentCity(p.getCurrentCity());
        dto.setContactEmail(p.getContactEmail());
        dto.setPhone(p.getPhone());
        dto.setGithubUrl(p.getGithubUrl());
        dto.setLinkedinUrl(p.getLinkedinUrl());
        dto.setPortfolioUrl(p.getPortfolioUrl());
        dto.setLeetcodeUrl(p.getLeetcodeUrl());
        dto.setCodeforcesUrl(p.getCodeforcesUrl());
        dto.setOtherUrl(p.getOtherUrl());
        dto.setSummary(p.getSummary());
        dto.setYearsOfExperience(p.getYearsOfExperience());
        dto.setYoeOverride(p.isYoeOverride());
        dto.setNoticePeriodDays(p.getNoticePeriodDays());
        dto.setEarliestJoiningDate(p.getEarliestJoiningDate());
        dto.setGraduationDate(p.getGraduationDate());
        dto.setComplete(p.isComplete());
        return dto;
    }

    private ProfileDto.EducationDto toDto(ProfileEducation e) {
        ProfileDto.EducationDto dto = new ProfileDto.EducationDto();
        dto.setId(e.getId());
        dto.setInstitute(e.getInstitute());
        dto.setDegree(e.getDegree());
        dto.setBranch(e.getBranch());
        dto.setStartDate(e.getStartDate());
        dto.setEndDate(e.getEndDate());
        dto.setCurrent(e.isCurrent());
        dto.setCgpaOrPercent(e.getCgpaOrPercent());
        dto.setCoursework(e.getCoursework());
        dto.setSortOrder(e.getSortOrder());
        return dto;
    }

    private ProfileDto.ExperienceDto toDto(ProfileExperience e) {
        ProfileDto.ExperienceDto dto = new ProfileDto.ExperienceDto();
        dto.setId(e.getId());
        dto.setCompany(e.getCompany());
        dto.setRole(e.getRole());
        dto.setJobType(e.getJobType());
        dto.setStartDate(e.getStartDate());
        dto.setEndDate(e.getEndDate());
        dto.setCurrent(e.isCurrent());
        dto.setLocation(e.getLocation());
        dto.setWorkMode(e.getWorkMode());
        dto.setTechUsed(e.getTechUsed());
        dto.setBulletPoints(e.getBulletPoints());
        dto.setSortOrder(e.getSortOrder());
        return dto;
    }

    private ProfileDto.ProjectDto toDto(ProfileProject p) {
        ProfileDto.ProjectDto dto = new ProfileDto.ProjectDto();
        dto.setId(p.getId());
        dto.setTitle(p.getTitle());
        dto.setOneLiner(p.getOneLiner());
        dto.setTechStack(p.getTechStack());
        dto.setRole(p.getRole());
        dto.setSolo(p.isSolo());
        dto.setDates(p.getDates());
        dto.setLinks(p.getLinks());
        dto.setBulletPoints(p.getBulletPoints());
        dto.setSortOrder(p.getSortOrder());
        return dto;
    }

    private ProfileDto.SkillDto toDto(ProfileSkill s) {
        ProfileDto.SkillDto dto = new ProfileDto.SkillDto();
        dto.setId(s.getId());
        dto.setSkillName(s.getSkillName());
        dto.setCategory(s.getCategory());
        dto.setLevel(s.getLevel());
        dto.setYears(s.getYears());
        return dto;
    }

    private ProfileDto.AchievementDto toDto(ProfileAchievement a) {
        ProfileDto.AchievementDto dto = new ProfileDto.AchievementDto();
        dto.setId(a.getId());
        dto.setTitle(a.getTitle());
        dto.setDescription(a.getDescription());
        dto.setDate(a.getDate());
        dto.setUrl(a.getUrl());
        dto.setSortOrder(a.getSortOrder());
        return dto;
    }

    private ProfileDto.CertificationDto toDto(ProfileCertification c) {
        ProfileDto.CertificationDto dto = new ProfileDto.CertificationDto();
        dto.setId(c.getId());
        dto.setName(c.getName());
        dto.setIssuer(c.getIssuer());
        dto.setIssueDate(c.getIssueDate());
        dto.setUrl(c.getUrl());
        dto.setSortOrder(c.getSortOrder());
        return dto;
    }

    private ProfileDto.PublicationDto toDto(ProfilePublication p) {
        ProfileDto.PublicationDto dto = new ProfileDto.PublicationDto();
        dto.setId(p.getId());
        dto.setTitle(p.getTitle());
        dto.setPublisher(p.getPublisher());
        dto.setPublishDate(p.getPublishDate());
        dto.setUrl(p.getUrl());
        dto.setSortOrder(p.getSortOrder());
        return dto;
    }

    private ProfileDto.PreferencesDto toDto(ProfilePreferences p) {
        ProfileDto.PreferencesDto dto = new ProfileDto.PreferencesDto();
        dto.setTargetRoles(p.getTargetRoles());
        dto.setJobTypes(p.getJobTypes());
        dto.setWorkModes(p.getWorkModes());
        dto.setPreferredLocations(p.getPreferredLocations());
        dto.setOpenToRelocate(p.isOpenToRelocate());
        dto.setMinSalaryLakhs(p.getMinSalaryLakhs());
        dto.setMinStipendThousands(p.getMinStipendThousands());
        dto.setCompanyTypes(p.getCompanyTypes());
        return dto;
    }
}
