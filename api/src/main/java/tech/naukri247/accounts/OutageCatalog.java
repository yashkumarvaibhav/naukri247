package tech.naukri247.accounts;

import java.io.BufferedInputStream;
import java.io.ByteArrayOutputStream;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.net.URI;
import java.nio.channels.FileChannel;
import java.nio.channels.OverlappingFileLockException;
import java.nio.charset.StandardCharsets;
import java.nio.file.*;
import java.nio.file.attribute.PosixFileAttributes;
import java.nio.file.attribute.PosixFilePermission;
import java.nio.file.attribute.PosixFilePermissions;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.sql.ResultSet;
import java.sql.SQLException;
import java.time.Instant;
import java.time.LocalDate;
import java.time.OffsetDateTime;
import java.time.ZoneId;
import java.util.*;
import java.util.regex.Pattern;
import javax.sql.DataSource;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.dao.DataAccessException;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.stereotype.Component;
import org.springframework.transaction.PlatformTransactionManager;
import org.springframework.transaction.TransactionDefinition;
import org.springframework.transaction.support.TransactionTemplate;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.json.JsonMapper;

/**
 * Local, private copy of the published projection. The crawler's committed status is the trigger.
 */
@Component
final class OutageCatalog {
  static final int MAX_BYTES = 8 * 1024 * 1024, MAX_JOBS = 20_000;
  static final String FILE = "outage-catalog.v1";
  private static final int HEADER_BYTES = 65; // SHA-256 hex and newline.
  private static final Set<PosixFilePermission> DIRECTORY_MODE =
      PosixFilePermissions.fromString("rwx------");
  private static final Set<PosixFilePermission> FILE_MODE =
      PosixFilePermissions.fromString("rw-------");
  private static final Instant FIRST = Instant.parse("0001-01-01T00:00:00Z");
  private static final Instant END = Instant.parse("+10000-01-01T00:00:00Z");
  private static final ZoneId INDIA = ZoneId.of("Asia/Kolkata");
  private static final Pattern EDIT_SOURCE =
      Pattern.compile(Publication.EDIT_SOURCE, Pattern.CASE_INSENSITIVE);
  private static final Pattern ID = Pattern.compile("[1-9][0-9]{0,18}");
  private static final Pattern UTC =
      Pattern.compile(
          "[0-9]{4}-[0-9]{2}-[0-9]{2}T(?:[01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](?:\\.[0-9]{1,9})?Z");
  // ECMAScript trim() whitespace and line terminators, including NBSP, narrow NBSP and BOM.
  private static final String SPACE =
      "[\\s\u00a0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000\ufeff]";
  private static final Pattern EDGE_SPACE = Pattern.compile("^" + SPACE + "+|" + SPACE + "+\\z");
  private static final JsonMapper JSON = JsonMapper.builder().build();
  private static final Logger LOG = LoggerFactory.getLogger(OutageCatalog.class);
  private static final String EXPORT_SQL =
      "SELECT"
          + " id,title,company,domains,apply_url,locations,place_line,experience_min,experience_max,"
          + "last_checked_at,"
          + Publication.COLUMNS
          + " FROM jobs.published_jobs"
          + Publication.JOIN
          + " WHERE NOT resolved_tech"
          + Publication.ORDER
          + " LIMIT ?";
  private static final String HOLD_REVISION_SQL =
      "SELECT revision FROM jobs.published_hold_revision";
  private static final String PUBLICATION_FENCE = "publication-fence";

  private final PlatformTransactionManager manager;
  private final JdbcTemplate sql;
  private final TransactionTemplate read;
  private final TransactionTemplate revisionRead;
  Path directory;
  boolean enabled;
  Copy cached;
  private Filtered filtered;

  private record Filtered(Fence fence, LocalDate day, Copy copy) {}

  private record Fence(long revision, String digest, String days) {}

  record Copy(
      Instant refreshedAt,
      String digest,
      byte[] payload,
      Map<Long, Instant> confirmations,
      byte[] datePayload,
      String dateDigest,
      byte[] legacyPayload,
      String legacyDigest) {}

  private record Export(byte[] payload, long holdRevision, String days) {}

