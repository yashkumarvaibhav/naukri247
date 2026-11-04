package tech.naukri247.api.repository;

import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;
import tech.naukri247.api.entity.ResumeUpload;

import java.util.List;

@Repository
public interface ResumeUploadRepository extends JpaRepository<ResumeUpload, Long> {
    List<ResumeUpload> findAllByUserIdOrderByCreatedAtDesc(Long userId);
    void deleteAllByUserId(Long userId);
}
