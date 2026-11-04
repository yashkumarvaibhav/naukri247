package tech.naukri247.api.repository;

import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;
import tech.naukri247.api.entity.ProfileEducation;

import java.util.List;

@Repository
public interface ProfileEducationRepository extends JpaRepository<ProfileEducation, Long> {
    List<ProfileEducation> findAllByUserIdOrderBySortOrderAscStartDateDesc(Long userId);
    void deleteAllByUserId(Long userId);
}
