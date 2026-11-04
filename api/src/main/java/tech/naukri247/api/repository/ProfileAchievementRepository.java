package tech.naukri247.api.repository;

import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;
import tech.naukri247.api.entity.ProfileAchievement;

import java.util.List;

@Repository
public interface ProfileAchievementRepository extends JpaRepository<ProfileAchievement, Long> {
    List<ProfileAchievement> findAllByUserIdOrderBySortOrderAscDateDesc(Long userId);
    void deleteAllByUserId(Long userId);
}
