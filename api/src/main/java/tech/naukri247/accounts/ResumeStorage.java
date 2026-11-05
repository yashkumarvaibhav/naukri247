package tech.naukri247.accounts;

/** No public URLs or filenames. Implementations must not log keys, bodies or credentials. */
interface ResumeStorage {
  boolean enabled();

  void put(String key, byte[] bytes, String type);

  void delete(String key);

  final class None implements ResumeStorage {
    public boolean enabled() {
      return false;
    }

    public void put(String key, byte[] bytes, String type) {
      throw new ApiError(409, "resume_storage_disabled");
    }

    public void delete(String key) {
      throw new ApiError(503, "resume_storage_unavailable");
    }
  }
}
