package tech.naukri247.accounts;

import java.nio.ByteBuffer;
import java.nio.charset.StandardCharsets;
import java.security.GeneralSecurityException;
import java.security.SecureRandom;
import java.time.Clock;
import java.time.Duration;
import java.time.Instant;
import java.util.Base64;
import javax.crypto.Cipher;
import javax.crypto.spec.GCMParameterSpec;
import javax.crypto.spec.SecretKeySpec;

/**
 * The key in a job alert's "Turn off job alerts" link (AL-5). It holds the account number and an
 * expiry time, encrypted and authenticated, so nobody else can read, change or make one. It opens
 * nothing but the job alert switch.
 */
final class AlertLinks {
  static final Duration LIFETIME = Duration.ofDays(60);
  private static final byte VERSION = 1;
  private static final byte[] PURPOSE = "naukri247:job-alert-link:1".getBytes(StandardCharsets.UTF_8);
  private static final int NONCE = 12;
  private static final int BYTES = 1 + NONCE + 2 * Long.BYTES + 16;
  private final SecretKeySpec key;
  private final Clock clock;
  private final SecureRandom random = new SecureRandom();

  AlertLinks(Crypto crypto, Clock clock) {
    // A key of its own, derived from the pepper. It never signs or encrypts anything else.
    key = new SecretKeySpec(Base64.getUrlDecoder().decode(crypto.mac("job-alert-link-key")), "AES");
    this.clock = clock;
  }

  String create(long account) {
    byte[] nonce = new byte[NONCE];
    random.nextBytes(nonce);
    long expires = clock.instant().plus(LIFETIME).getEpochSecond();
    byte[] body = ByteBuffer.allocate(2 * Long.BYTES).putLong(account).putLong(expires).array();
    try {
      byte[] sealed = cipher(Cipher.ENCRYPT_MODE, nonce).doFinal(body);
      return Base64.getUrlEncoder()
          .withoutPadding()
          .encodeToString(
              ByteBuffer.allocate(BYTES).put(VERSION).put(nonce).put(sealed).array());
    } catch (GeneralSecurityException e) {
      throw new IllegalStateException("Alert link unavailable");
    }
  }

  /** The account, or null if the key is old, changed or not from here. */
  Long read(String link) {
    // 45 bytes are exactly 60 characters, so every character counts.
    if (link == null || !link.matches("[A-Za-z0-9_-]{60}")) return null;
    var bytes = ByteBuffer.wrap(Base64.getUrlDecoder().decode(link));
    if (bytes.get() != VERSION) return null;
    byte[] nonce = new byte[NONCE], sealed = new byte[BYTES - 1 - NONCE];
    bytes.get(nonce).get(sealed);
    try {
      var body = ByteBuffer.wrap(cipher(Cipher.DECRYPT_MODE, nonce).doFinal(sealed));
      long account = body.getLong();
      return Instant.ofEpochSecond(body.getLong()).isAfter(clock.instant()) ? account : null;
    } catch (GeneralSecurityException e) {
      return null;
    }
  }

  private Cipher cipher(int mode, byte[] nonce) throws GeneralSecurityException {
    var cipher = Cipher.getInstance("AES/GCM/NoPadding");
    cipher.init(mode, key, new GCMParameterSpec(128, nonce));
    cipher.updateAAD(PURPOSE);
    return cipher;
  }
}
