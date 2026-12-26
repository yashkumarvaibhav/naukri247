package tech.naukri247.accounts;

import java.net.URI;
import java.time.Duration;
import org.springframework.context.annotation.*;
import org.springframework.core.env.Environment;
import software.amazon.awssdk.auth.credentials.*;
import software.amazon.awssdk.core.client.config.*;
import software.amazon.awssdk.core.sync.RequestBody;
import software.amazon.awssdk.http.urlconnection.UrlConnectionHttpClient;
import software.amazon.awssdk.regions.Region;
import software.amazon.awssdk.services.s3.S3Client;

@Configuration
class ResumeStorageConfig {
  @Bean
  ResumeStorage resumeStorage(Environment env) {
    String mode = env.getProperty("NAUKRI247_RESUME_STORAGE", "none");
    if (mode.equals("none")) return new ResumeStorage.None();
    if (!mode.equals("s3")) throw new IllegalStateException("Unknown resume storage mode");
    String endpoint = env.getRequiredProperty("NAUKRI247_RESUME_S3_ENDPOINT");
    URI uri = URI.create(endpoint);
    if (uri.getUserInfo() != null
        || uri.getHost() == null
        || uri.getQuery() != null
        || uri.getFragment() != null
        || !(uri.getScheme().equals("https")
            || (!env.matchesProfiles("production")
                && uri.getScheme().equals("http")
                && uri.getHost().equals("127.0.0.1"))))
      throw new IllegalStateException("Invalid private storage endpoint");
    var client =
        S3Client.builder()
            .endpointOverride(uri)
            .region(Region.of(env.getProperty("NAUKRI247_RESUME_S3_REGION", "auto")))
            .forcePathStyle(true)
            .serviceConfiguration(
                software.amazon.awssdk.services.s3.S3Configuration.builder()
                    .chunkedEncodingEnabled(false)
                    .build())
            .requestChecksumCalculation(
                software.amazon.awssdk.core.checksums.RequestChecksumCalculation.WHEN_REQUIRED)
            .responseChecksumValidation(
                software.amazon.awssdk.core.checksums.ResponseChecksumValidation.WHEN_REQUIRED)
            .credentialsProvider(
                StaticCredentialsProvider.create(
                    AwsBasicCredentials.create(
                        env.getRequiredProperty("NAUKRI247_RESUME_S3_ACCESS_KEY"),
                        env.getRequiredProperty("NAUKRI247_RESUME_S3_SECRET_KEY"))))
            .httpClientBuilder(
                UrlConnectionHttpClient.builder()
                    .connectionTimeout(Duration.ofSeconds(2))
                    .socketTimeout(Duration.ofSeconds(3)))
            .overrideConfiguration(
                ClientOverrideConfiguration.builder()
                    .apiCallTimeout(Duration.ofSeconds(5))
                    .apiCallAttemptTimeout(Duration.ofSeconds(4))
                    .build())
            .build();
    return new S3(client, env.getRequiredProperty("NAUKRI247_RESUME_S3_BUCKET"));
  }

  static final class S3 implements ResumeStorage, AutoCloseable {
    final S3Client client;
    final String bucket;

    S3(S3Client client, String bucket) {
      this.client = client;
      this.bucket = bucket;
    }

    public boolean enabled() {
      return true;
    }

    public void put(String key, byte[] bytes, String type) {
      try {
        client.putObject(
            b -> b.bucket(bucket).key(key).contentType(type), RequestBody.fromBytes(bytes));
      } catch (Exception e) {
        throw new ApiError(503, "resume_storage_unavailable");
      }
    }

    public byte[] get(String key) {
      try (var in = client.getObject(b -> b.bucket(bucket).key(key))) {
        byte[] bytes = in.readNBytes(Resumes.LIMIT + 1);
        if (bytes.length > Resumes.LIMIT) throw new ApiError(503, "resume_storage_unavailable");
        return bytes;
      } catch (software.amazon.awssdk.services.s3.model.NoSuchKeyException e) {
        return null;
      } catch (software.amazon.awssdk.services.s3.model.S3Exception e) {
        if (e.statusCode() == 404) return null;
        throw new ApiError(503, "resume_storage_unavailable");
      } catch (ApiError e) {
        throw e;
      } catch (Exception e) {
        throw new ApiError(503, "resume_storage_unavailable");
      }
    }

    public void delete(String key) {
      try {
        client.deleteObject(b -> b.bucket(bucket).key(key));
      } catch (Exception e) {
        throw new ApiError(503, "resume_storage_unavailable");
      }
    }

    public void close() {
      client.close();
    }
  }
}