  private record SavedJob(
      String id,
      String title,
      String company,
      List<String> domains,
      String applyUrl,
      String postedAt,
      Publication publication,
      List<String> locations,
      @com.fasterxml.jackson.annotation.JsonInclude(
              com.fasterxml.jackson.annotation.JsonInclude.Include.NON_NULL)
          String placeLine,
      Integer experienceMin,
      Integer experienceMax,
      String lastCheckedAt,
      @com.fasterxml.jackson.annotation.JsonInclude(
              com.fasterxml.jackson.annotation.JsonInclude.Include.NON_NULL)
          String group,
      @com.fasterxml.jackson.annotation.JsonInclude(
              com.fasterxml.jackson.annotation.JsonInclude.Include.NON_NULL)
          Integer openingRank) {}

  OutageCatalog(
      DataSource dataSource,
      PlatformTransactionManager manager,
      @Value("${NAUKRI247_OUTAGE_CATALOG_ENABLED:false}") boolean enabled,
      @Value("${STATE_DIRECTORY:/var/lib/naukri247-outage-catalog}") String stateDirectory) {
    this.manager = manager;
    this.enabled = enabled;
    directory = Path.of(stateDirectory);
    sql = new JdbcTemplate(dataSource);
    sql.setFetchSize(64);
    read = new TransactionTemplate(manager);
    read.setReadOnly(true);
    read.setIsolationLevel(TransactionDefinition.ISOLATION_REPEATABLE_READ);
    read.setTimeout(10);
    // A failed revision read must not abort the caller's transaction. Tracker
    // hide runs inside one, and the fence-bound file is still eligible.
    revisionRead = new TransactionTemplate(manager);
    revisionRead.setPropagationBehavior(TransactionDefinition.PROPAGATION_NOT_SUPPORTED);
    revisionRead.setReadOnly(true);
    revisionRead.setTimeout(10);
  }

  @Scheduled(
      initialDelayString = "PT5S",
      fixedDelayString = "${naukri247.outage-catalog.poll-delay:PT5M}")
  void refreshScheduled() {
    if (!enabled) return;
    var progress = new Progress();
    try {
      if (refresh(progress)) LOG.info("Outage catalog refreshed");
    } catch (Exception e) {
      // SQL/Jackson/filesystem exception messages can include input or paths.
      LOG.warn("Outage catalog refresh failed at {}", progress.step);
    }
  }

  private static final class Progress {
    String step = "file";
  }

  boolean refresh() throws IOException {
    return refresh(new Progress());
  }

  private boolean refresh(Progress progress) throws IOException {
    if (!enabled) return false;
    requirePrivateDirectory();
    Path lockPath = directory.resolve("refresh.lock");
    try (var channel =
        FileChannel.open(
            lockPath,
            Set.of(StandardOpenOption.CREATE, StandardOpenOption.WRITE, LinkOption.NOFOLLOW_LINKS),
            PosixFilePermissions.asFileAttribute(FILE_MODE))) {
      try (var lock = channel.tryLock()) {
        if (lock == null) return false;
        Copy current = latest();
        // The timestamp and every job come from the same committed DB snapshot. A failed query,
        // row validation or transaction ends before a candidate can replace the file.
        progress.step = "list";
        Export export = read.execute(status -> export(current, progress));
        if (export == null) return false;
        progress.step = "file";
        publish(export);
        return true;
      }
    } catch (OverlappingFileLockException busy) {
      return false;
    }
  }

  private Export export(Copy current, Progress progress) {
    Instant refreshedAt =
        sql.queryForObject(Jobs.CATALOG_REFRESHED_SQL, (rs, row) -> timestamp(rs, "refreshed_at"));
    long revision = holdRevision();
    progress.step = "file";
    Fence fence = readFence();
    progress.step = "list";
    long stamped = fence == null ? -1L : fence.revision();
    // A file written before the fence existed remains usable only while the
    // publication revision is still zero. A later revision withholds it.
    boolean legacy = revision == 0 && fence == null;
    boolean holdMoved = current != null && !legacy && stamped != revision;
    boolean upgrade =
        current != null
            && (fence == null
                || fence.days() == null
                || current.legacyPayload() == current.payload())
            && !current.confirmations().isEmpty()
            && current.refreshedAt().equals(refreshedAt);
    if (refreshedAt == null
        || (current != null
            && !refreshedAt.isAfter(current.refreshedAt())
            && !holdMoved
            && !upgrade)) return null;
    if (refreshedAt.isAfter(Instant.now())) throw new IllegalArgumentException("future refresh");

    // Export only on a new revision, with membership from this repeatable-read snapshot.
    progress.step = "groups";
    var groups = exportGroups();
    progress.step = "closing days";
    // File-local labels never disclose a sibling outside the bounded export.
    var labels = new HashMap<Long, String>();
    String days =
        sql.queryForObject(
            "SELECT closing_days::text FROM jobs.published_hold_revision", String.class);
    progress.step = "list";
    try (var stream =
        sql.queryForStream(EXPORT_SQL, (rs, row) -> savedJob(rs, groups, labels), MAX_JOBS + 1)) {
      return new Export(
          bounded(stream.iterator(), Instant.now(), refreshedAt, MAX_JOBS, MAX_BYTES),
          revision,
          days);
    }
  }

