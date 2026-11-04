package tech.naukri247.api;

import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import org.springframework.scheduling.annotation.EnableScheduling;

@SpringBootApplication
@EnableScheduling
public class Naukri247ApiApplication {

    public static void main(String[] args) {
        SpringApplication.run(Naukri247ApiApplication.class, args);
    }
}
