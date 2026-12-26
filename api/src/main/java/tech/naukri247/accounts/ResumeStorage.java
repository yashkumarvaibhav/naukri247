package tech.naukri247.accounts;

/** No public URLs or filenames. Implementations must not log keys, bodies or credentials. */
interface ResumeStorage {
  boolean enabled();

  void put(String key, byte[] bytes, String type);

  byte[] get(String key);

  void delete(String key);

  final class None implements ResumeStorage {
    public boolean enabled() {
      return false;
    }

    public void put(String key, byte[] bytes, String type) {
      throw new ApiError(409, "resume_storage_disabled");
    }

    public byte[] get(String key) {
      return null;
    }

    public void delete(String key) {
      throw new ApiError(503, "resume_storage_unavailable");
    }
  }
}
