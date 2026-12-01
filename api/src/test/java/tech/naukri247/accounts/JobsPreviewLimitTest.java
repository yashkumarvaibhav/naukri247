package tech.naukri247.accounts;

import static org.junit.jupiter.api.Assertions.*;

import org.junit.jupiter.api.Test;

/** The public preview window stays bounded and does not use the signed-in map. */
class JobsPreviewLimitTest {
  static final long AT = 1_793_966_405L; // 2026-11-06T12:00:05Z

  @Test
  void perClientCapKeepsRetryAfterAndResetsNextMinute() {
    var limits = new Jobs.PreviewLimiter();
    for (int i = 0; i < Jobs.PREVIEW_PER_MINUTE; i++) limits.admit("one", AT);
    var over = assertThrows(ApiError.class, () -> limits.admit("one", AT));
    assertEquals(429, over.status);
    assertEquals("too_many_searches", over.code);
    assertEquals(55, over.retryAfter);
    limits.admit("two", AT);
    assertEquals(2, limits.stored());
    limits.admit("one", AT + 60);
    assertEquals(1, limits.stored());
  }

  @Test
  void clientTableAndTotalBudgetStayBounded() {
    var limits = new Jobs.PreviewLimiter();
    for (int i = 0; i < Jobs.PreviewLimiter.CLIENTS; i++) limits.admit("c" + i, AT);
    assertEquals(Jobs.PreviewLimiter.CLIENTS, limits.stored());
    var extra = assertThrows(ApiError.class, () -> limits.admit("overflow", AT));
    assertEquals(429, extra.status);
    assertEquals(55, extra.retryAfter);
    assertEquals(Jobs.PreviewLimiter.CLIENTS, limits.stored());
    limits.admit("c0", AT);

    var budget = new Jobs.PreviewLimiter();
    for (int i = 0; i < Jobs.PreviewLimiter.TOTAL; i++)
      budget.admit("b" + (i % Jobs.PreviewLimiter.CLIENTS), AT);
    assertEquals(Jobs.PreviewLimiter.CLIENTS, budget.stored());
    var spent = assertThrows(ApiError.class, () -> budget.admit("b0", AT));
    assertEquals(429, spent.status);
    assertEquals("too_many_searches", spent.code);
    assertEquals(55, spent.retryAfter);
    assertTrue(Jobs.PreviewLimiter.TOTAL / Jobs.PreviewLimiter.CLIENTS < Jobs.PREVIEW_PER_MINUTE);
    budget.admit("b0", AT + 60);
  }
}
