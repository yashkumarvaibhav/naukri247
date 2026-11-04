package tech.naukri247.api.service;

public interface EmailService {
    void sendVerificationCode(String toEmail, String code, String purpose);
}
