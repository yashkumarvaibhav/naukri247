package tech.naukri247.accounts;

public class ApiError extends RuntimeException {
  final int status;
  final String code;

  ApiError(int status, String code) {
    super(code);
    this.status = status;
    this.code = code;
  }
}
