package tech.naukri247.api.repository;

import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;
import tech.naukri247.api.entity.ProfilePreferences;

import java.util.Optional;

@Repository
public interface ProfilePreferencesRepository extends JpaRepository<ProfilePreferences, Long> {
    Optional<ProfilePreferences> findByUserId(Long userId);
    void deleteByUserId(Long userId);
}
