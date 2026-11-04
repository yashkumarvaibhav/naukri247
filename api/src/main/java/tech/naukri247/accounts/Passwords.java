package tech.naukri247.accounts;

import java.io.*;
import java.nio.charset.StandardCharsets;
import java.util.*;
import java.util.concurrent.Semaphore;
import org.springframework.security.crypto.argon2.Argon2PasswordEncoder;
import org.springframework.stereotype.Component;

@Component
public class Passwords {
  private final Argon2PasswordEncoder encoder = new Argon2PasswordEncoder(16, 32, 1, 19456, 2);
  private final Set<String> common;
  private final Semaphore slots = new Semaphore(2, true);
  private final String dummy;

  Passwords(Crypto crypto) {
    try (var stream = getClass().getResourceAsStream("/security/common-password-sha256.txt")) {
      if (stream == null) throw new IOException();
      common =
          new HashSet<>(
              new BufferedReader(new InputStreamReader(stream, StandardCharsets.UTF_8))
                  .lines()
                  .toList());
      if (common.size() < 9000) throw new IOException();
    } catch (IOException e) {
      throw new IllegalStateException("Common-password dictionary unavailable");
    }
    dummy = encoder.encode(crypto.token());
  }

  void validate(String password, String confirmation) {
    if (password == null || !password.equals(confirmation))
      throw new ApiError(400, "password_mismatch");
    String normalized = password.strip().toLowerCase(Locale.ROOT);
    String base = normalized.replaceFirst("[0-9\\p{Punct}\\s]+$", "");
    boolean commonVariant =
        normalized.isEmpty()
            || common.contains(Crypto.hash(normalized))
            || (base.length() >= 4 && common.contains(Crypto.hash(base)));
    if (password.codePointCount(0, password.length()) < 10
        || password.length() > 256
        || commonVariant) throw new ApiError(400, "weak_password");
  }

  String hash(String password) {
    if (!slots.tryAcquire()) throw new ApiError(503, "busy");
    try {
      return encoder.encode(password);
    } finally {
      slots.release();
    }
  }

  boolean matches(String input, String hash) {
    if (!slots.tryAcquire()) throw new ApiError(503, "busy");
    try {
      boolean length = input != null && input.length() <= 256;
      return encoder.matches(length ? input : "invalid", hash == null ? dummy : hash)
          && length
          && hash != null;
    } catch (IllegalArgumentException e) {
      return false;
    } finally {
      slots.release();
    }
  }
}
