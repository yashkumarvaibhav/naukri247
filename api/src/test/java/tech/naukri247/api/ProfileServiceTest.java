package tech.naukri247.api;

import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.ArgumentCaptor;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;
import tech.naukri247.api.dto.ProfileDto;
import tech.naukri247.api.entity.Profile;
import tech.naukri247.api.repository.*;
import tech.naukri247.api.service.ProfileService;

import java.math.BigDecimal;
import java.time.LocalDate;
import java.util.List;
import java.util.Optional;

import static org.assertj.core.api.Assertions.assertThat;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.eq;
import static org.mockito.Mockito.*;

@ExtendWith(MockitoExtension.class)
class ProfileServiceTest {

    @Mock private ProfileRepository profileRepository;
    @Mock private ProfileEducationRepository educationRepository;
    @Mock private ProfileExperienceRepository experienceRepository;
    @Mock private ProfileProjectRepository projectRepository;
    @Mock private ProfileSkillRepository skillRepository;
    @Mock private ProfileAchievementRepository achievementRepository;
    @Mock private ProfileCertificationRepository certificationRepository;
    @Mock private ProfilePublicationRepository publicationRepository;
    @Mock private ProfilePreferencesRepository preferencesRepository;

    private ProfileService profileService;

    @BeforeEach
    void setUp() {
        profileService = new ProfileService(
                profileRepository,
                educationRepository,
                experienceRepository,
                projectRepository,
                skillRepository,
                achievementRepository,
                certificationRepository,
                publicationRepository,
                preferencesRepository
        );
    }

    @Test
    @DisplayName("PR-2: Years of experience computes from full-time jobs, not internships")
    void testYoeComputation() {
        ProfileDto input = new ProfileDto();
        input.setFullName("Yash Vaibhav");

        // Full-time: 24 months
        var ft = new ProfileDto.ExperienceDto();
        ft.setCompany("Acme Corp");
        ft.setRole("Software Engineer");
        ft.setJobType("full-time");
        ft.setStartDate(LocalDate.of(2022, 1, 1));
        ft.setEndDate(LocalDate.of(2024, 1, 1));

        // Internship: 6 months (should not count towards YOE)
        var intern = new ProfileDto.ExperienceDto();
        intern.setCompany("Startup Ltd");
        intern.setRole("Intern");
        intern.setJobType("internship");
        intern.setStartDate(LocalDate.of(2021, 6, 1));
        intern.setEndDate(LocalDate.of(2021, 12, 1));

        input.setExperience(List.of(ft, intern));

        Profile existing = new Profile();
        existing.setUserId(1L);
        when(profileRepository.findByUserId(1L)).thenReturn(Optional.of(existing));

        profileService.saveProfile(1L, input);

        ArgumentCaptor<Profile> captor = ArgumentCaptor.forClass(Profile.class);
        verify(profileRepository).save(captor.capture());

        Profile saved = captor.getValue();
        // 24 months = 2.0 years
        assertThat(saved.getYearsOfExperience()).isEqualByComparingTo(new BigDecimal("2.0"));
    }

    @Test
    @DisplayName("PR-2: User can override computed YOE")
    void testYoeOverride() {
        ProfileDto input = new ProfileDto();
        input.setFullName("Yash Vaibhav");
        input.setYoeOverride(true);
        input.setYearsOfExperience(new BigDecimal("3.5"));

        var ft = new ProfileDto.ExperienceDto();
        ft.setCompany("Acme");
        ft.setRole("Engineer");
        ft.setJobType("full-time");
        ft.setStartDate(LocalDate.of(2023, 1, 1));
        ft.setEndDate(LocalDate.of(2024, 1, 1));
        input.setExperience(List.of(ft));

        Profile existing = new Profile();
        existing.setUserId(1L);
        when(profileRepository.findByUserId(1L)).thenReturn(Optional.of(existing));

        profileService.saveProfile(1L, input);

        ArgumentCaptor<Profile> captor = ArgumentCaptor.forClass(Profile.class);
        verify(profileRepository).save(captor.capture());

        Profile saved = captor.getValue();
        assertThat(saved.isYoeOverride()).isTrue();
        assertThat(saved.getYearsOfExperience()).isEqualByComparingTo(new BigDecimal("3.5"));
    }

    @Test
    @DisplayName("PR-5: Profile completion logic checks basics, section, skills, preferences")
    void testProfileCompletion() {
        Profile p = new Profile();
        p.setFullName("Yash Vaibhav");

        ProfileDto dto = new ProfileDto();
        dto.setFullName("Yash Vaibhav");

        // Empty profile is incomplete
        assertThat(profileService.checkCompleteness(p, dto)).isFalse();

        // Add 1 project
        var proj = new ProfileDto.ProjectDto();
        proj.setTitle("Ledger Lens");
        dto.setProjects(List.of(proj));
        assertThat(profileService.checkCompleteness(p, dto)).isFalse();

        // Add 4 skills (needs >= 5)
        for (int i = 1; i <= 4; i++) {
            var s = new ProfileDto.SkillDto();
            s.setSkillName("Skill " + i);
            dto.getSkills().add(s);
        }
        assertThat(profileService.checkCompleteness(p, dto)).isFalse();

        // Add 5th skill
        var s5 = new ProfileDto.SkillDto();
        s5.setSkillName("Skill 5");
        dto.getSkills().add(s5);
        assertThat(profileService.checkCompleteness(p, dto)).isFalse(); // Still missing preferences

        // Add preferences
        var pref = new ProfileDto.PreferencesDto();
        pref.setTargetRoles(new String[]{"backend"});
        dto.setPreferences(pref);

        // Now complete!
        assertThat(profileService.checkCompleteness(p, dto)).isTrue();
    }
}
