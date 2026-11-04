package tech.naukri247.api;

import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;
import tech.naukri247.api.entity.User;
import tech.naukri247.api.repository.UserRepository;
import tech.naukri247.api.service.UsernameService;

import java.util.Optional;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;
import static org.mockito.Mockito.*;

@ExtendWith(MockitoExtension.class)
class UsernameServiceTest {

    @Mock private UserRepository userRepository;
    private UsernameService usernameService;

    @BeforeEach
    void setUp() {
        usernameService = new UsernameService(userRepository);
    }

    @Test
    @DisplayName("AU-3: Valid username is allowed")
    void testValidUsername() {
        when(userRepository.existsByUsername("yash.v")).thenReturn(false);

        var check = usernameService.checkAvailability("yash.v");
        assertThat(check.available()).isTrue();
    }

    @Test
    @DisplayName("AU-3: Short or invalid username is rejected")
    void testShortOrInvalidUsername() {
        var checkShort = usernameService.checkAvailability("ya");
        assertThat(checkShort.available()).isFalse();
        assertThat(checkShort.reason()).contains("between 3 and 30 characters");

        var checkInvalidChars = usernameService.checkAvailability("yash@dev!");
        assertThat(checkInvalidChars.available()).isFalse();
        assertThat(checkInvalidChars.reason()).contains("lowercase letters, numbers");
    }

    @Test
    @DisplayName("AU-3: Reserved username is rejected with suggestion")
    void testReservedUsername() {
        var check = usernameService.checkAvailability("admin");
        assertThat(check.available()).isFalse();
        assertThat(check.reason()).contains("reserved");
        assertThat(check.suggestion()).startsWith("admin");
    }

    @Test
    @DisplayName("AU-3: Taken username returns exact message copy with suggestion")
    void testTakenUsername() {
        when(userRepository.existsByUsername("yash.vaibhav")).thenReturn(true);
        when(userRepository.existsByUsername("yash.vaibhav2")).thenReturn(false);

        var check = usernameService.checkAvailability("yash.vaibhav");
        assertThat(check.available()).isFalse();
        assertThat(check.reason()).isEqualTo("That username is taken. Try `yash.vaibhav2` or another one.");
    }

    @Test
    @DisplayName("AU-3: Username cannot be changed later once chosen")
    void testUsernameCannotBeChangedLater() {
        User user = new User();
        user.setEmail("yash@example.com");
        user.setUsername("yash.original");

        when(userRepository.findById(1L)).thenReturn(Optional.of(user));

        assertThatThrownBy(() -> usernameService.setUsername(1L, "yash.new"))
                .isInstanceOf(IllegalStateException.class)
                .hasMessageContaining("cannot be changed");

        verify(userRepository, never()).save(any());
    }

    @Test
    @DisplayName("AU-3: First-time username selection saves lowercase username")
    void testFirstTimeUsernameSelection() {
        User user = new User();
        user.setEmail("yash@example.com");
        user.setUsername(null);

        when(userRepository.findById(1L)).thenReturn(Optional.of(user));
        when(userRepository.existsByUsername("yash.dev")).thenReturn(false);
        when(userRepository.save(any(User.class))).thenAnswer(i -> i.getArgument(0));

        User updated = usernameService.setUsername(1L, "Yash.Dev");

        assertThat(updated.getUsername()).isEqualTo("yash.dev");
        verify(userRepository).save(user);
    }
}
