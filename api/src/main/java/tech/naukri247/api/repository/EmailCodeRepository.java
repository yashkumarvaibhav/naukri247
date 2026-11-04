package tech.naukri247.api.repository;

import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Modifying;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;
import org.springframework.stereotype.Repository;
import tech.naukri247.api.entity.EmailCode;

import java.time.Instant;
import java.util.Optional;

@Repository
public interface EmailCodeRepository extends JpaRepository<EmailCode, Long> {

    /**
     * Find the most recent active (unused, not expired) code for an email and purpose.
     */
    @Query("""
            SELECT c FROM EmailCode c
            WHERE c.email = :email
              AND c.purpose = :purpose
              AND c.usedAt IS NULL
              AND c.expiresAt > :now
            ORDER BY c.createdAt DESC
            LIMIT 1
            """)
    Optional<EmailCode> findActiveByEmailAndPurpose(
            @Param("email") String email,
            @Param("purpose") String purpose,
            @Param("now") Instant now);

    /**
     * Count codes sent to an email in the last hour (for rate limiting).
     */
    @Query("SELECT COUNT(c) FROM EmailCode c WHERE c.email = :email AND c.createdAt > :since")
    long countRecentByEmail(@Param("email") String email, @Param("since") Instant since);

    /**
     * Count codes sent from an IP in the last hour (for rate limiting).
     */
    @Query("SELECT COUNT(c) FROM EmailCode c WHERE c.ipAddress = :ip AND c.createdAt > :since")
    long countRecentByIp(@Param("ip") String ip, @Param("since") Instant since);

    /**
     * Mark all unused codes for a given email and purpose as used.
     */
    @Modifying
    @Query("""
            UPDATE EmailCode c SET c.usedAt = :now
            WHERE c.email = :email
              AND c.purpose = :purpose
              AND c.usedAt IS NULL
            """)
    int markAllUsedByEmailAndPurpose(
            @Param("email") String email,
            @Param("purpose") String purpose,
            @Param("now") Instant now);
}
