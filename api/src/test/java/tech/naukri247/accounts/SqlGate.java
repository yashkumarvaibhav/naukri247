package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import java.lang.reflect.InvocationTargetException;
import java.lang.reflect.Proxy;
import java.sql.*;
import java.util.List;
import java.util.concurrent.*;
import java.util.concurrent.atomic.AtomicInteger;
import javax.sql.DataSource;
import org.springframework.jdbc.datasource.DelegatingDataSource;

/**
 * A barrier for tests. It stops the first thread that runs a chosen SQL statement, right before or
 * right after it, so that searches, reloads and edits meet in a fixed order instead of by luck.
 */
final class SqlGate implements AutoCloseable {
  private static final long PATIENCE = TimeUnit.SECONDS.toNanos(20);
  private static final List<SqlGate> CLOSED = new CopyOnWriteArrayList<>();

  private volatile Connection held;
  private volatile int beforeReturn = -1;

  int networkTimeout() throws SQLException {
    return held.getNetworkTimeout();
  }

  int timeoutBeforeReturn() {
    return beforeReturn;
  }

  private final String part;
  private final boolean after;
  private final boolean atCommit;
  private final int stopAt;
  private final AtomicInteger seen = new AtomicInteger();
  private final CountDownLatch reached = new CountDownLatch(1);
  private final CountDownLatch open = new CountDownLatch(1);

  private SqlGate(String part, boolean after, int stopAt, boolean atCommit) {
    this.part = part;
    this.after = after;
    this.atCommit = atCommit;
    this.stopAt = stopAt;
    CLOSED.add(this);
  }

  /** Stops the thread that is about to run the {@code number}th statement containing this text. */
  static SqlGate before(String part, int number) {
    return new SqlGate(part, false, number, false);
  }

  /** Stops the thread that has just run a statement containing this text. */
  static SqlGate after(String part) {
    return new SqlGate(part, true, 1, false);
  }

  /** The query result is built, but its transaction has not committed or published it yet. */
  static SqlGate beforeCommit(String part) {
    return new SqlGate(part, true, 1, true);
  }

  /** Stops nobody. */
  static SqlGate counter(String part) {
    return new SqlGate(part, false, 0, false);
  }

  // Opt in only on extra diagnostic scans. Never stop the query or wrap its result.
  static SqlGate timestamp(String part, boolean after) {
    return new SqlGate(part, after, -1, false);
  }

  private volatile long mark;

  long mark() {
    assertEquals(1, seen(), part);
    return mark;
  }

  private volatile String statement;

  String statement() {
    return statement;
  }

  int seen() {
    return seen.get();
  }

  /** A completed task that missed the gate did not exercise the intended interleaving. */
  void await(Future<?> work) throws InterruptedException {
    long start = System.nanoTime();
    while (!reached.await(5, TimeUnit.MILLISECONDS)) {
      assertFalse(work.isDone() && reached.getCount() != 0, "work missed gate: " + part);
      assertTrue(System.nanoTime() - start < PATIENCE, "nobody ran: " + part);
    }
  }

  void open() {
    open.countDown();
  }

  @Override
  public void close() {
    CLOSED.remove(this);
    open();
  }

  private static void pass(String sql, boolean after, Connection owner)
      throws InterruptedException {
    for (var gate : CLOSED) {
      if (gate.after != after || !sql.contains(gate.part)) continue;
      if (gate.stopAt == -1) gate.mark = System.nanoTime();
      gate.statement = sql;
      if (gate.seen.incrementAndGet() != gate.stopAt) continue;
      gate.held = owner;
      if (!gate.atCommit) gate.stop();
    }
  }

  private void stop() throws InterruptedException {
    reached.countDown();
    assertTrue(open.await(PATIENCE, TimeUnit.NANOSECONDS), "never opened: " + part);
  }

  // One-off diagnostic only, scoped to the synchronous search on this thread.
  static final ThreadLocal<String> mainScan = new ThreadLocal<>();

  static DataSource watch(DataSource source) {
    return new DelegatingDataSource(source) {
      @Override
      public Connection getConnection() throws SQLException {
        return watch(Connection.class, super.getConnection(), null, null);
      }
    };
  }

  /** Statements hand out the watched connection, because Spring compares it with its own. */
  private static <T> T watch(Class<T> type, T target, String prepared, Connection owner) {
    return type.cast(
        Proxy.newProxyInstance(
            SqlGate.class.getClassLoader(),
            new Class<?>[] {type},
            (self, method, args) -> {
              String name = method.getName();
              if (name.equals("commit"))
                for (var gate : CLOSED) if (gate.atCommit && gate.held == self) gate.stop();
              if (name.equals("close") && type == Connection.class) {
                for (var gate : CLOSED)
                  if (gate.held == self && !gate.held.isClosed())
                    gate.beforeReturn = gate.held.getNetworkTimeout();
              }
              if (name.equals("equals")) return self == args[0];
              if (name.equals("getConnection")) return owner;
              String text = args != null && args[0] instanceof String first ? first : prepared;
              if (name.equals("prepareStatement")
                  && mainScan.get() != null
                  && text.startsWith("WITH publication_keys AS MATERIALIZED")) {
                text = mainScan.get();
                args[0] = text;
              }
              boolean runs = name.startsWith("execute") && text != null;
              if (runs) pass(text, false, owner);
              Object result;
              try {
                result = method.invoke(target, args);
              } catch (InvocationTargetException e) {
                throw e.getCause();
              }
              if (runs) pass(text, true, owner);
              if (name.equals("prepareStatement"))
                return watch(
                    PreparedStatement.class, (PreparedStatement) result, text, (Connection) self);
              if (name.equals("createStatement"))
                return watch(Statement.class, (Statement) result, null, (Connection) self);
              return result;
            }));
  }
}
