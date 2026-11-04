package tech.naukri247.api.repository;

import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Modifying;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;
import org.springframework.stereotype.Repository;
import tech.naukri247.api.entity.RecoveryCode;

import java.util.List;

@Repository
public interface RecoveryCodeRepository extends JpaRepository<RecoveryCode, Long> {

    /**
     * Find all unused recovery codes for a user.
     */
    @Query("SELECT r FROM RecoveryCode r WHERE r.userId = :userId AND r.usedAt IS NULL")
    List<RecoveryCode> findUnusedByUserId(@Param("userId") Long userId);

    /**
     * Delete all recovery codes for a user.
     */
    @Modifying
    @Query("DELETE FROM RecoveryCode r WHERE r.userId = :userId")
    int deleteAllByUserId(@Param("userId") Long userId);
}
