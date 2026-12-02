/** Signed-in job panel: history, Escape, focus return, and same-origin panel fetches. */
export const JOB_PANEL_SCRIPT = `(function(){
  var root = document.querySelector(".jobs-shell");
  if (!root) return;
  var ticket = 0;
  var flight = null;
  var lastFocus = null;
  var resultsScroll = 0;
  var narrow = window.matchMedia("(max-width: 959px)");
  function syncReturn() {
    var next = location.pathname + location.search;
    if (next.length > 500 || next.indexOf("\\\\") !== -1) return;
    document.querySelectorAll('form[action="/theme"] input[name="next"]').forEach(function(input) { input.value = next; });
  }
  function listPath(href) {
    try {
      var url = new URL(href, location.origin);
      if (url.origin !== location.origin || url.username !== "" || url.password !== "" || url.hash !== "" || url.pathname !== "/jobs") return "/jobs";
      return url.pathname + url.search;
    } catch (error) {
      return "/jobs";
    }
  }
  function resultsHref(panel) {
    var back = panel && panel.querySelector("[data-panel-close]");
    return listPath((back && back.getAttribute("href")) || "/jobs");
  }
  function measureHeader() {
    var header = document.querySelector(".header");
    if (!header) return;
    document.documentElement.style.setProperty("--site-header", Math.ceil(header.getBoundingClientRect().height) + "px");
  }
  function syncChrome() {
    measureHeader();
    var panel = document.getElementById("job-panel");
    document.querySelectorAll("[data-panel-inert]").forEach(function(element) {
      element.removeAttribute("inert");
      element.removeAttribute("data-panel-inert");
    });
    if (panel && narrow.matches) {
      var node = panel;
      while (node.parentElement) {
        Array.prototype.forEach.call(node.parentElement.children, function(child) {
          if (child === node || child.tagName === "SCRIPT") return;
          child.setAttribute("inert", "");
          child.setAttribute("data-panel-inert", "");
        });
        if (node.parentElement === document.body) break;
        node = node.parentElement;
      }
    }
    if (panel) panel.setAttribute("aria-modal", narrow.matches ? "true" : "false");
    document.querySelectorAll("[data-native-share]").forEach(function(button) {
      if (typeof navigator.share === "function") button.hidden = false;
    });
    var collapsed = root.hasAttribute("data-results-collapsed");
    root.querySelectorAll("[data-results-toggle]").forEach(function(button) {
      button.setAttribute("aria-pressed", collapsed ? "true" : "false");
      button.setAttribute("aria-label", collapsed ? "Show results" : "Hide results");
    });
    syncSplit();
  }
  var MIN_PANEL = 280;
  var MIN_LIST = 548;
  var SPLIT = 20;
  function splitEl() { return root.querySelector(":scope > .job-split"); }
  function besideList() {
    return !root.hasAttribute("data-panel-standalone") && !!root.querySelector(":scope > .browse") && !!document.getElementById("job-panel");
  }
  function maxPanelWidth() {
    return Math.max(MIN_PANEL, Math.floor(root.getBoundingClientRect().width - MIN_LIST - SPLIT));
  }
  function widthState(split) {
    if (split.classList.contains("profile-split")) {
      return { panel: split.parentElement, style: document.documentElement.style, property: "--profile-panel-width" };
    }
    return { panel: document.getElementById("job-panel"), style: root.style, property: "--job-panel-width" };
  }
  function clampWidth(split, px) {
    var state = widthState(split);
    var maxPanel = maxPanelWidth();
    var width = Math.round(Math.min(maxPanel, Math.max(MIN_PANEL, px)));
    state.style.setProperty(state.property, width + "px");
    split.setAttribute("aria-valuemin", String(MIN_PANEL));
    split.setAttribute("aria-valuemax", String(maxPanel));
    split.setAttribute("aria-valuenow", String(width));
  }
  function newSplit(label, id) {
    var split = document.createElement("div");
    split.className = "job-split";
    split.setAttribute("role", "separator");
    split.setAttribute("aria-orientation", "vertical");
    split.setAttribute("aria-label", label);
    split.setAttribute("aria-controls", id);
    split.tabIndex = 0;
    return split;
  }
  function fitSplit(split) {
    var state = widthState(split);
    var saved = parseFloat(state.style.getPropertyValue(state.property));
    clampWidth(split, isNaN(saved) ? state.panel.getBoundingClientRect().width : saved);
  }
  function syncSplit() {
    var split = splitEl();
    if (!besideList() || narrow.matches) { if (split) split.remove(); return; }
    if (!split) {
      split = newSplit("Resize job detail", "job-panel");
      root.insertBefore(split, root.querySelector(":scope > .browse"));
    }
    fitSplit(split);
  }
  function syncProfileSplit() {
    var profile = document.getElementById("profile-panel");
    if (!profile) return;
    var split = profile.querySelector(":scope > .profile-split");
    if (narrow.matches) { if (split) split.remove(); return; }
    if (!split) {
      split = newSplit("Resize profile panel", "profile-panel-body");
      split.classList.add("profile-split");
      profile.appendChild(split);
    }
    fitSplit(split);
  }
  function eventSplit(event) {
    if (narrow.matches || !event.target || !event.target.closest) return null;
    return event.target.closest(".job-split");
  }
  var drag = null;
  document.addEventListener("pointerdown", function(event) {
    var split = eventSplit(event);
    if (!split || event.button !== 0) return;
    var panel = widthState(split).panel;
    if (!panel) return;
    drag = { id: event.pointerId, x: event.clientX, width: panel.getBoundingClientRect().width, split: split };
    split.setPointerCapture(event.pointerId);
    event.preventDefault();
  });
  document.addEventListener("pointermove", function(event) {
    if (!drag || event.pointerId !== drag.id) return;
    clampWidth(drag.split, drag.width + (drag.x - event.clientX));
  });
  function endDrag(event) { if (!drag || event.pointerId !== drag.id) return; drag = null; }
  document.addEventListener("pointerup", endDrag);
  document.addEventListener("pointercancel", endDrag);
  document.addEventListener("lostpointercapture", endDrag);
  document.addEventListener("keydown", function(event) {
    var split = eventSplit(event);
    if (!split) return;
    var panel = widthState(split).panel;
    if (!panel) return;
    var current = panel.getBoundingClientRect().width;
    var step = event.shiftKey ? 80 : 24;
    if (event.key === "ArrowLeft") { event.preventDefault(); clampWidth(split, current + step); }
    else if (event.key === "ArrowRight") { event.preventDefault(); clampWidth(split, current - step); }
    else if (event.key === "Home") { event.preventDefault(); clampWidth(split, MIN_PANEL); }
    else if (event.key === "End") { event.preventDefault(); clampWidth(split, maxPanelWidth()); }
  });
  document.addEventListener("wheel", function(event) {
    if (event.ctrlKey) return;
    var panel = document.getElementById("job-panel");
    var node = event.target && event.target.nodeType === 1 ? event.target : (event.target && event.target.parentElement);
    if (!panel || !node || !node.closest || !panel.contains(node)) return;
    var menu = node.closest(".share-menu[open] div");
    var scroller = panel.querySelector(".job-panel-scroll");
    if (root.hasAttribute("data-job-page") && !narrow.matches) return;
    var box = menu && menu.scrollHeight > menu.clientHeight + 1 ? menu : (scroller || panel);
    event.preventDefault();
    box.scrollTop += event.deltaY;
  }, { passive: false, capture: true });
  window.addEventListener("resize", function() { syncSplit(); syncProfileSplit(); });
  new MutationObserver(syncProfileSplit).observe(document.body, { childList: true });
  function focusables(panel) {
    return Array.prototype.filter.call(panel.querySelectorAll("a[href], button:not([disabled]), input:not([disabled]), select, textarea, summary"), function(element) {
      if (element.hidden || element.closest("[hidden]") || element.type === "hidden") return false;
      var style = window.getComputedStyle(element);
      if (style.display === "none" || style.visibility === "hidden") return false;
      var menu = element.closest("details");
      return !menu || menu.open || element.tagName === "SUMMARY";
    });
  }
  function listTitle(asHeading) {
    var current = document.querySelector("main h1.page-title, main p.page-title");
    if (!current) return;
    if (asHeading && current.tagName === "H1") return;
    if (!asHeading && current.tagName === "P") return;
    var next = document.createElement(asHeading ? "h1" : "p");
    next.className = "page-title";
    next.textContent = current.textContent;
    current.replaceWith(next);
  }
  function focusCard(id, preventScroll) {
    var card = lastFocus && document.contains(lastFocus) ? lastFocus : null;
    if (!card && id) card = document.querySelector('.cards a.card[href^="/jobs/' + id + '"]');
    if (card) { card.focus({ preventScroll: preventScroll }); return; }
    var title = document.querySelector("main h1.page-title, main p.page-title");
    if (!title) return;
    title.setAttribute("tabindex", "-1");
    title.focus({ preventScroll: preventScroll });
  }
  function markSelected(id) {
    document.querySelectorAll(".cards a.card").forEach(function(card) {
      var href = card.getAttribute("href") || "";
      var match = /^\\/jobs\\/([A-Za-z0-9_-]{1,64})(?:\\?|$)/.exec(href);
      if (id && match && match[1] === id) card.setAttribute("aria-current", "page");
      else card.removeAttribute("aria-current");
    });
  }
  function stopFlight() {
    if (!flight) return;
    flight.abort();
    flight = null;
  }
  function restoreResults() {
    if (!root.hasAttribute("data-results-collapsed")) return false;
    root.removeAttribute("data-results-collapsed");
    window.scrollTo({ left: 0, top: resultsScroll, behavior: "instant" });
    return true;
  }
  function closePanel() {
    ticket += 1;
    stopFlight();
    var panel = document.getElementById("job-panel");
    var id = panel ? (panel.getAttribute("data-job-id") || "") : "";
    if (panel) panel.remove();
    var restored = restoreResults();
    markSelected("");
    listTitle(true);
    document.title = "Browse jobs — naukri24x7";
    root.setAttribute("aria-busy", "false");
    syncReturn();
    syncChrome();
    if (panel || lastFocus) focusCard(id, restored);
    lastFocus = null;
  }
  function mount(html) {
    var parsed = new DOMParser().parseFromString(html, "text/html");
    var next = parsed.getElementById("job-panel");
    if (!next) return false;
    var current = document.getElementById("job-panel");
    if (current) current.replaceWith(next);
    else root.insertBefore(next, root.firstChild);
    listTitle(false);
    var titled = next.getAttribute("data-document-title");
    if (titled) document.title = titled;
    root.setAttribute("aria-busy", "false");
    syncChrome();
    markSelected(next.getAttribute("data-job-id") || "");
    next.focus({ preventScroll: true });
    return true;
  }
  function retreat() {
    var panel = document.getElementById("job-panel");
    var href = resultsHref(panel);
    if (root.hasAttribute("data-panel-standalone") || !root.querySelector(":scope > .browse")) {
      location.assign(href);
      return;
    }
    if (history.state && history.state.jobPanel === true) { history.back(); return; }
    if (!panel) { closePanel(); return; }
    history.pushState({ jobPanel: false }, "", href);
    closePanel();
  }
  function jobIdFrom(href) {
    var match = /^\\/jobs\\/([A-Za-z0-9_-]{1,64})(?:\\?|$)/.exec(href);
    return match ? match[1] : "";
  }
  function listReturn(href) {
    try {
      var url = new URL(href, location.origin);
      return listPath(url.searchParams.get("from") || "/jobs");
    } catch (error) {
      return "/jobs";
    }
  }
  function placePanel(panel) {
    var current = document.getElementById("job-panel");
    if (current) current.replaceWith(panel);
    else root.insertBefore(panel, root.firstChild);
    listTitle(false);
    syncChrome();
  }
  function showPending(href) {
    var panel = document.createElement("aside");
    panel.id = "job-panel";
    panel.className = "job-panel";
    panel.setAttribute("role", "dialog");
    panel.setAttribute("aria-modal", narrow.matches ? "true" : "false");
    panel.setAttribute("aria-labelledby", "job-panel-title");
    panel.setAttribute("aria-busy", "true");
    panel.setAttribute("data-pending", "");
    panel.tabIndex = -1;
    var id = jobIdFrom(href);
    if (id) panel.setAttribute("data-job-id", id);
    var bar = document.createElement("div");
    bar.className = "job-panel-bar";
    var back = document.createElement("a");
    back.className = "btn tiny";
    back.href = listReturn(href);
    back.setAttribute("data-panel-close", "");
    back.textContent = "Close";
    bar.appendChild(back);
    var status = document.createElement("p");
    status.className = "job-pending";
    status.id = "job-panel-title";
    status.setAttribute("role", "status");
    status.textContent = "Loading this job";
    var skeleton = document.createElement("div");
    skeleton.className = "job-skeleton";
    skeleton.setAttribute("aria-hidden", "true");
    for (var mark = 0; mark < 4; mark += 1) skeleton.appendChild(document.createElement("i"));
    panel.appendChild(bar);
    panel.appendChild(status);
    panel.appendChild(skeleton);
    placePanel(panel);
    markSelected(id);
    panel.focus({ preventScroll: true });
  }
  function showNotice(href, message, retry) {
    var panel = document.createElement("aside");
    panel.id = "job-panel";
    panel.className = "job-panel";
    panel.setAttribute("role", "dialog");
    panel.setAttribute("aria-modal", narrow.matches ? "true" : "false");
    panel.setAttribute("aria-labelledby", "job-panel-title");
    panel.tabIndex = -1;
    var id = jobIdFrom(href);
    if (id) panel.setAttribute("data-job-id", id);
    var bar = document.createElement("div");
    bar.className = "job-panel-bar";
    var back = document.createElement("a");
    back.className = "btn tiny";
    back.href = listReturn(href);
    back.setAttribute("data-panel-close", "");
    back.textContent = "Back to results";
    bar.appendChild(back);
    var title = document.createElement("p");
    title.className = "job-pending";
    title.id = "job-panel-title";
    title.setAttribute("role", "status");
    title.textContent = message;
    panel.appendChild(bar);
    panel.appendChild(title);
    var button = null;
    if (retry) {
      button = document.createElement("button");
      button.type = "button";
      button.className = "btn";
      button.setAttribute("data-panel-retry", href);
      button.textContent = "Try again";
      panel.appendChild(button);
    }
    placePanel(panel);
    root.setAttribute("aria-busy", "false");
    if (button) button.focus();
    else back.focus();
  }
  function showProblem(href) {
    showNotice(href, "This job didn't load. Try again.", true);
  }
  async function openJob(href, push) {
    if (!/^\\/jobs\\/[A-Za-z0-9_-]{1,64}(?:\\?|$)/.test(href)) return;
    var mine = ++ticket;
    stopFlight();
    var controller = new AbortController();
    flight = controller;
    if (push) history.pushState({ jobPanel: true }, "", href);
    listTitle(false);
    syncReturn();
    showPending(href);
    root.setAttribute("aria-busy", "true");
    var response;
    try {
      response = await fetch(href, { headers: { "x-naukri247-panel": "1", accept: "text/html" }, cache: "no-store", credentials: "same-origin", signal: controller.signal });
    } catch (error) {
      if (mine !== ticket || (error && error.name === "AbortError")) return;
      showProblem(href);
      return;
    }
    if (mine !== ticket) return;
    if (response.redirected) { location.assign(response.url); return; }
    if (!response.ok) {
      if (response.status === 404) showNotice(href, "This job isn't open any more, or the link is out of date.", false);
      else if (response.status === 429) showNotice(href, "You're searching very quickly. Please wait a minute, then try again.", true);
      else showProblem(href);
      return;
    }
    var html;
    try { html = await response.text(); }
    catch (error) {
      if (mine !== ticket) return;
      showProblem(href);
      return;
    }
    if (mine !== ticket) return;
    if (!mount(html)) showProblem(href);
  }
  document.addEventListener("click", function(event) {
    var target = event.target && event.target.closest ? event.target : (event.target && event.target.parentElement);
    if (!target || !target.closest) return;
    if (event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
    var openMenu = document.querySelector(".share-menu[open]");
    if (openMenu && !openMenu.contains(target)) openMenu.open = false;
    var retry = target.closest("[data-panel-retry]");
    if (retry && root.contains(retry)) {
      event.preventDefault();
      openJob(retry.getAttribute("data-panel-retry") || "", false);
      return;
    }
    var toggle = target.closest("[data-results-toggle]");
    if (toggle && root.contains(toggle)) {
      event.preventDefault();
      if (narrow.matches || root.hasAttribute("data-panel-standalone") || !root.querySelector(":scope > .browse")) return;
      if (!restoreResults()) {
        resultsScroll = window.scrollY;
        measureHeader();
        root.setAttribute("data-results-collapsed", "");
        var active = document.activeElement;
        if (active && active.closest && active.closest("#job-results, .browse")) toggle.focus();
      }
      syncChrome();
      return;
    }
    var copy = target.closest("[data-copy-link]");
    if (copy) {
      event.preventDefault();
      var url = copy.getAttribute("data-copy-link") || "";
      var status = document.getElementById("share-status");
      var write = navigator.clipboard && navigator.clipboard.writeText ? navigator.clipboard.writeText(url) : Promise.reject();
      write.then(function() { if (status) status.textContent = "Link copied"; }).catch(function() {
        var box = document.querySelector("#job-panel .share-url");
        if (box) { box.hidden = false; box.focus(); box.select(); }
        if (status) status.textContent = "Select the link and copy it";
      });
      return;
    }
    var nativeShare = target.closest("[data-native-share]");
    if (nativeShare) {
      event.preventDefault();
      var shareStatus = document.getElementById("share-status");
      if (typeof navigator.share !== "function") return;
      navigator.share({ title: nativeShare.getAttribute("data-share-title") || "", url: nativeShare.getAttribute("data-share-url") || "" }).then(function() {
        if (shareStatus) shareStatus.textContent = "Share sheet opened";
      }).catch(function(error) {
        if (error && error.name === "AbortError") return;
        if (shareStatus) shareStatus.textContent = "Couldn't open the share sheet. Copy the link instead.";
      });
      return;
    }
    if (target.closest("[data-panel-close]")) { event.preventDefault(); retreat(); return; }
    var card = target.closest("a.card");
    if (!card || !card.closest(".cards")) return;
    var href = card.getAttribute("href") || "";
    if (!/^\\/jobs\\/[A-Za-z0-9_-]{1,64}(?:\\?|$)/.test(href)) return;
    event.preventDefault();
    lastFocus = card;
    openJob(href, true);
  });
  document.addEventListener("keydown", function(event) {
    if (event.key !== "Tab" || event.altKey || event.ctrlKey || event.metaKey || !narrow.matches) return;
    var panel = document.getElementById("job-panel");
    if (!panel) return;
    var items = focusables(panel);
    if (!items.length) { event.preventDefault(); panel.focus(); return; }
    var active = document.activeElement;
    var first = items[0];
    var last = items[items.length - 1];
    if (event.shiftKey) {
      if (active === first || active === panel || !panel.contains(active)) { event.preventDefault(); last.focus(); }
      return;
    }
    if (active === last || !panel.contains(active)) { event.preventDefault(); first.focus(); }
  }, true);
  document.addEventListener("keydown", function(event) {
    if (event.key !== "Escape") return;
    var node = event.target && event.target.closest ? event.target : null;
    var menu = node && node.closest(".account-menu");
    if (menu && menu.open) return;
    var share = node && node.closest(".share-menu");
    if (share && share.open) {
      share.open = false;
      var summary = share.querySelector("summary");
      if (summary) summary.focus();
      event.preventDefault();
      return;
    }
    if (!document.getElementById("job-panel") && !(history.state && history.state.jobPanel === true)) return;
    event.preventDefault();
    retreat();
  });
  window.addEventListener("popstate", function() {
    syncReturn();
    var match = /^\\/jobs\\/([A-Za-z0-9_-]{1,64})$/.exec(location.pathname);
    if (!match) { closePanel(); return; }
    restoreResults();
    openJob(location.pathname + location.search, false);
  });
  var siteHeader = document.querySelector(".header");
  if (siteHeader) new ResizeObserver(measureHeader).observe(siteHeader);
  narrow.addEventListener("change", function() {
    syncChrome();
    var panel = document.getElementById("job-panel");
    if (panel && narrow.matches) panel.focus({ preventScroll: true });
  });
  syncReturn();
  syncChrome();
  var initial = document.getElementById("job-panel");
  if (initial && narrow.matches) initial.focus({ preventScroll: true });
})();`;
