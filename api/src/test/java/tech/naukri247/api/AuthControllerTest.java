package tech.naukri247.api;

import com.fasterxml.jackson.databind.ObjectMapper;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.autoconfigure.web.servlet.WebMvcTest;
import org.springframework.boot.test.mock.mockito.MockBean;
import org.springframework.context.annotation.Import;
import org.springframework.http.MediaType;
import org.springframework.test.web.servlet.MockMvc;
import tech.naukri247.api.controller.AuthController;
import tech.naukri247.api.entity.Session;
import tech.naukri247.api.entity.User;
import tech.naukri247.api.repository.UserRepository;
import tech.naukri247.api.security.SecurityConfig;
import tech.naukri247.api.security.SessionAuthFilter;
import tech.naukri247.api.service.*;

import java.util.Map;
import java.util.Optional;

import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.when;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.*;

@WebMvcTest(AuthController.class)
@Import(SecurityConfig.class)
class AuthControllerTest {

    @Autowired private MockMvc mockMvc;
    @Autowired private ObjectMapper objectMapper;

    @MockBean private AuthService authService;
    @MockBean private EmailCodeService emailCodeService;
    @MockBean private UsernameService usernameService;
    @MockBean private SessionService sessionService;
    @MockBean private TotpService totpService;
    @MockBean private SessionAuthFilter sessionAuthFilter;
    @MockBean private UserRepository userRepository;

    @Test
    @DisplayName("POST /api/auth/email/send-code returns generic message")
    void testSendEmailCode() throws Exception {
        when(emailCodeService.sendCode(any(), any(), any()))
                .thenReturn(new EmailCodeService.SendResult(true, "If this email can be used, we've sent a 6-digit code to it. It works for 10 minutes.", 60));

        mockMvc.perform(post("/api/auth/email/send-code")
                        .contentType(MediaType.APPLICATION_JSON)
                        .content(objectMapper.writeValueAsString(Map.of("email", "yash@example.com"))))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.message").value("If this email can be used, we've sent a 6-digit code to it. It works for 10 minutes."));
    }

    @Test
    @DisplayName("POST /api/auth/email/verify sets HttpOnly cookie on success")
    void testVerifyEmailCodeSuccess() throws Exception {
        User user = new User();
        user.setEmail("yash@example.com");
        user.setUsername("yash");

        Session session = new Session();
        session.setId("test-session-id-12345");
        session.setUserId(1L);

        when(sessionService.getCookieName()).thenReturn("naukri247_session");
        when(sessionService.isCookieSecure()).thenReturn(false);

        when(authService.verifyEmailCodeLogin(any(), any(), any(), any()))
                .thenReturn(new AuthService.LoginResult(true, "Signed in successfully.", session, user, false, null, false));

        mockMvc.perform(post("/api/auth/email/verify")
                        .contentType(MediaType.APPLICATION_JSON)
                        .content(objectMapper.writeValueAsString(Map.of("email", "yash@example.com", "code", "123456"))))
                .andExpect(status().isOk())
                .andExpect(header().exists("Set-Cookie"))
                .andExpect(header().string("Set-Cookie", org.hamcrest.Matchers.containsString("naukri247_session=test-session-id-12345")))
                .andExpect(jsonPath("$.user.email").value("yash@example.com"));
    }

    @Test
    @DisplayName("GET /api/auth/username/check returns live availability")
    void testCheckUsernameAvailability() throws Exception {
        when(usernameService.checkAvailability("yash.dev"))
                .thenReturn(new UsernameService.UsernameCheckResult(true, "Username is available.", "yash.dev"));

        mockMvc.perform(get("/api/auth/username/check").param("username", "yash.dev"))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.available").value(true));
    }
}
