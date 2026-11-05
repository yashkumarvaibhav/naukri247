package tech.naukri247.accounts;

import jakarta.servlet.http.HttpServletRequest;
import java.util.Collections;

final class Gateway {
  static boolean allowed(HttpServletRequest request, boolean production, String key) {
    String path = request.getServletPath();
    if (path.isEmpty()) path = request.getRequestURI();
    if (!production || !(path.equals("/api") || path.startsWith("/api/"))) return true;
    var values = Collections.list(request.getHeaders("X-Naukri247-Gateway"));
    return values.size() == 1 && Crypto.equal(key, values.getFirst());
  }
}