  private OpeningGroups exportGroups() {
    try {
      return new OpeningIndex(java.time.Clock.systemUTC(), manager).export(sql);
    } catch (org.springframework.dao.DataAccessException failure) {
      LOG.warn("Outage catalog refresh failed at groups, exporting list without groups");
      return new OpeningGroups();
    }
  }

  // Keep a prefix in listing order. Include the envelope, separators and UTF-8 bytes
  // in the limit, and distinguish an exact fit from a discarded lookahead row.
  static byte[] bounded(
      Iterator<?> found, Instant exported, Instant refreshed, int maxJobs, int maxBytes) {
    var rows = new ByteArrayOutputStream();
    String prefix =
        "{\"schemaVersion\":1,\"exportedAt\":\""
            + exported
            + "\",\"refreshedAt\":\""
            + refreshed
            + "\",\"jobCount\":";
    String suffix = ",\"jobs\":[";
    String marker = ",\"partial\":true";
    int count = 0;
    int prefixCount = 0;
    int prefixBytes = 0;
    boolean partial = false;
    while (found.hasNext()) {
      if (count == maxJobs) {
        partial = true;
        break;
      }
      byte[] bytes = JSON.writeValueAsBytes(found.next());
      int size =
          prefix.length()
              + Integer.toString(count + 1).length()
              + suffix.length()
              + rows.size()
              + (count > 0 ? 1 : 0)
              + bytes.length
              + 2;
      if (size > maxBytes) {
        partial = true;
        break;
      }
      if (count++ > 0) rows.write(',');
      rows.writeBytes(bytes);
      // A short final row may cost less than the subset marker. Continue
      // looking for a complete fit while remembering the last marked fit.
      if (size + marker.length() <= maxBytes) {
        prefixCount = count;
        prefixBytes = rows.size();
      }
    }
    int length = partial ? prefixBytes : rows.size();
    String header = prefix + (partial ? prefixCount + marker : Integer.toString(count)) + suffix;
    var body = new ByteArrayOutputStream(header.length() + length + 2);
    body.writeBytes(header.getBytes(StandardCharsets.UTF_8));
    body.write(rows.toByteArray(), 0, length);
    body.write(']');
    body.write('}');
    return body.toByteArray();
  }

  private static SavedJob savedJob(ResultSet row, OpeningGroups groups, Map<Long, String> labels)
      throws SQLException {
    long id = row.getLong("id");
    List<String> domains = Jobs.domains(row.getArray("domains"));
    Instant checked = timestamp(row, "last_checked_at");
    Instant posted = timestamp(row, "posting");
    String label =
        groups.members(id).size() < 2
            ? null
            : labels.computeIfAbsent(
                groups.family(id), ignored -> Integer.toString(labels.size() + 1));
    return new SavedJob(
        Long.toString(id),
        catalogText(row.getString("title"), 300, "Untitled role"),
        catalogText(row.getString("company"), 200, "Company not stated"),
        domains,
        applyUrl(row.getString("apply_url")),
        posted == null ? null : posted.toString(),
        Publication.read(row),
        catalogLocations(row.getArray("locations")),
        row.getString("place_line"),
        Jobs.year(row.getObject("experience_min", Integer.class)),
        Jobs.year(row.getObject("experience_max", Integer.class)),
        checked == null ? null : checked.toString(),
        label,
        label == null ? null : groups.rank(id));
  }

  private static String trimCatalogText(String value) {
    return EDGE_SPACE.matcher(value).replaceAll("");
  }

