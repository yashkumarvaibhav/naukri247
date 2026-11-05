package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;
import static org.mockito.ArgumentMatchers.*;
import static org.mockito.Mockito.*;

import com.google.zxing.common.BitMatrix;
import com.google.zxing.qrcode.decoder.Decoder;
import com.nimbusds.jose.util.JSONObjectUtils;
import java.net.URI;
import java.net.URLDecoder;
import java.net.http.*;
import java.nio.ByteBuffer;
import java.nio.charset.StandardCharsets;
import java.util.List;
import java.util.concurrent.Flow;
import org.junit.jupiter.api.Test;
import org.mockito.ArgumentCaptor;
import org.springframework.mock.env.MockEnvironment;
import org.springframework.test.util.ReflectionTestUtils;

class DisplayNameTest {
  private Settings settings() {
    return new Settings(
        new MockEnvironment()
            .withProperty("NAUKRI247_AUTH_PEPPER", "synthetic-test-pepper-0000000000000000")
            .withProperty("NAUKRI247_TOTP_KEY", "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=")
            .withProperty("NAUKRI247_RESEND_KEY", "synthetic-test-key"));
  }

  @Test
  void deliveredEmailUsesDisplayNameAndKeepsSenderAddress() throws Exception {
    var sender = new ResendEmailSender(settings());
    var client = mock(HttpClient.class);
    HttpResponse<Void> response = mock(HttpResponse.class);
    when(response.statusCode()).thenReturn(200);
    when(client.send(any(HttpRequest.class), any(HttpResponse.BodyHandler.class)))
        .thenReturn(response);
    ReflectionTestUtils.setField(sender, "client", client);
    sender.send("member@example.test", "123456");
    var request = ArgumentCaptor.forClass(HttpRequest.class);
    verify(client).send(request.capture(), any(HttpResponse.BodyHandler.class));
    assertEquals(URI.create("https://api.resend.com/emails"), request.getValue().uri());
    var subscriber = HttpResponse.BodySubscribers.ofString(StandardCharsets.UTF_8);
    request
        .getValue()
        .bodyPublisher()
        .orElseThrow()
        .subscribe(
            new Flow.Subscriber<ByteBuffer>() {
              public void onSubscribe(Flow.Subscription subscription) {
                subscriber.onSubscribe(subscription);
              }

              public void onNext(ByteBuffer bytes) {
                subscriber.onNext(List.of(bytes));
              }

              public void onError(Throwable error) {
                subscriber.onError(error);
              }

              public void onComplete() {
                subscriber.onComplete();
              }
            });
    var body = JSONObjectUtils.parse(subscriber.getBody().toCompletableFuture().get());
    assertEquals("no-reply@naukri247.tech", body.get("from"));
    assertEquals("Your naukri24x7 sign-in code", body.get("subject"));
    assertEquals(
        "Your naukri24x7 code is 123456. It works for 10 minutes. If you did not ask for this,"
            + " ignore this email.",
        body.get("text"));
  }

  @Test
  void realQrCarriesNewIssuerAndEncodedLabel() throws Exception {
    var rows = new Totp(settings()).qr("member+tag@example.test", "JBSWY3DPEHPK3PXP");
    // qr() includes a four-module quiet zone on each side.
    int size = rows.size() - 8;
    var matrix = new BitMatrix(size);
    for (int y = 0; y < size; y++)
      for (int x = 0; x < size; x++) if (rows.get(y + 4).charAt(x + 4) == '1') matrix.set(x, y);
    var uri = URI.create(new Decoder().decode(matrix).getText());
    assertEquals("otpauth", uri.getScheme());
    assertEquals("totp", uri.getHost());
    assertEquals(
        "/naukri24x7:member+tag@example.test",
        URLDecoder.decode(uri.getRawPath(), StandardCharsets.UTF_8));
    assertEquals(
        "secret=JBSWY3DPEHPK3PXP&issuer=naukri24x7&algorithm=SHA1&digits=6&period=30",
        uri.getRawQuery());
    assertFalse(uri.toString().contains("naukri247"));
  }
}
