package tech.naukri247.api.repository;

import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;
import tech.naukri247.api.entity.ProfileCertification;

import java.util.List;

@Repository
public interface ProfileCertificationRepository extends JpaRepository<ProfileCertification, Long> {
    List<ProfileCertification> findAllByUserIdOrderBySortOrderAscIssueDateDesc(Long userId);
    void deleteAllByUserId(Long userId);
}
