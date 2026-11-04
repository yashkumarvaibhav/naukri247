package tech.naukri247.api.repository;

import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;
import tech.naukri247.api.entity.ProfilePublication;

import java.util.List;

@Repository
public interface ProfilePublicationRepository extends JpaRepository<ProfilePublication, Long> {
    List<ProfilePublication> findAllByUserIdOrderBySortOrderAscPublishDateDesc(Long userId);
    void deleteAllByUserId(Long userId);
}