  private static String catalogText(String raw, int limit, String fallback) {
    String text = raw == null ? "" : trimCatalogText(Jobs.clip(trimCatalogText(raw), limit, ""));
    return text.isEmpty() ? fallback : text;
  }

  private static List<String> catalogLocations(java.sql.Array array) throws SQLException {
    if (array == null) return List.of();
    return Arrays.stream((String[]) array.getArray())
        .map(place -> catalogText(place, 120, ""))
        .filter(place -> !place.isEmpty())
        .distinct()
        .limit(20)
        .toList();
  }

  private static String applyUrl(String raw) {
    if (raw == null || raw.length() > 2000) return "";
    try {
      URI url = URI.create(raw);
      if ("https".equalsIgnoreCase(url.getScheme())
          && url.getHost() != null
          && url.getRawUserInfo() == null) return raw;
    } catch (IllegalArgumentException ignored) {
      // An unreadable destination has no Apply link.
    }
    return "";
  }

  private static Instant timestamp(ResultSet row, String column) throws SQLException {
    OffsetDateTime time = row.getObject(column, OffsetDateTime.class);
    return time == null ? null : supported(time.toInstant());
  }

  private static Instant supported(Instant time) {
    if (time.isBefore(FIRST) || !time.isBefore(END))
      throw new IllegalArgumentException("unsupported timestamp");
    return time;
  }

  private void publish(Export export) throws IOException {
    byte[] payload = export.payload();
    String digest = digest(payload);
    // Validate the same bytes the reader will consume before changing the visible version.
    inspect(payload, digest);
    Path temp =
        Files.createTempFile(
            directory, "outage-", ".tmp", PosixFilePermissions.asFileAttribute(FILE_MODE));
    try {
      try (var file = new FileOutputStream(temp.toFile())) {
        file.write((digest + "\n").getBytes(StandardCharsets.US_ASCII));
        file.write(payload);
        file.getFD().sync();
      }
      Files.move(
          temp,
          directory.resolve(FILE),
          StandardCopyOption.ATOMIC_MOVE,
          StandardCopyOption.REPLACE_EXISTING);
      // Persist the rename as well as the file contents on the VM filesystem.
      try (var parent = FileChannel.open(directory, StandardOpenOption.READ)) {
        parent.force(true);
      }
      writeFence(export.holdRevision(), digest, export.days());
    } finally {
      Files.deleteIfExists(temp);
    }
  }

  // The fence names the digest of the payload just written. A reader that sees
  // only one of the two files withholds the catalog, including after a restart.
  private void writeFence(long revision, String digest, String days) throws IOException {
    Path temp =
        Files.createTempFile(
            directory, "fence-", ".tmp", PosixFilePermissions.asFileAttribute(FILE_MODE));
    try {
      try (var file = new FileOutputStream(temp.toFile())) {
        String data = revision + "\n" + digest + "\n" + days + "\n";
        file.write(
            (data + digest(data.getBytes(StandardCharsets.US_ASCII)) + "\n")
                .getBytes(StandardCharsets.US_ASCII));
        file.getFD().sync();
      }
      Files.move(
          temp,
          directory.resolve(PUBLICATION_FENCE),
          StandardCopyOption.ATOMIC_MOVE,
          StandardCopyOption.REPLACE_EXISTING);
      try (var parent = FileChannel.open(directory, StandardOpenOption.READ)) {
        parent.force(true);
      }
    } finally {
      Files.deleteIfExists(temp);
    }
  }

  private Fence readFence() {
    try {
      String text = Files.readString(directory.resolve(PUBLICATION_FENCE));
      String[] lines = text.split("\n", -1);
      if (lines.length < 2 || !lines[0].matches("[0-9]{1,18}") || !lines[1].matches("[0-9a-f]{64}"))
        return null;
      if (lines.length == 3 && lines[2].isEmpty())
        return new Fence(Long.parseLong(lines[0]), lines[1], null);
      if (lines.length != 5 || !lines[4].isEmpty()) return null;
      String data = lines[0] + "\n" + lines[1] + "\n" + lines[2] + "\n";
      if (!digest(data.getBytes(StandardCharsets.US_ASCII)).equals(lines[3])) return null;
      return new Fence(Long.parseLong(lines[0]), lines[1], lines[2]);
    } catch (IOException e) {
      return null;
    }
  }

