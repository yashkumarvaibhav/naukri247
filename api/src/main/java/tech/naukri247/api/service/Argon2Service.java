package tech.naukri247.api.service;

import org.springframework.security.crypto.argon2.Argon2PasswordEncoder;
import org.springframework.stereotype.Service;

import java.util.Set;

@Service
public class Argon2Service {

    // SPEC AU-2: Argon2id (Spring Security Argon2PasswordEncoder, ~19 MiB, t=2, p=1)
    // 16 bytes salt, 32 bytes hash, parallelism 1, 19456 KB memory (~19 MiB), 2 iterations
    private final Argon2PasswordEncoder encoder = new Argon2PasswordEncoder(16, 32, 1, 19456, 2);

    private static final Set<String> COMMON_PASSWORDS = Set.of(
            "password", "password123", "password1234", "1234567890", "12345678901",
            "qwertyuiop", "letmein123", "iloveyou123", "welcome123", "admin12345",
            "monkey1234", "dragon1234", "football12", "baseball12", "superman12",
            "trustno111", "sunshine12", "princess12", "master1234", "secret1234",
            "passw0rd12", "computer12", "charlie123", "shadow1234", "hunter2222",
            "starwars12", "test123456", "naukri2471", "whatever12", "correcthorse"
    );

    public String hash(String rawPassword) {
        return encoder.encode(rawPassword);
    }

    public boolean matches(String rawPassword, String encodedHash) {
        if (encodedHash == null || rawPassword == null) return false;
        return encoder.matches(rawPassword, encodedHash);
    }

    public void validatePassword(String rawPassword) {
        if (rawPassword == null || rawPassword.length() < 10) {
            throw new IllegalArgumentException("Password must be at least 10 characters long.");
        }
        if (COMMON_PASSWORDS.contains(rawPassword.trim().toLowerCase())) {
            throw new IllegalArgumentException("This password is too common. Please choose a more unique password.");
        }
    }
}
