package tech.naukri247.api.service;

import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;
import tech.naukri247.api.entity.User;
import tech.naukri247.api.repository.UserRepository;

import java.util.Locale;
import java.util.Set;
import java.util.regex.Pattern;

@Service
public class UsernameService {

    private final UserRepository userRepository;

    private static final Pattern USERNAME_PATTERN = Pattern.compile("^[a-z0-9._-]{3,30}$");

    private static final Set<String> RESERVED_USERNAMES = Set.of(
            "admin", "administrator", "api", "auth", "login", "signin", "signup",
            "logout", "jobs", "job", "terms", "privacy", "root", "naukri247",
            "support", "help", "bot", "crawler", "u", "user", "profile", "settings",
            "null", "undefined", "true", "false", "about", "contact", "system"
    );

    public UsernameService(UserRepository userRepository) {
        this.userRepository = userRepository;
    }

    public record UsernameCheckResult(boolean available, String reason, String suggestion) {}

    public UsernameCheckResult checkAvailability(String username) {
        if (username == null || username.isBlank()) {
            return new UsernameCheckResult(false, "Username cannot be empty.", null);
        }
        String normalized = username.trim().toLowerCase(Locale.ROOT);
        if (normalized.length() < 3 || normalized.length() > 30) {
            return new UsernameCheckResult(false, "Username must be between 3 and 30 characters.", null);
        }
        if (!USERNAME_PATTERN.matcher(normalized).matches()) {
            return new UsernameCheckResult(false, "Username can only contain lowercase letters, numbers, '.', '_', and '-'.", null);
        }
        if (RESERVED_USERNAMES.contains(normalized)) {
            String suggestion = generateFreeSuggestion(normalized);
            return new UsernameCheckResult(false, "That username is reserved. Try `" + suggestion + "` or another one.", suggestion);
        }
        if (userRepository.existsByUsername(normalized)) {
            String suggestion = generateFreeSuggestion(normalized);
            return new UsernameCheckResult(false, "That username is taken. Try `" + suggestion + "` or another one.", suggestion);
        }
        return new UsernameCheckResult(true, "Username is available.", normalized);
    }

    @Transactional
    public User setUsername(Long userId, String requestedUsername) {
        User user = userRepository.findById(userId)
                .orElseThrow(() -> new IllegalArgumentException("User not found"));

        if (user.getUsername() != null && !user.getUsername().isBlank()) {
            throw new IllegalStateException("Username has already been chosen and cannot be changed.");
        }

        UsernameCheckResult check = checkAvailability(requestedUsername);
        if (!check.available()) {
            throw new IllegalArgumentException(check.reason());
        }

        user.setUsername(requestedUsername.trim().toLowerCase(Locale.ROOT));
        return userRepository.save(user);
    }

    public String generateSuggestionFor(String emailOrName) {
        if (emailOrName == null || emailOrName.isBlank()) {
            return generateFreeSuggestion("user");
        }
        String base = emailOrName.trim().toLowerCase(Locale.ROOT);
        if (base.contains("@")) {
            base = base.substring(0, base.indexOf('@'));
        }
        // Replace non-allowed chars with dot
        base = base.replaceAll("[^a-z0-9._-]", ".");
        base = base.replaceAll("\\.+", ".").replaceAll("^\\.+|\\.+$", "");
        if (base.length() < 3) base = base + "user";
        if (base.length() > 25) base = base.substring(0, 25);

        return generateFreeSuggestion(base);
    }

    private String generateFreeSuggestion(String base) {
        String candidate = base;
        int counter = 2;
        while (RESERVED_USERNAMES.contains(candidate) || userRepository.existsByUsername(candidate)) {
            candidate = base + counter;
            if (candidate.length() > 30) {
                candidate = base.substring(0, 25) + counter;
            }
            counter++;
        }
        return candidate;
    }
}
