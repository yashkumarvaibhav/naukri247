package tech.naukri247.accounts;

import java.time.Clock;
import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import org.springframework.context.annotation.Bean;

@org.springframework.scheduling.annotation.EnableScheduling
@SpringBootApplication
public class Application {
  public static void main(String[] args) {
    if (args.length == 1 && "--resume-reader".equals(args[0])) {
      ResumeReader.run();
      return;
    }
    SpringApplication.run(Application.class, args);
  }

  @Bean
  Clock clock() {
    return Clock.systemUTC();
  }
}
