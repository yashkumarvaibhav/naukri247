package tech.naukri247.api.repository;

import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Modifying;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;
import org.springframework.stereotype.Repository;
import tech.naukri247.api.entity.Session;

import java.time.Instant;
import java.util.List;
import java.util.Optional;

@Repository
public interface SessionRepository extends JpaRepository<Session, String> {

    /**
     * Find a session by ID only if it has not expired.
     */
    Optional<Session> findByIdAndExpiresAtAfter(String id, Instant now);

    /**
     * Find all sessions for a user.
     */
    List<Session> findAllByUserId(Long userId);

    /**
     * Delete all sessions for a user except the current one.
     */
    @Modifying
    @Query("DELETE FROM Session s WHERE s.userId = :userId AND s.id <> :currentId")
    int deleteAllByUserIdAndIdNot(@Param("userId") Long userId, @Param("currentId") String currentId);

    /**
     * Delete all expired sessions.
     */
    @Modifying
    @Query("DELETE FROM Session s WHERE s.expiresAt < :now")
    int deleteExpired(@Param("now") Instant now);

    /**
     * Delete all sessions for a user.
     */
    @Modifying
    @Query("DELETE FROM Session s WHERE s.userId = :userId")
    int deleteAllByUserId(@Param("userId") Long userId);
}
