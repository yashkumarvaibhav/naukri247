package tech.naukri247.api.repository;

import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;
import tech.naukri247.api.entity.ProfileSkill;

import java.util.List;

@Repository
public interface ProfileSkillRepository extends JpaRepository<ProfileSkill, Long> {
    List<ProfileSkill> findAllByUserIdOrderByIdAsc(Long userId);
    void deleteAllByUserId(Long userId);
    long countByUserId(Long userId);
}