  private long holdRevision() {
    Long value = sql.queryForObject(HOLD_REVISION_SQL, Long.class);
    return value == null ? 0L : value;
  }

  private long visibleRevision() {
    Long value = revisionRead.execute(status -> sql.queryForObject(HOLD_REVISION_SQL, Long.class));
    return value == null ? 0L : value;
  }

  Copy latest() {
    return latest(LocalDate.now(INDIA));
  }

  synchronized Copy latest(LocalDate today) {
    if (!enabled) return null;
    try {
      requirePrivateDirectory();
      Copy copy = readCopy();
      if (copy == null) return null;
      Fence fence = readFence();
      if (fence == null && Files.exists(directory.resolve(PUBLICATION_FENCE))) return null;
      if (fence != null && !fence.digest().equals(copy.digest())) return null;
      boolean legacy = fence == null || fence.days() == null;
      try {
        if (visibleRevision() != (fence == null ? 0L : fence.revision())) return null;
      } catch (DataAccessException ignored) {
        // Only a deadline-aware fence can stand alone during a database outage.
        if (legacy) return null;
      }
      if (legacy) {
        Long visible =
            revisionRead.execute(
                status ->
                    sql.queryForObject(
                        "SELECT count(*) FROM jobs.published_jobs WHERE id=ANY(?::bigint[])",
                        Long.class,
                        OpeningGroups.ids(copy.confirmations().keySet())));
        return visible != null && visible == copy.confirmations().size() ? copy : null;
      }
      // The verified fence includes the file digest, revision and deadline map.
      // Keep this lookup after disk integrity and live revision checks, under
      // the same monitor as the build. Release yesterday's arrays before parsing.
      if (filtered != null && filtered.fence().equals(fence) && filtered.day().equals(today))
        return filtered.copy();
      filtered = null;
      var deadlines = JSON.readTree(fence.days());
      if (!deadlines.isObject()) return null;
      var closed = new HashSet<Long>();
      for (long id : copy.confirmations().keySet()) {
        var day = deadlines.get(Long.toString(id));
        if (day != null && LocalDate.parse(day.asText()).isBefore(today)) closed.add(id);
      }
      if (closed.isEmpty()) {
        filtered = new Filtered(fence, today, copy);
        return copy;
      }
      // Never mutate the disk cache. Revalidate and derive every wire variant,
      // including its digest and tracker eligibility, from the surviving rows.
      var root = (tools.jackson.databind.node.ObjectNode) JSON.readTree(copy.payload());
      var kept = JSON.createArrayNode();
      for (JsonNode row : root.path("jobs")) {
        if (!closed.contains(Long.parseLong(row.path("id").asText()))) kept.add(row);
      }
      root.set("jobs", kept);
      root.put("jobCount", kept.size());
      byte[] bytes = JSON.writeValueAsBytes(root);
      filtered = new Filtered(fence, today, inspect(bytes, digest(bytes)));
      return filtered.copy();
    } catch (Exception e) {
      return null;
    }
  }

  private Copy readCopy() throws IOException {
    Path file = directory.resolve(FILE);
    var attrs = Files.readAttributes(file, PosixFileAttributes.class, LinkOption.NOFOLLOW_LINKS);
    if (!attrs.isRegularFile()
        || !attrs.permissions().equals(FILE_MODE)
        || attrs.size() <= HEADER_BYTES
        || attrs.size() > HEADER_BYTES + MAX_BYTES) return null;
    try (var in = new BufferedInputStream(Files.newInputStream(file, LinkOption.NOFOLLOW_LINKS))) {
      byte[] header = in.readNBytes(HEADER_BYTES);
      if (header.length != HEADER_BYTES || header[HEADER_BYTES - 1] != '\n') return null;
      String sha = new String(header, 0, HEADER_BYTES - 1, StandardCharsets.US_ASCII);
      if (cached != null && cached.digest().equals(sha))
        return matches(in, cached.payload()) ? cached : null;
      filtered = null;
      cached = inspect(in.readNBytes(MAX_BYTES + 1), sha);
      return cached;
    }
  }

