import { publicationAge, watchPublicationAges } from "./publication.ts";
import { FOR_YOU_CLIENT, FOR_YOU_CONFIG } from "./for-you.ts";

/** Signed-in job panel: history, Escape, focus return, and same-origin panel fetches. */
export const JOB_PANEL_SCRIPT = `(function(){
  var root = document.querySelector(".jobs-shell");
  if (!root) return;
  var elapsed = ${publicationAge.toString()};
  var refreshAges = (${watchPublicationAges.toString()})(root, elapsed);
  var ticket = 0;
  var flight = null;
  var lastFocus = null;
  var resultsScroll = 0;
  var narrow = window.matchMedia("(width < 900px)");
  var listHref = location.pathname === "/jobs" ? listForLocation() : resultsHref(document.getElementById("job-panel"));
  var listFlight = null;
  var filterTimer = 0;
  var warm = new Map();
  var warming = new Map();
  var intents = new Map();
  var reads = [];
  var pauseUntil = 0;
  var stale = false;
  var restoringFocus = false;
  var start = new URLSearchParams(location.search);
  var contextWanted = contextFrom(start);
  var focusedPane = contextWanted && start.get("focus") !== "job" ? "context" : "detail";
  var expanded = expansion(start);
  var jobWidth = 540;
  var profileWidth = 440;
  var loadList = root.querySelector(":scope > .browse");
  if (!loadList && contextWanted === "profile") contextWanted = "";
  var suppressed = new Set();
  var refreshAllOnRestore = false;
  function contextFrom(params) {
    var value = params.get("pane");
    return value === "profile" || value === "tracker" ? value : "";
  }
  function preference(key, value) {
    try {
      if (value !== undefined) sessionStorage.setItem("naukri247-" + key, value);
      return sessionStorage.getItem("naukri247-" + key);
    } catch (error) { return null; }
  }
  var resultsHidden = preference("results") === "collapsed";
  var filtersPreference = preference("filters");
  function expansion(params) {
    var value = params.get("layout");
    return value === "detail" || value === "profile" ? value : "";
  }
  function detailPane() { return root.querySelector(":scope > #job-panel"); }
  function contextPane() { return root.querySelector(":scope > #profile-panel"); }
  function workspaceHref(list, id) {
    var url = new URL(id ? jobHref(id, list) : list, location.origin);
    var params = url.searchParams;
    if (contextWanted) params.set("pane", contextWanted);
    if (root.hasAttribute("data-job-page") && id) params.set("layout", "job");
    if (contextWanted && id && focusedPane === "detail") params.set("focus", "job");
    if (expanded === "detail" && id || expanded === "profile" && contextWanted) params.set("layout", expanded);
    return url.pathname + url.search;
  }
  function writeWorkspace(push, id) {
    var path = workspaceHref(listHref, id === undefined ? detailPane()?.dataset.jobId : id);
    if (location.pathname + location.search === path) return;
    history[push ? "pushState" : "replaceState"](null, "", path);
    syncReturn();
  }
  function setActive(pane, write) {
    if (focusedPane === pane) return;
    focusedPane = pane;
    if (write && contextWanted && detailPane()) writeWorkspace(false);
    syncChrome();
  }
  function switchContext(next, write, trigger, entry) {
    if (contextWanted && contextWanted !== next) {
      var close = new CustomEvent("naukri247:" + contextWanted + "-request", {
        cancelable: true, detail: { open: false, history: write && !next, switching: !!next }
      });
      if (!root.dispatchEvent(close)) return false;
    }
    if (next) root.dispatchEvent(new CustomEvent("naukri247:" + next + "-request", {
      detail: { open: true, history: write, trigger: trigger, entry: entry }
    }));
    return true;
  }
  function closeContext() { switchContext("", true); }
  root.addEventListener("naukri247:open-context", function(event) {
    var action = event.detail;
    switchContext(action.pane, true, action.trigger, action.entry);
  });
  root.addEventListener("naukri247:context-changed", function(event) {
    var action = event.detail;
    contextWanted = action.open ? action.pane : "";
    if (action.open) {
      if (action.history) { focusedPane = "context"; if (expanded === "detail") expanded = ""; }
    } else {
      if (expanded === "profile") expanded = "";
      focusedPane = "detail";
    }
    stopWarming();
    syncChrome();
    if (action.history) writeWorkspace(action.open);
    if (!action.open && detailPane() && !detailPane().hidden) focusTitle(detailPane());
  });
  root.addEventListener("naukri247:job-visibility", function(event) {
    var action = event.detail;
    if (action.hidden) suppressed.add(action.id);
    else suppressed.delete(action.id);
    syncChrome();
    if (!action.committed || !loadList) return;
    if (matching?.refreshVisibility()) refreshAllOnRestore = true;
    else updateResults(listHref, false, false);
  });
  function paintVisibility() {
    root.querySelectorAll(".cards a.card").forEach(function(card) {
      card.hidden = suppressed.has(jobIdFrom(card.getAttribute("href")));
    });
    root.querySelectorAll(".matching-band").forEach(function(group) {
      group.hidden = !group.querySelector("a.card:not([hidden])");
    });
  }
  root.addEventListener("focusin", activateFromEvent);
  root.addEventListener("pointerdown", activateFromEvent);
  function activateFromEvent(event) {
    var pane = event.target.closest(".job-panel, .profile-panel");
    if (pane && !pane.hidden) setActive(pane.id === "job-panel" ? "detail" : "context", true);
  }
  function toggleExpansion(pane) {
    expanded = expanded === pane ? "" : pane;
    focusedPane = pane === "detail" ? "detail" : "context";
    syncChrome();
    writeWorkspace(false);
  }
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
  function listForLocation() {
    if (location.pathname !== "/jobs") return listReturn(location.href);
    var url = new URL(location.href);
    ["pane", "focus", "layout"].forEach(function(key) { url.searchParams.delete(key); });
    return url.pathname + url.search;
  }
  function jobHref(id, list) {
    return "/jobs/" + id + "?from=" + encodeURIComponent(list);
  }
  function cards() { return Array.from(root.querySelectorAll(".cards a.card:not([hidden])")); }
  function cardFor(id) {
    if (!id) return;
    var page = cards();
    var exact = page.find(function(card) { return jobIdFrom(card.getAttribute("href")) === id; });
    if (exact) return exact;
    var panel = detailPane();
    if (!panel || panel.dataset.jobId !== id || !panel.dataset.openingIds) return;
    var siblings = new Set(panel.dataset.openingIds.split(" "));
    return page.find(function(card) { return siblings.has(jobIdFrom(card.getAttribute("href"))); });
  }
  function nearby(panel) {
    var page = cards();
    var current = panel && cardFor(panel.getAttribute("data-job-id"));
    var at = page.indexOf(current);
    return { at: at, count: page.length, prev: at > 0 ? page[at - 1] : null, next: at >= 0 ? page[at + 1] : null };
  }
  function syncPager(panel) {
    if (!panel) return;
    var bar = panel.querySelector(".job-panel-bar");
    var pager = bar.querySelector(".job-stepper");
    if (!pager) {
      pager = document.createElement("nav");
      pager.className = "job-stepper";
      pager.setAttribute("aria-label", "Jobs on this page");
      pager.innerHTML = '<span class="job-step-count"></span><button type="button" class="btn tiny" aria-label="Previous job" data-job-step="prev">‹</button><button type="button" class="btn tiny" aria-label="Next job" data-job-step="next">›</button>';
      bar.insertBefore(pager, bar.querySelector(".share-menu, [data-job-actions], [data-pane-expand]"));
    }
    var around = nearby(panel);
    pager.hidden = around.at < 0;
    pager.querySelector(".job-step-count").textContent = (around.at + 1) + " of " + around.count;
    ["prev", "next"].forEach(function(step) { pager.querySelector('[data-job-step="' + step + '"]').disabled = !around[step]; });
  }
  function measureHeader() {
    var header = document.querySelector(".header");
    if (!header) return;
    document.documentElement.style.setProperty("--site-header", Math.ceil(header.getBoundingClientRect().height) + "px");
  }
  function syncChrome() {
    measureHeader();
    paintVisibility();
    var job = detailPane();
    var profile = contextPane();
    var browse = root.querySelector(":scope > .browse");
    var phone = narrow.matches;
    var available = root.getBoundingClientRect().width;
    var columns = phone || !loadList && !!profile || available < MIN_LIST + MIN_JOB + SPLIT ? 0 :
      window.innerWidth >= 1500 && available >= MIN_LIST + MIN_JOB + MIN_PROFILE + SPLIT * 2 ? 2 : 1;
    var revealJob = !!job;
    var revealProfile = !!profile;
    if (job && profile && columns < 2) {
      revealJob = focusedPane === "detail";
      revealProfile = !revealJob;
    }
    if (expanded && columns) {
      revealJob = !!job && expanded === "detail";
      revealProfile = !!profile && expanded === "profile";
    }
    var overlay = columns === 0 && (revealJob || revealProfile);
    var resultsOnly = !job && !profile;
    root.dataset.slots = String(columns);
    root.toggleAttribute("data-visible-detail", revealJob);
    root.toggleAttribute("data-visible-context", revealProfile);
    root.toggleAttribute("data-workspace-overlay", overlay);
    root.toggleAttribute("data-results-collapsed", resultsHidden);
    root.dataset.expanded = columns ? expanded : "";
    if (job) {
      job.hidden = !revealJob;
      job.setAttribute("aria-modal", revealJob && overlay ? "true" : "false");
      job.toggleAttribute("data-active-pane", focusedPane === "detail");
    }
    if (profile) {
      profile.hidden = !revealProfile;
      profile.setAttribute("aria-modal", revealProfile && overlay ? "true" : "false");
      profile.toggleAttribute("data-active-pane", focusedPane === "context");
      var back = profile.querySelector("[data-back-to-job]");
      if (back) back.hidden = !job || columns === 2 || !!(columns && expanded);
    }
    root.querySelectorAll("[data-pane-expand]").forEach(function(button) {
      var isExpanded = expanded === button.dataset.paneExpand;
      button.hidden = !columns;
      button.setAttribute("aria-expanded", String(isExpanded));
      button.setAttribute("aria-label", isExpanded ? "Restore panels" : button.dataset.paneExpand === "detail" ? "Expand job" : contextWanted === "tracker" ? "Expand tracker" : "Expand profile");
    });
    document.querySelectorAll("[data-panel-inert]").forEach(function(element) {
      element.removeAttribute("inert");
      element.removeAttribute("data-panel-inert");
    });
    if (overlay) {
      var node = revealJob ? job : profile;
      while (node.parentElement) {
        Array.from(node.parentElement.children).forEach(function(child) {
          if (child === node || child.tagName === "SCRIPT") return;
          child.setAttribute("inert", "");
          child.setAttribute("data-panel-inert", "");
        });
        if (node.parentElement === document.body) break;
        node = node.parentElement;
      }
    }
    document.querySelectorAll("[data-native-share]").forEach(function(button) {
      if (typeof navigator.share === "function") button.hidden = false;
    });
    var folded = columns > 0 && revealJob && revealProfile && !expanded;
    var filters = browse?.querySelector(".filters-toggle");
    if (filters) {
      if (columns) filters.checked = filtersPreference === "expanded" || !filtersPreference && !folded;
      else if (filtersPreference) filters.checked = filtersPreference === "expanded";
    }
    root.toggleAttribute("data-folded-filters", !!filters && folded);
    root.querySelectorAll("[data-results-toggle]").forEach(function(button) {
      button.setAttribute("aria-pressed", String(resultsHidden));
      button.setAttribute("aria-label", resultsHidden ? "Show results" : "Hide results");
      if (button.matches(".jobs-intro button")) button.hidden = !resultsHidden || !resultsOnly;
      if (button.closest(".profile-panel")) button.hidden = revealJob;
    });
    syncPager(job);
    syncSplits(job, profile, columns, revealJob, revealProfile);
  }
  var MIN_JOB = 480;
  var MIN_PROFILE = 420;
  var MIN_LIST = 320;
  var SPLIT = 14;
  function splitEl() { return root.querySelector(":scope > .job-split"); }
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
  function widthState(split) {
    var profile = split.classList.contains("profile-split");
    return {
      panel: profile ? contextPane() : detailPane(),
      property: profile ? "--profile-panel-width" : "--job-panel-width",
      minimum: profile ? MIN_PROFILE : MIN_JOB,
      other: profile ? detailPane() : contextPane(),
      max: profile ? 720 : 920,
    };
  }
  function maxPanelWidth(state) {
    var other = state.other && !state.other.hidden ? state.other.getBoundingClientRect().width + SPLIT : 0;
    return Math.max(state.minimum, Math.min(state.max, Math.floor(root.getBoundingClientRect().width - MIN_LIST - SPLIT - other)));
  }
  function setSize(split, width, max) {
    var state = widthState(split);
    split.setAttribute("aria-valuemin", String(state.minimum));
    split.setAttribute("aria-valuemax", String(max));
    split.setAttribute("aria-valuenow", String(width));
  }
  function clampWidth(split, px) {
    var state = widthState(split);
    var max = maxPanelWidth(state);
    var width = Math.round(Math.min(max, Math.max(state.minimum, px)));
    if (state.property === "--job-panel-width") jobWidth = width;
    else profileWidth = width;
    syncChrome();
  }
  function syncSplits(job, profile, columns, revealJob, revealProfile) {
    var split = splitEl();
    var profileSplit = profile && profile.querySelector(":scope > .profile-split");
    var side = columns && !expanded && !root.hasAttribute("data-panel-standalone");
    var list = !resultsHidden;
    if (side && revealJob && list) {
      if (!split) {
        split = newSplit("Resize job detail", "job-panel");
        root.insertBefore(split, root.querySelector(":scope > .browse"));
      }
    } else if (split) { split.remove(); split = null; }
    if (side && revealProfile && (list || revealJob)) {
      if (!profileSplit) {
        profileSplit = newSplit("Resize " + (contextWanted === "tracker" ? "tracker" : "profile") + " panel", "profile-panel-body");
        profileSplit.classList.add("profile-split");
        profile.appendChild(profileSplit);
      }
    } else if (profileSplit) { profileSplit.remove(); profileSplit = null; }

    var available = Math.floor(root.getBoundingClientRect().width) - (list ? MIN_LIST : 0);
    var profileSpace = revealProfile ? Math.min(profileWidth, Math.max(MIN_PROFILE, available - (revealJob ? MIN_JOB + SPLIT : 0) - SPLIT)) : 0;
    var jobSpace = revealJob ? Math.min(jobWidth, Math.max(MIN_JOB, available - profileSpace - (revealProfile ? SPLIT : 0) - SPLIT)) : 0;
    root.style.setProperty("--profile-panel-width", profileSpace + "px");
    root.style.setProperty("--job-panel-width", jobSpace + "px");
    if (split) setSize(split, jobSpace, maxPanelWidth(widthState(split)));
    if (profileSplit) setSize(profileSplit, profileSpace, maxPanelWidth(widthState(profileSplit)));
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
    else if (event.key === "Home") { event.preventDefault(); clampWidth(split, widthState(split).minimum); }
    else if (event.key === "End") { event.preventDefault(); clampWidth(split, maxPanelWidth(widthState(split))); }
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
  window.addEventListener("resize", syncChrome);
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
    var card = cardFor(id) || (lastFocus && root.contains(lastFocus) ? lastFocus : null);
    if (card && card.getClientRects().length) {
      restoringFocus = true;
      card.focus({ preventScroll: preventScroll });
      restoringFocus = false;
      return;
    }
    var title = root.querySelector(".jobs-intro button[data-results-toggle]:not([hidden]), .jobs-intro .page-title");
    if (!title) return;
    if (!title.matches("button")) title.setAttribute("tabindex", "-1");
    title.focus({ preventScroll: preventScroll });
  }
  function markSelected(id) {
    var selected = cardFor(id);
    document.querySelectorAll(".cards a.card").forEach(function(card) {
      if (card === selected) card.setAttribute("aria-current", "page");
      else card.removeAttribute("aria-current");
    });
  }
  function stopFlight() {
    if (!flight) return;
    flight.abort();
    flight = null;
  }
  function restoreResults() {
    if (!resultsHidden) return false;
    resultsHidden = false;
    preference("results", "expanded");
    root.removeAttribute("data-results-collapsed");
    window.scrollTo({ left: 0, top: resultsScroll, behavior: "instant" });
    return true;
  }
  function closePanel() {
    ticket += 1;
    stopFlight();
    stopWarming();
    var panel = document.getElementById("job-panel");
    var id = panel ? (panel.getAttribute("data-job-id") || "") : "";
    if (panel) panel.remove();
    if (expanded === "detail") expanded = "";
    var restored = narrow.matches || resultsHidden;
    focusedPane = contextWanted ? "context" : "detail";
    markSelected("");
    listTitle(true);
    document.title = "Browse jobs — naukri24x7";
    root.setAttribute("aria-busy", "false");
    syncReturn();
    syncChrome();
    var profile = contextPane();
    if (profile && !profile.hidden) profile.querySelector("#profile-panel-close")?.focus({ preventScroll: true });
    else if (panel || lastFocus) focusCard(id, restored);
    lastFocus = null;
  }
  function mount(html, select) {
    var parsed = new DOMParser().parseFromString(html, "text/html");
    var next = parsed.getElementById("job-panel");
    if (!next) return false;
    var current = document.getElementById("job-panel");
    var previousFocus = document.activeElement;
    var focusHeading = select || !current || current.contains(previousFocus);
    if (current) current.replaceWith(next);
    else root.insertBefore(next, root.firstChild);
    refreshAges(next);
    matching?.paintWhy(next);
    listTitle(false);
    var titled = next.getAttribute("data-document-title");
    if (titled) document.title = titled;
    root.setAttribute("aria-busy", "false");
    syncChrome();
    markSelected(next.getAttribute("data-job-id") || "");
    if (focusHeading) focusTitle(next);
    warmNeighbours(next);
    return true;
  }
  function focusTitle(panel) {
    (panel.querySelector("h1") || panel).focus({ preventScroll: true });
  }
  function retreat() {
    var panel = document.getElementById("job-panel");
    var href = resultsHref(panel);
    if (root.hasAttribute("data-panel-standalone") || !root.querySelector(":scope > .browse")) {
      location.assign(href);
      return;
    }
    if (!panel) { closePanel(); return; }
    closePanel();
    writeWorkspace(false, "");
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
    var template = document.getElementById("job-panel-shell");
    panel.append(template.content.cloneNode(true));
    panel.querySelector("[data-panel-close]").href = listHref;
    var card = cardFor(id);
    var company = card ? card.querySelector(".meta").textContent : "";
    panel.querySelector("h1").textContent = card ? card.querySelector("h2").textContent : "Job details";
    panel.querySelector(".company").textContent = company;
    panel.querySelector("[data-job-crumb]").textContent = company;
    panel.querySelector(".identity-tile").textContent = company ? company.trim().split(/\\s+/).slice(0, 2).map(function(word) { return Array.from(word)[0]; }).join("").toUpperCase() : "";
    panel.querySelector("[data-job-location]").textContent = card && card.dataset.location !== "Location not stated" ? card.dataset.location : "";
    var facts = panel.querySelector("[data-pending-facts]");
    if (card) {
      facts.textContent = card.dataset.years || "";
      var publication = card.querySelector(".publication");
      if (publication) {
        if (facts.textContent) facts.append(" · ");
        facts.append(publication.cloneNode(true));
        refreshAges(facts);
      }
    }
    placePanel(panel);
    matching?.paintWhy(panel);
    markSelected(id);
    focusTitle(panel);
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
  function stopWarming(except) {
    intents.forEach(function(timer) { clearTimeout(timer); });
    intents.clear();
    warming.forEach(function(state, href) {
      if (href === except) return;
      state.controller.abort();
      warming.delete(href);
    });
  }
  function limited(response, except) {
    if (response.status !== 429) return;
    var wait = Number(response.headers.get("retry-after"));
    pauseUntil = Math.max(pauseUntil, Date.now() + 1000 * (wait > 0 ? wait : 60));
    stopWarming(except);
  }
  function requestDetail(href, signal, speculative) {
    var headers = { "x-naukri247-panel": "1", accept: "text/html" };
    if (speculative) headers["x-naukri247-prefetch"] = "1";
    return fetch(href, { headers: headers, cache: "no-store", credentials: "same-origin", signal: signal });
  }
  root.addEventListener("click", async function(event) {
    var button = event.target.closest("[data-more-openings]");
    if (!button || button.disabled || stale) return;
    var section = button.closest(".identical-openings");
    var panel = button.closest("#job-panel");
    var id = panel.dataset.jobId;
    var status = section.querySelector("[role=status]");
    button.disabled = true;
    status.textContent = "Loading…";
    try {
      var response = await fetch("/jobs/" + encodeURIComponent(id), {
        headers: { "x-naukri247-panel": "1", "x-naukri247-opening-offset": button.dataset.moreOpenings },
        credentials: "same-origin", cache: "no-store", redirect: "error"
      });
      if (!response.ok) throw new Error();
      var doc = new DOMParser().parseFromString(await response.text(), "text/html");
      if (!button.isConnected || stale || detailPane() !== panel) return;
      var next = doc.querySelector(".identical-openings");
      if (doc.getElementById("job-panel")?.dataset.jobId !== id) throw new Error();
      // A closure or hide can move an unseen link across the offset. Restart just
      // the links from the current catalog instead of appending a page with a gap.
      if (!next || next.querySelector("h2").textContent !== section.querySelector("h2").textContent) {
        var first = await requestDetail("/jobs/" + encodeURIComponent(id), undefined, false);
        if (!first.ok || first.redirected) throw new Error();
        var fresh = new DOMParser().parseFromString(await first.text(), "text/html");
        if (!button.isConnected || stale || detailPane() !== panel) return;
        if (fresh.getElementById("job-panel")?.dataset.jobId !== id) throw new Error();
        var replacement = fresh.querySelector(".identical-openings");
        if (replacement) {
          section.replaceWith(replacement);
          replacement.querySelector("[role=status]").textContent = "Openings changed. Showing the latest list.";
          replacement.querySelector("a")?.focus();
        } else {
          section.remove();
          panel.focus();
        }
        return;
      }
      var seen = new Set(Array.from(section.querySelectorAll("li"), function(li) { return li.dataset.opening; }));
      var added = Array.from(next.querySelectorAll("li")).filter(function(li) { return !seen.has(li.dataset.opening); });
      section.querySelector("ul").append(...added);
      section.querySelector("h2").textContent = next.querySelector("h2").textContent;
      var more = next.querySelector("[data-more-openings]");
      if (more) button.dataset.moreOpenings = more.dataset.moreOpenings;
      else button.remove();
      status.textContent = "";
      refreshAges(section);
      if (added.length) added[0].querySelector("a")?.focus();
    } catch (error) {
      status.textContent = "Couldn’t load more openings. Try again.";
    } finally {
      button.disabled = false;
    }
  });
  function readyDetail(href) {
    var item = warm.get(href);
    if (!item) return null;
    if (item.until > Date.now()) return item.html;
    warm.delete(href);
    return null;
  }
  function prefetch(card) {
    if (!card || stale || !root.querySelector(":scope > .browse") || !document.getElementById("header-signout")) return;
    var href = card.getAttribute("href");
    var panel = document.getElementById("job-panel");
    if (panel && panel.getAttribute("data-job-id") === jobIdFrom(href)) return;
    var now = Date.now();
    if (now < pauseUntil || listFlight || warming.size >= 2 || warming.has(href) || readyDetail(href)) return;
    reads = reads.filter(function(time) { return time > now - 60000; });
    if (reads.length >= 8) return;
    reads.push(now);
    var controller = new AbortController();
    var promise = requestDetail(href, controller.signal, true).then(async function(response) {
      limited(response, href);
      if (response.redirected || !response.ok) return null;
      var html = await response.text();
      if (!controller.signal.aborted && !stale) {
        warm.set(href, { html: html, until: Date.now() + 60000 });
        if (warm.size > 12) warm.delete(warm.keys().next().value);
      }
      return html;
    }).catch(function() { return null; }).finally(function() {
      if (warming.get(href)?.controller === controller) warming.delete(href);
    });
    warming.set(href, { controller: controller, promise: promise });
  }
  function warmNeighbours(panel) {
    var around = nearby(panel);
    prefetch(around.prev);
    prefetch(around.next);
  }
  function queueIntent(event) {
    if (restoringFocus) return;
    var card = event.target.closest && event.target.closest(".cards a.card");
    if (!card || !root.contains(card) || card.contains(event.relatedTarget) || intents.has(card)) return;
    intents.set(card, setTimeout(function() {
      intents.delete(card);
      if (root.contains(card)) prefetch(card);
    }, 100));
  }
  function clearIntent(event) {
    var card = event.target.closest && event.target.closest(".cards a.card");
    if (!card || card.contains(event.relatedTarget) || card.matches(":hover, :focus-within")) return;
    clearTimeout(intents.get(card));
    intents.delete(card);
  }
  root.addEventListener("pointerover", queueIntent);
  root.addEventListener("focusin", queueIntent);
  root.addEventListener("pointerout", clearIntent);
  root.addEventListener("focusout", clearIntent);
  function paintOutsideResults(panel, show) {
    if (!panel) return;
    var note = panel.querySelector("[data-outside-results]");
    if (!show) { if (note) note.remove(); return; }
    if (note) return;
    note = document.createElement("div");
    note.className = "notice job-outside";
    note.setAttribute("data-outside-results", "");
    note.innerHTML = '<p role="status">This job is not in these results.</p><button class="btn tiny" type="button" data-keep-job>Keep open</button><a class="btn tiny" data-close-job>Close job</a>';
    note.querySelector("a").href = listHref;
    panel.querySelector(".job-panel-scroll")?.prepend(note);
  }
  function syncListContext(panel) {
    if (!panel) return;
    panel.querySelectorAll("[data-panel-close]").forEach(function(link) { link.href = listHref; });
    var standalone = panel.querySelector('a[aria-label="Open job in new tab"]');
    if (standalone) {
      var url = new URL(standalone.href);
      url.searchParams.set("from", listHref);
      standalone.href = url.href;
    }
    markSelected(panel.getAttribute("data-job-id"));
    syncPager(panel);
  }
  async function openJob(href, push, revealCard) {
    var id = jobIdFrom(href);
    if (!id || stale) return;
    var mine = ++ticket;
    stopFlight();
    var pending = warming.get(href);
    stopWarming(pending ? href : undefined);
    if (push) {
      focusedPane = "detail";
      if (expanded === "profile") expanded = "";
      writeWorkspace(true, id);
    }
    listTitle(false);
    syncReturn();
    if (revealCard) cardFor(id)?.scrollIntoView({ block: "nearest", inline: "nearest", behavior: "instant" });
    var cached = readyDetail(href);
    if (cached && mount(cached, push)) {
      syncListContext(document.getElementById("job-panel"));
      return;
    }
    showPending(href);
    root.setAttribute("aria-busy", "true");
    var controller = pending?.controller || new AbortController();
    // The selected read takes over an already running prefetch.
    if (pending) warming.delete(href);
    flight = controller;
    try {
      var html = pending ? await pending.promise : null;
      if (mine !== ticket) return;
      if (!html) {
        var response = await requestDetail(href, controller.signal, false);
        if (mine !== ticket) return;
        if (response.redirected) { scrub(); location.assign(response.url); return; }
        limited(response);
        if (response.status === 404) { showNotice(href, "This job isn't open any more, or the link is out of date.", false); return; }
        if (response.status === 429) { showNotice(href, "You're searching very quickly. Please wait a minute, then try again.", true); return; }
        if (!response.ok) { showProblem(href); return; }
        html = await response.text();
      }
      if (mine !== ticket) return;
      if (!mount(html)) { showProblem(href); return; }
      var panel = document.getElementById("job-panel");
      syncListContext(panel);
      paintOutsideResults(panel, !cardFor(id) && listHref !== listReturn(href));
    } catch (error) {
      if (mine === ticket && !controller.signal.aborted) showProblem(href);
    } finally {
      if (flight === controller) flight = null;
    }
  }
  function showListPending(browse) {
    var results = browse.querySelector(".results");
    results.setAttribute("aria-busy", "true");
    var pending = results.querySelector(".jobs-list-status");
    if (!pending) {
      pending = document.createElement("div");
      pending.className = "jobs-list-status";
      results.prepend(pending);
    }
    pending.innerHTML = '<p id="jobs-pending" class="job-pending" role="status">Loading jobs</p><div class="list-skeleton" aria-hidden="true"><i></i><i></i><i></i></div>';
    return pending;
  }
  async function updateResults(href, push, fromPager) {
    var browse = root.querySelector(":scope > .browse");
    if (!browse || stale) return false;
    listFlight?.abort();
    stopWarming();
    var controller = new AbortController();
    listFlight = controller;
    var mobileOpen = browse.querySelector(".filters-toggle")?.checked ?? false;
    var pending = showListPending(browse);
    try {
      var response = await fetch(href, { headers: { "x-naukri247-results": "1", accept: "text/html" }, cache: "no-store", credentials: "same-origin", signal: controller.signal });
      if (controller.signal.aborted) return false;
      if (response.redirected) { scrub(); location.assign(response.url); return false; }
      limited(response);
      if (!response.ok) throw Error(response.status === 429 ? "You’re searching very quickly. Try again in a moment." : "Jobs didn’t refresh. Try again.");
      var html = await response.text();
      if (controller.signal.aborted) return false;
      var next = new DOMParser().parseFromString(html, "text/html").getElementById("job-results");
      if (!next) throw Error("Jobs didn’t refresh. Try again.");
      if (matching && !matching.acceptSession(next)) return false;
      warm.clear();
      var panel = document.getElementById("job-panel");
      var previousFocus = document.activeElement;
      var ownsFocus = browse.contains(previousFocus);
      // Detaching even the original input ends IME composition. Leave the rail
      // connected and replace only its siblings during an active edit.
      if (ownsFocus && previousFocus.matches("#q, #ymin, #ymax")) {
        [".jobs-intro", ".filters-toggle-label", ".results"].forEach(function(selector) {
          browse.querySelector(selector).replaceWith(next.querySelector(selector));
        });
        next = browse;
        ownsFocus = false;
      } else {
        next.querySelector(".filters-toggle").checked = mobileOpen;
        browse.replaceWith(next);
      }
      refreshAges(next);
      matching?.enable(next);
      listHref = href;
      if (push) writeWorkspace(true, panel?.dataset.jobId);
      syncChrome();
      listTitle(!panel);
      syncReturn();
      syncListContext(panel);
      paintOutsideResults(panel, panel && !cardFor(panel.getAttribute("data-job-id")));
      if (ownsFocus) {
        var replacement = previousFocus.id ? document.getElementById(previousFocus.id) : null;
        if (!replacement && previousFocus.dataset.jobsView === "all") replacement = next.querySelector('[data-jobs-view="all"]');
        if (!replacement && previousFocus.matches("form.filters input")) {
          replacement = Array.from(next.querySelectorAll("form.filters input")).find(function(input) {
            return input.name === previousFocus.name && input.value === previousFocus.value;
          });
        }
        if (replacement) replacement.focus({ preventScroll: true });
        else if (fromPager) {
          var title = next.querySelector(".page-title");
          title.tabIndex = -1;
          title.focus({ preventScroll: true });
        }
      }
      if (fromPager) next.scrollIntoView({ block: "start", behavior: "instant" });
      return true;
    } catch (error) {
      if (controller.signal.aborted) return false;
      pending.textContent = "";
      var note = document.createElement("p");
      note.setAttribute("role", "status");
      note.textContent = error.message;
      pending.appendChild(note);
      var retry = document.createElement("button");
      retry.className = "btn tiny";
      retry.textContent = "Try again";
      retry.onclick = function() { updateResults(href, push, fromPager); };
      pending.appendChild(retry);
      browse.querySelector(".results").removeAttribute("aria-busy");
      return false;
    } finally {
      if (listFlight === controller) listFlight = null;
    }
  }
  function submitFilters(form) {
    var data = new FormData(form);
    var query = new URLSearchParams();
    ["q", "field", "ymin", "ymax", "unknown", "fresher", "type"].forEach(function(key) {
      var value = String(data.get(key) || "").trim();
      if (!value || ((key === "field" || key === "type") && value === "all") || (key === "unknown" && value === "1")) return;
      query.set(key, value);
    });
    var href = "/jobs" + (query.size ? "?" + query : "");
    updateResults(href, true, false);
  }
  root.addEventListener("submit", function(event) {
    if (!event.target.matches("form.filters:not(.matching-filters)")) return;
    event.preventDefault();
    clearTimeout(filterTimer);
    submitFilters(event.target);
  });
  root.addEventListener("change", function(event) {
    var input = event.target;
    if (input.matches(".filters-toggle")) {
      filtersPreference = input.checked ? "expanded" : "collapsed";
      preference("filters", filtersPreference);
    }
    if (input.form?.matches(".filters:not(.matching-filters)") && (input.type === "radio" || input.type === "checkbox")) input.form.requestSubmit();
  });
  function scheduleFilters(input, composing) {
    if (!input.matches("form.filters:not(.matching-filters) :is(#q, #ymin, #ymax)")) return;
    listFlight?.abort();
    clearTimeout(filterTimer);
    if (!composing) filterTimer = setTimeout(function() { submitFilters(input.form); }, 350);
  }
  root.addEventListener("compositionstart", function(event) { scheduleFilters(event.target, true); });
  root.addEventListener("compositionend", function(event) { scheduleFilters(event.target, false); });
  root.addEventListener("input", function(event) {
    scheduleFilters(event.target, event.isComposing);
  });
  function scrub() {
    stale = true;
    matching?.stop();
    ticket += 1;
    stopFlight();
    stopWarming();
    listFlight?.abort();
    clearTimeout(filterTimer);
    warm.clear();
    suppressed.clear();
    root.replaceChildren();
    document.title = "naukri24x7";
  }
  window.addEventListener("pagehide", scrub);
  window.addEventListener("naukri247-signout", scrub);
  if (typeof BroadcastChannel !== "undefined" && document.getElementById("header-signout")) {
    var channel = new BroadcastChannel("naukri247-account");
    channel.addEventListener("message", function() { scrub(); location.assign("/signin"); });
  }
  document.addEventListener("click", function(event) {
    var target = event.target && event.target.closest ? event.target : (event.target && event.target.parentElement);
    if (!target || !target.closest) return;
    if (event.defaultPrevented || event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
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
      if ((narrow.matches && !target.closest(".jobs-intro")) || root.hasAttribute("data-panel-standalone") || !root.querySelector(":scope > .browse")) return;
      if (!restoreResults()) {
        resultsScroll = window.scrollY;
        measureHeader();
        resultsHidden = true;
        preference("results", "collapsed");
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
    if (target.closest("[data-panel-close], [data-close-job]")) { event.preventDefault(); retreat(); return; }
    var expand = target.closest("[data-pane-expand]");
    if (expand && root.contains(expand)) { toggleExpansion(expand.dataset.paneExpand); return; }
    if (target.closest("[data-back-to-job]")) { closeContext(); return; }
    if (target.closest("[data-jobs-profile]")) {
      switchContext("profile", true, target.closest("[data-jobs-profile]"));
      return;
    }
    var step = target.closest("[data-job-step]");
    if (step && root.contains(step)) { stepJob(step.dataset.jobStep); return; }
    var keep = target.closest("[data-keep-job]");
    if (keep) { var panel = document.getElementById("job-panel"); paintOutsideResults(panel, false); focusTitle(panel); return; }
    var listLink = target.closest(".browse a");
    if (listLink && !listLink.matches(".card") && new URL(listLink.href).pathname === "/jobs") {
      event.preventDefault();
      clearTimeout(filterTimer);
      updateResults(listPath(listLink.href), true, !!listLink.closest(".pager"));
      return;
    }
    var card = target.closest("a.card");
    if (!card || !card.closest(".cards")) return;
    var href = card.getAttribute("href") || "";
    if (!/^\\/jobs\\/[A-Za-z0-9_-]{1,64}(?:\\?|$)/.test(href)) return;
    event.preventDefault();
    lastFocus = card;
    openJob(href, true);
  });
  function stepJob(direction) {
    var card = nearby(document.getElementById("job-panel"))[direction];
    if (card) openJob(card.getAttribute("href"), true, true);
  }
  document.addEventListener("keydown", function(event) {
    if (event.defaultPrevented || event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;
    var target = event.target;
    if (!target.closest("#job-panel") || target.closest("input, textarea, select, [contenteditable], .share-menu")) return;
    if (event.key !== "j" && event.key !== "k") return;
    event.preventDefault();
    stepJob(event.key === "j" ? "next" : "prev");
  });
  document.addEventListener("keydown", function(event) {
    if (event.key !== "Tab" || event.altKey || event.ctrlKey || event.metaKey || !root.hasAttribute("data-workspace-overlay") || document.querySelector("dialog[open]")) return;
    var panel = focusedPane === "context" ? contextPane() : detailPane();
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
    if (document.querySelector("dialog[open]")) return;
    var profile = contextPane();
    var job = detailPane();
    if (profile && !profile.hidden && (focusedPane === "context" || !job || job.hidden)) {
      event.preventDefault();
      closeContext();
    } else if (job && !job.hidden) {
      event.preventDefault();
      retreat();
    }
  });
  window.addEventListener("popstate", async function() {
    if (stale) return;
    clearTimeout(filterTimer);
    listFlight?.abort();
    stopWarming();
    var href = location.pathname + location.search;
    var params = new URLSearchParams(location.search);
    var wantsContext = contextFrom(params);
    var nextFocus = wantsContext && params.get("focus") !== "job" ? "context" : "detail";
    var previousExpansion = expanded;
    expanded = expansion(params);
    if (wantsContext !== contextWanted) {
      if (!switchContext(wantsContext, false)) { expanded = previousExpansion; writeWorkspace(true); return; }
    }
    contextWanted = wantsContext;
    focusedPane = nextFocus;
    var nextList = listForLocation();
    syncReturn();
    if (location.pathname === "/jobs") closePanel();
    if (nextList !== listHref) {
      matching?.showAll();
      await updateResults(nextList, false, false);
    }
    else {
      root.querySelector(".jobs-list-status:not([data-match-pending])")?.remove();
      root.querySelector(".results")?.removeAttribute("aria-busy");
    }
    syncChrome();
    if (href !== location.pathname + location.search || location.pathname === "/jobs") return;
    var panel = detailPane();
    if (!panel || panel.getAttribute("data-job-id") !== jobIdFrom(href)) openJob(href, false);
  });
  var siteHeader = document.querySelector(".header");
  if (siteHeader) new ResizeObserver(measureHeader).observe(siteHeader);
  narrow.addEventListener("change", function() {
    syncChrome();
    var panel = detailPane();
    var profile = contextPane();
    if (profile && !profile.hidden) profile.querySelector("#profile-panel-close")?.focus({ preventScroll: true });
    else if (panel && !panel.hidden && narrow.matches) panel.focus({ preventScroll: true });
  });
  var matching = ${FOR_YOU_CLIENT}(root, {
    jobHref: function(id) { return jobHref(id, listHref); },
    beforeSwitch: function() {
      listFlight?.abort();
      clearTimeout(filterTimer);
      stopWarming();
      warm.clear();
      root.querySelector(".jobs-list-status")?.remove();
      root.querySelector(".results")?.removeAttribute("aria-busy");
    },
    changed: function(settled) {
      if (settled) refreshAges(root);
      var panel = detailPane();
      syncChrome();
      listTitle(!panel);
      if (panel) {
        matching?.paintWhy(panel);
        syncListContext(panel);
        if (settled) paintOutsideResults(panel, !cardFor(panel.dataset.jobId));
      }
    },
    restoreAll: function(scoresChanged) {
      if (!scoresChanged && !refreshAllOnRestore) return;
      refreshAllOnRestore = false;
      updateResults(listHref, false, false);
    },
    leave: function(path) { scrub(); location.assign(path); }
  }, ${FOR_YOU_CONFIG}, elapsed);
  syncReturn();
  syncChrome();
  var initial = document.getElementById("job-panel");
  if (initial) {
    if (narrow.matches && !(contextWanted && focusedPane === "context")) initial.focus({ preventScroll: true });
    warmNeighbours(initial);
    if (loadList) paintOutsideResults(initial, !cardFor(initial.dataset.jobId));
  }
})();`;
