package tech.naukri247.accounts;

import com.google.zxing.*;
import com.google.zxing.qrcode.QRCodeWriter;
import java.nio.*;
import java.nio.charset.StandardCharsets;
import java.security.SecureRandom;
import java.time.Instant;
import java.util.*;
import java.util.function.Consumer;
import javax.crypto.*;
import javax.crypto.spec.*;
import org.springframework.stereotype.Component;

@Component
public class Totp {
  private static final String ALPHABET = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567";
  private final byte[] key;
  private final SecureRandom random = new SecureRandom();

  Totp(Settings settings) {
    key = Base64.getDecoder().decode(settings.totpKey);
  }

  String secret() {
    byte[] bytes = new byte[20];
    random.nextBytes(bytes);
    StringBuilder text = new StringBuilder();
    int buffer = 0, bits = 0;
    for (byte b : bytes) {
      buffer = (buffer << 8) | (b & 255);
      bits += 8;
      while (bits >= 5) {
        bits -= 5;
        text.append(ALPHABET.charAt((buffer >> bits) & 31));
      }
    }
    return text.toString();
  }

  static byte[] decode(String secret) {
    byte[] output = new byte[secret.length() * 5 / 8];
    int buffer = 0, bits = 0, index = 0;
    for (char c : secret.toCharArray()) {
      int value = ALPHABET.indexOf(c);
      if (value < 0) throw new IllegalArgumentException();
      buffer = (buffer << 5) | value;
      bits += 5;
      if (bits >= 8) {
        bits -= 8;
        output[index++] = (byte) (buffer >> bits);
      }
    }
    return output;
  }

  static String code(String secret, long step) {
    try {
      Mac mac = Mac.getInstance("HmacSHA1");
      mac.init(new SecretKeySpec(decode(secret), "HmacSHA1"));
      byte[] result = mac.doFinal(ByteBuffer.allocate(8).putLong(step).array());
      int offset = result[result.length - 1] & 15;
      int value = ByteBuffer.wrap(result, offset, 4).getInt() & 0x7fffffff;
      return String.format(Locale.ROOT, "%06d", value % 1_000_000);
    } catch (Exception e) {
      throw new IllegalStateException("TOTP unavailable");
    }
  }

  long verify(String secret, String input, Instant now, long last) {
    if (input == null || !input.matches("[0-9]{6}")) return -1;
    long current = now.getEpochSecond() / 30;
    for (long step = current - 1; step <= current + 1; step++)
      if (step > last && Crypto.equal(code(secret, step), input)) return step;
    return -1;
  }

  String encrypt(String secret, String context) {
    try {
      byte[] nonce = new byte[12];
      random.nextBytes(nonce);
      Cipher cipher = Cipher.getInstance("AES/GCM/NoPadding");
      cipher.init(
          Cipher.ENCRYPT_MODE, new SecretKeySpec(key, "AES"), new GCMParameterSpec(128, nonce));
      cipher.updateAAD(context.getBytes(StandardCharsets.UTF_8));
      byte[] body = cipher.doFinal(secret.getBytes(StandardCharsets.US_ASCII));
      return Base64.getEncoder()
          .encodeToString(ByteBuffer.allocate(12 + body.length).put(nonce).put(body).array());
    } catch (Exception e) {
      throw new IllegalStateException("TOTP unavailable");
    }
  }

  String decrypt(String encoded, String context) {
    try {
      byte[] body = Base64.getDecoder().decode(encoded);
      Cipher cipher = Cipher.getInstance("AES/GCM/NoPadding");
      cipher.init(
          Cipher.DECRYPT_MODE,
          new SecretKeySpec(key, "AES"),
          new GCMParameterSpec(128, Arrays.copyOfRange(body, 0, 12)));
      cipher.updateAAD(context.getBytes(StandardCharsets.UTF_8));
      return new String(
          cipher.doFinal(Arrays.copyOfRange(body, 12, body.length)), StandardCharsets.US_ASCII);
    } catch (Exception e) {
      throw new IllegalStateException("TOTP unavailable");
    }
  }

  List<String> recoveryCodes(Crypto crypto, Consumer<String> saveHash) {
    var codes = new ArrayList<String>();
    for (int i = 0; i < 10; i++) {
      String code = crypto.token().substring(0, 20);
      saveHash.accept(crypto.mac("recovery:" + code));
      codes.add(code);
    }
    return codes;
  }

  /** Authenticator only. Account recovery codes stay on the account step-up path. */
  boolean consumeAuthenticator(Accounts a, Map<String, Object> user, String input) {
    long id = ((Number) user.get("id")).longValue();
    String encrypted = (String) user.get("totp_secret_enc");
    if (encrypted == null) return false;
    long step =
        verify(
            decrypt(encrypted, "user:" + id),
            input,
            a.clock.instant(),
            ((Number) user.get("last_totp_step")).longValue());
    if (step < 0) return false;
    a.db.update("UPDATE app.users SET last_totp_step=? WHERE id=?", step, id);
    return true;
  }

  boolean consumeFactor(Accounts a, Map<String, Object> user, String input) {
    long id = ((Number) user.get("id")).longValue();
    String encrypted = (String) user.get("totp_secret_enc");
    if (encrypted == null) return false;
    long step =
        verify(
            decrypt(encrypted, "user:" + id),
            input,
            a.clock.instant(),
            ((Number) user.get("last_totp_step")).longValue());
    if (step >= 0) {
      a.db.update("UPDATE app.users SET last_totp_step=? WHERE id=?", step, id);
      return true;
    }
    return input != null
        && input.length() <= 100
        && a.db.update(
                "DELETE FROM app.recovery_codes WHERE user_id=? AND code_hash=?",
                id,
                a.crypto.mac("recovery:" + input.strip()))
            == 1;
  }

  Map<String, Object> setupView(String email, String secret) {
    return Map.of("secret", secret, "qr", qr(email, secret));
  }

  List<String> qr(String email, String secret) {
    try {
      String uri =
          "otpauth://totp/"
              + GoogleLogin.encode("naukri24x7:" + email)
              + "?secret="
              + secret
              + "&issuer=naukri24x7&algorithm=SHA1&digits=6&period=30";
      var matrix =
          new QRCodeWriter()
              .encode(uri, BarcodeFormat.QR_CODE, 0, 0, Map.of(EncodeHintType.MARGIN, 4));
      var rows = new ArrayList<String>();
      for (int y = 0; y < matrix.getHeight(); y++) {
        StringBuilder row = new StringBuilder();
        for (int x = 0; x < matrix.getWidth(); x++) row.append(matrix.get(x, y) ? '1' : '0');
        rows.add(row.toString());
      }
      return rows;
    } catch (Exception e) {
      throw new IllegalStateException("QR unavailable");
    }
  }
}