  // Compare the on-disk bytes even for a warm copy. Reusing the verified response array
  // avoids keeping a separate multi-megabyte allocation per concurrent request.
  private static boolean matches(InputStream in, byte[] payload) throws IOException {
    byte[] chunk = new byte[8192];
    for (int offset = 0; offset < payload.length; offset += chunk.length) {
      int length = Math.min(chunk.length, payload.length - offset);
      if (in.readNBytes(chunk, 0, length) != length
          || !Arrays.equals(chunk, 0, length, payload, offset, offset + length)) return false;
    }
    return in.read() == -1;
  }

  private void requirePrivateDirectory() throws IOException {
    if (!directory.isAbsolute()) throw new IOException("absolute private state directory required");
    var attrs =
        Files.readAttributes(directory, PosixFileAttributes.class, LinkOption.NOFOLLOW_LINKS);
    if (!attrs.isDirectory() || !attrs.permissions().equals(DIRECTORY_MODE))
      throw new IOException("private state directory required");
  }

  private static Copy inspect(byte[] bytes, String digest) {
    if (bytes.length == 0 || bytes.length > MAX_BYTES || !digest(bytes).equals(digest))
      throw new IllegalArgumentException("invalid catalog digest or size");
    var root = JSON.readTree(bytes);
    var rows = root.path("jobs");
    var count = root.path("jobCount");
    if (!root.isObject()
        || (root.has("partial")
            ? root.size() != 6
                || !root.path("partial").isBoolean()
                || !root.path("partial").asBoolean()
            : root.size() != 5)
        || !root.path("schemaVersion").isIntegralNumber()
        || !root.path("schemaVersion").canConvertToInt()
        || root.path("schemaVersion").asInt() != 1
        || !rows.isArray()
        || rows.size() > MAX_JOBS
        || !count.isIntegralNumber()
        || !count.canConvertToInt()
        || count.asInt() != rows.size())
      throw new IllegalArgumentException("invalid catalog envelope");
    Instant exportedAt = wireTime(root.path("exportedAt"));
    Instant refreshedAt = wireTime(root.path("refreshedAt"));
    if (refreshedAt.isAfter(exportedAt) || exportedAt.isAfter(Instant.now()))
      throw new IllegalArgumentException("invalid catalog time");
    var confirmations = new HashMap<Long, Instant>();
    for (JsonNode row : rows) {
      if (!row.isObject()
          || (row.has("placeLine") && !validText(row.path("placeLine"), 120))
          || row.size()
              != (row.has("publication") ? 11 : 10)
                  + (row.has("group") ? 2 : 0)
                  + (row.has("placeLine") ? 1 : 0)
          || (row.has("group")
              && (!row.has("publication")
                  || !row.path("group").isTextual()
                  || !ID.matcher(row.path("group").asText()).matches()
                  || !row.path("openingRank").isInt()
                  || row.path("openingRank").asInt() < 1))
          || !ID.matcher(row.path("id").asText()).matches()
          || !row.path("id").isTextual()
          || !validText(row.path("title"), 300)
          || !validText(row.path("company"), 200)
          || !row.path("applyUrl").isTextual()
          || row.path("applyUrl").asText().length() > 2000
          || !validYear(row.path("experienceMin"))
          || !validYear(row.path("experienceMax"))) throw invalidRow();
      long id = Long.parseLong(row.path("id").asText());
      var domains = row.path("domains");
      if (!domains.isArray() || domains.isEmpty() || domains.size() > Jobs.DOMAINS.size())
        throw invalidRow();
      var unique = new HashSet<String>();
      for (JsonNode domain : domains)
        if (!domain.isTextual()
            || !Jobs.DOMAINS.contains(domain.asText())
            || !unique.add(domain.asText())) throw invalidRow();
      var locations = row.path("locations");
      if (!locations.isArray() || locations.size() > 20) throw invalidRow();
      for (JsonNode location : locations) if (!validText(location, 120)) throw invalidRow();
      if (!row.path("postedAt").isNull()) wireTime(row.path("postedAt"));
      if (row.has("publication"))
        validatePublication(row.path("publication"), row.path("postedAt"));
      var checked = row.path("lastCheckedAt");
      Instant confirmed = checked.isNull() ? null : wireTime(checked);
      if (confirmations.containsKey(id) || (confirmed != null && confirmed.isAfter(exportedAt)))
        throw invalidRow();
      confirmations.put(id, confirmed);
    }
    // Old Workers reject additional row keys. Derive their representation only after
    // validating the complete fenced payload, and cache it with that same digest.
    boolean grouped = false;
    for (JsonNode row : rows) {
      if (row.has("group")) {
        ((tools.jackson.databind.node.ObjectNode) row).remove("group");
        ((tools.jackson.databind.node.ObjectNode) row).remove("openingRank");
        grouped = true;
      }
    }
    byte[] dates = grouped ? JSON.writeValueAsBytes(root) : bytes;
    boolean extended = false;
    for (JsonNode row : rows) {
      if (row.has("publication")) {
        ((tools.jackson.databind.node.ObjectNode) row).remove("publication");
        extended = true;
      }
    }
    byte[] legacy = extended ? JSON.writeValueAsBytes(root) : bytes;
    return new Copy(
        refreshedAt,
        digest,
        bytes,
        Collections.unmodifiableMap(confirmations),
        dates,
        grouped ? digest(dates) : digest,
        legacy,
        extended ? digest(legacy) : digest);
  }

