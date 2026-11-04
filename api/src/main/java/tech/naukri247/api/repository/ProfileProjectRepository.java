package tech.naukri247.api.repository;

import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;
import tech.naukri247.api.entity.ProfileProject;

import java.util.List;

@Repository
public interface ProfileProjectRepository extends JpaRepository<ProfileProject, Long> {
    List<ProfileProject> findAllByUserIdOrderBySortOrderAsc(Long userId);
    void deleteAllByUserId(Long userId);
}
