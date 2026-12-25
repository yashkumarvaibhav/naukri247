package tech.naukri247.accounts;

import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.when;

import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.nio.ByteBuffer;
import java.nio.charset.StandardCharsets;
import java.util.List;
import java.util.concurrent.CopyOnWriteArrayList;
import java.util.concurrent.Flow;
import org.springframework.mock.env.MockEnvironment;
import org.springframework.test.util.ReflectionTestUtils;
import tools.jackson.databind.JsonNode;

/** The real mail sender with an HTTP client that keeps each request and opens no connection. */
final class RecordedProvider {
  static final String ORIGIN = "https://naukri247.test";
  final List<HttpRequest> requests = new CopyOnWriteArrayList<>();
  volatile int status = 200;

  @SuppressWarnings({"unchecked", "rawtypes"})
  ResendEmailSender sender(Settings settings) throws Exception {
    HttpResponse response = mock(HttpResponse.class);
    when(response.statusCode()).thenAnswer(ignored -> status);
    var client = mock(HttpClient.class);
    when(client.send(any(HttpRequest.class), any(HttpResponse.BodyHandler.class)))
        .thenAnswer(
            call -> {
              requests.add(call.getArgument(0));
              return response;
            });
    var sender = new ResendEmailSender(settings);
    ReflectionTestUtils.setField(sender, "client", client);
    return sender;
  }

  static Settings settings(String... more) {
    var env =
        new MockEnvironment()
            .withProperty("NAUKRI247_AUTH_PEPPER", "synthetic-test-pepper-0000000000000000")
            .withProperty("NAUKRI247_TOTP_KEY", "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=")
            .withProperty("NAUKRI247_PUBLIC_ORIGIN", ORIGIN)
            .withProperty("NAUKRI247_RESEND_KEY", "synthetic-test-key");
    for (int i = 0; i < more.length; i += 2) env.setProperty(more[i], more[i + 1]);
    return new Settings(env);
  }

  JsonNode body(int index) {
    return Profiles.JSON.readTree(body(requests.get(index)));
  }

  static String body(HttpRequest request) {
    var text = HttpResponse.BodySubscribers.ofString(StandardCharsets.UTF_8);
    request
        .bodyPublisher()
        .orElseThrow()
        .subscribe(
            new Flow.Subscriber<ByteBuffer>() {
              public void onSubscribe(Flow.Subscription subscription) {
                text.onSubscribe(subscription);
              }

              public void onNext(ByteBuffer bytes) {
                text.onNext(List.of(bytes));
              }

              public void onError(Throwable error) {
                text.onError(error);
              }

              public void onComplete() {
                text.onComplete();
              }
            });
    return text.getBody().toCompletableFuture().join();
  }
}
