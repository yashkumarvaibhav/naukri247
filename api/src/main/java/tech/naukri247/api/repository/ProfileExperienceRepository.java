package tech.naukri247.api.repository;

import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;
import tech.naukri247.api.entity.ProfileExperience;

import java.util.List;

@Repository
public interface ProfileExperienceRepository extends JpaRepository<ProfileExperience, Long> {
    List<ProfileExperience> findAllByUserIdOrderBySortOrderAscStartDateDesc(Long userId);
    void deleteAllByUserId(Long userId);
}
