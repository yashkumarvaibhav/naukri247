package tech.naukri247.accounts;

public class ApiError extends RuntimeException {
  final int status;
  final String code;
  final long retryAfter;

  ApiError(int status, String code) {
    this(status, code, 0);
  }

  ApiError(int status, String code, long retryAfter) {
    super(code);
    this.retryAfter = retryAfter;
    this.status = status;
    this.code = code;
  }
}
