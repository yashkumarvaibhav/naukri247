package tech.naukri247.api.security;

import tech.naukri247.api.entity.Session;
import tech.naukri247.api.entity.User;

public record UserPrincipal(User user, Session session) {}