  static void validatePublication(JsonNode fact, JsonNode posted) {
    String kind = fact.path("kind").asText();
    String source = fact.path("source").asText();
    String precision = fact.path("precision").asText();
    String value = fact.path("value").asText();
    boolean approximate = fact.path("approximate").asBoolean();
    boolean period = precision.equals("year") || precision.equals("month");
    boolean timestamp = kind.equals("posted") && !approximate && !period;
    if (!fact.isObject()
        || fact.size() != 5
        || !validText(fact.path("source"), 256)
        || EDIT_SOURCE.matcher(source).find()
        || !fact.path("value").isTextual()
        || value.startsWith("0000")
        || !fact.path("approximate").isBoolean()
        || !Set.of("posted", "online_since", "first_seen").contains(kind)
        || kind.equals("first_seen") != source.equals("first_seen_at")
        || (kind.equals("first_seen") && (approximate || !precision.equals("instant")))
        || (kind.equals("online_since")
            && !approximate
            && !Set.of("day", "instant").contains(precision))
        || (approximate && Set.of("instant", "unknown").contains(precision))
        || (precision.equals("week") && !approximate)
        || timestamp == posted.isNull()) throw invalidRow();
    switch (precision) {
      case "year" -> {
        if (!value.matches("[0-9]{4}")) throw invalidRow();
      }
      case "month" -> {
        if (!value.matches("[0-9]{4}-(0[1-9]|1[0-2])")) throw invalidRow();
      }
      case "instant", "day", "week", "unknown" -> {
        if (value.length() != 10) throw invalidRow();
        var day = java.time.LocalDate.parse(value);
        if (timestamp) {
          var at = wireTime(posted);
          var expected =
              precision.equals("day")
                  ? at.atOffset(java.time.ZoneOffset.UTC).toLocalDate()
                  : Jobs.istDay(at);
          if (!day.equals(expected)) throw invalidRow();
        }
      }
      default -> throw invalidRow();
    }
  }

  private static boolean validText(JsonNode value, int limit) {
    return value.isTextual()
        && value.asText().length() <= limit
        && !trimCatalogText(value.asText()).isEmpty();
  }

  private static boolean validYear(JsonNode value) {
    return value.isNull()
        || (value.isIntegralNumber()
            && value.canConvertToInt()
            && value.asInt() >= 0
            && value.asInt() <= 60);
  }

  private static Instant wireTime(JsonNode value) {
    if (!value.isTextual() || !UTC.matcher(value.asText()).matches()) throw invalidRow();
    return supported(Instant.parse(value.asText()));
  }

  private static IllegalArgumentException invalidRow() {
    return new IllegalArgumentException("invalid catalog row");
  }

  boolean containsEligible(long id) {
    Copy copy = latest();
    if (copy == null) return false;
    Instant confirmed = copy.confirmations().get(id);
    Instant now = Instant.now();
    return confirmed != null
        && !confirmed.isAfter(now)
        && !confirmed
            .atZone(INDIA)
            .toLocalDate()
            .isBefore(now.atZone(INDIA).toLocalDate().minusDays(7));
  }

  private static String digest(byte[] bytes) {
    try {
      return HexFormat.of().formatHex(MessageDigest.getInstance("SHA-256").digest(bytes));
    } catch (NoSuchAlgorithmException impossible) {
      throw new IllegalStateException(impossible);
    }
  }
}
