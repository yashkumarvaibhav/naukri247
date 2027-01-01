import { LOCATION_NOT_STATED } from "./labels.ts";
import { appendPublication, publicationAge, validPostingTime, publicationParts, validPublication, type Publication } from "./publication.ts";
const statuses = [
  ["saved", "Saved"], ["applied", "Applied"], ["assessment", "Assessment"],
  ["interview", "Interview"], ["offer", "Offer"], ["rejected", "Rejected"],
  ["withdrawn", "Withdrawn"], ["no_reply", "No reply"],
] as const;

const statusHints = {
  saved: "You saved this job to come back to.",
  applied: "You applied and are waiting to hear back.",
  assessment: "The company asked you to complete an assessment.",
  interview: "The company invited you to interview.",
  offer: "The company offered you the job.",
  rejected: "The company said no.",
  withdrawn: "You pulled out.",
  no_reply: "You stopped waiting; the company never answered.",
};

const earliestDate = "2000-01-01";

const fields = [
  ["appliedOn", "Applied date", "date", 0],
  ["appliedAtUrl", "Where applied (link)", "url", 2000],
  ["referralPerson", "Referral person", "text", 120],
  ["referralContact", "Referral contact", "text", 254],
  ["referralStatus", "Referral status", "select", 0],
  ["notes", "Notes", "textarea", 4000],
  ["nextStep", "Next step", "text", 240],
  ["nextStepOn", "Next step date", "date", 0],
  ["resumeVersion", "Resume version", "text", 120],
] as const;

interface Entry {
  publication?: Publication;
  id: string;
  jobId: string;
  status: string;
  title: string;
  company: string;
  location: string;
  closedOn: string | null;
  keptUntil: string | null;
  appliedOn: string | null;
  nextStep: string | null;
  nextStepOn: string | null;
  suggestNoReply: boolean;
}

type Step = { version: number; status: string; date: string };
type Detail = Entry & Record<typeof fields[number][0], string | null> & {
  version: number;
  description: string;
  jobLink: string;
  timeline: Step[];
};
type Visibility = "visible" | "hidden" | "not_interested";
type JobState = { visibility: Visibility; entry: { id: string; status: string } | null };
type JobAction = "save" | "applied" | "hide" | "not_interested" | "show";

export function groupTrackerEntries<T extends Pick<Entry, "status">>(
  entries: T[], order: ReadonlyArray<readonly [string, string]> = statuses,
) {
  const groups = order.map(([status, label]) => ({ status, label, entries: [] as T[] }));
  const byStatus = new Map(groups.map(group => [group.status, group.entries]));
  for (const entry of entries) byStatus.get(entry.status)?.push(entry);
  return groups;
}

export function trackerLink(raw: string | null): string | null {
  if (!raw) return null;
  try {
    const url = new URL(raw);
    if ((url.protocol !== "http:" && url.protocol !== "https:") || url.username || url.password) return null;
    return url.href;
  } catch {
    return null;
  }
}

export function localTrackerDate(now = new Date()): string {
  const month = String(now.getMonth() + 1).padStart(2, "0");
  const day = String(now.getDate()).padStart(2, "0");
  return now.getFullYear() + "-" + month + "-" + day;
}

export function formatTrackerDate(value: string): string {
  return new Date(value + "T00:00:00Z").toLocaleDateString("en-GB", {
    day: "numeric", month: "short", year: "numeric", timeZone: "UTC",
  });
}

function trackerClient(
  order: typeof statuses,
  hints: typeof statusHints,
  editorFields: typeof fields,
  minDate: string,
  missingLocation: string,
  group: typeof groupTrackerEntries,
  safeLink: typeof trackerLink,
  localToday: typeof localTrackerDate,
  formatDate: typeof formatTrackerDate,
  dateParts: typeof publicationParts,
  validateDate: typeof validPublication,
  appendDate: typeof appendPublication,
  validTime: typeof validPostingTime,
  elapsed: typeof publicationAge,
) {
  const workspace = document.querySelector<HTMLElement>(".jobs-shell");
  if (!workspace) return;
  const lifetime = new AbortController();
  const trackerNav = document.querySelector<HTMLAnchorElement>("#open-tracker");
  const path = "/api/tracker";
  let host: HTMLElement | null = null;
  let main: HTMLElement | null = null;
  let opener: HTMLElement | null = null;
  let resultsScroll = 0;
  let entries: Entry[] | null = null;
  let editor: Detail | null = null;
  let lastEntry: string | null = null;
  let dirty = false;
  let dateDirty = false;
  let saving = false;
  let turn = 0;
  let sessionId = "";
  let checkingSession = false;
  let lastSessionCheck = 0;
  const panels = new WeakMap<HTMLElement, { id: string; state: JobState; busy: boolean }>();
  const notice = node("div", "", "tracker-toast");
  const noticeText = node("p");
  const noticeActions = node("div", "", "tracker-actions");
  noticeText.setAttribute("role", "status");
  append(notice, noticeText, noticeActions);
  notice.hidden = true;
  append(workspace, notice);
  let undoId = "";

  function node<K extends keyof HTMLElementTagNameMap>(tag: K, text = "", className = "") {
    const element = document.createElement(tag);
    if (text) element.textContent = text;
    if (className) element.className = className;
    return element;
  }
  function append(parent: Node, ...children: (Node | string)[]) {
    for (const child of children) parent.appendChild(typeof child === "string" ? document.createTextNode(child) : child);
  }
  function button(text: string, click: () => void, className = "btn tiny") {
    const el = node("button", text, className);
    el.type = "button";
    el.addEventListener("click", click);
    return el;
  }
  function link(text: string, href: string) {
    const el = node("a", text, "btn tiny");
    el.href = href;
    return el;
  }
  function label(status: string) {
    return order.find(([key]) => key === status)?.[1] ?? status;
  }
  function date(value: string) {
    const time = node("time", formatDate(value));
    time.dateTime = value;
    return time;
  }
  function listingNote(entry: Entry) {
    // A missing companion is shared by all publication exclusions. Only
    // an actual closure marker establishes that the job closed.
    if (!entry.closedOn && entry.publication === null) {
      return node("span", "Not listed here any more. One possible reason: it was posted more than a year ago.", "meta");
    }
    if (!entry.closedOn || !entry.keptUntil) return null;
    const note = node("span", "", "tracker-closed");
    append(note, "Closed on ", date(entry.closedOn), " · kept until ", date(entry.keptUntil));
    return note;
  }
  function openerEvent(trigger: HTMLElement, pane: "tracker" | "profile", entry?: string) {
    workspace!.dispatchEvent(new CustomEvent("naukri247:open-context", { detail: { pane, trigger, entry } }));
  }
  function announce(text: string, action?: HTMLButtonElement) {
    notice.hidden = !text;
    noticeText.textContent = text;
    noticeActions.replaceChildren(...(action ? [action] : []));
  }
  function previousStep() {
    const el = button("← All applications", () => {
      if (canLeave()) void loadList(true);
    });
    if (main) main.insertBefore(el, main.firstChild);
  }
  function stage(title: string, focus = false) {
    if (!main) return null;
    const heading = node("h1", title);
    heading.tabIndex = -1;
    main.classList.remove("tracker-editing");
    main.replaceChildren(heading);
    main.scrollTop = 0;
    if (focus) heading.focus({ preventScroll: true });
    return main;
  }
  function problem(container: HTMLElement, text: string, retry?: () => void) {
    const message = node("p", text, "meta");
    message.setAttribute("role", "status");
    append(container, message);
    if (retry) append(container, button("Try again", retry));
  }
  function signedOut() {
    turn++;
    entries = null;
    editor = null;
    dirty = dateDirty = saving = false;
    const body = stage("Sign in to open your tracker", true);
    if (body) append(body, link("Sign in", "/signin?next=%2Fjobs%3Fpane%3Dtracker"));
  }
  function endSession() {
    close(false, true);
    announce("");
    entries = null;
    editor = null;
    undoId = "";
    sessionId = "";
    lifetime.abort();
    workspace!.querySelectorAll("[data-job-tracker]").forEach(element => element.remove());
  }
  type Session = { sessionId: string; csrf: string };
  let identityFlight: Promise<{ status: number; data: Session | null }> | null = null;

  async function request<T>(endpoint: string, method = "GET", payload?: unknown, csrf?: string) {
    try {
      const headers = new Headers({ accept: "application/json" });
      if (csrf) {
        headers.set("x-csrf-token", csrf);
        headers.set("content-type", "application/json");
      }
      const response = await fetch(endpoint, {
        method, headers, cache: "no-store", signal: lifetime.signal,
        body: payload === undefined ? undefined : JSON.stringify(payload),
      });
      return { status: response.status, data: response.ok ? await response.json() as T : null };
    } catch {
      return { status: 503, data: null };
    }
  }
  function readSession() {
    if (!identityFlight) {
      identityFlight = request<Session>(path + "/session").then(result => {
        if (!result.data) return result;
        if (sessionId && sessionId !== result.data.sessionId) return { status: 401, data: null };
        sessionId = result.data.sessionId;
        return result;
      }).finally(() => { identityFlight = null; });
    }
    return identityFlight;
  }
  async function checkSession() {
    if ((!host && !currentJob() && !undoId) || checkingSession || lifetime.signal.aborted
      || Date.now() - lastSessionCheck < 1500) return;
    checkingSession = true;
    lastSessionCheck = Date.now();
    try {
      const session = await readSession();
      if (authFailure(session.status) && !lifetime.signal.aborted) {
        const section = currentJob();
        if (host) signedOut();
        if (section) showJobSignIn(section);
        announce("");
        undoId = "";
      }
    } finally {
      checkingSession = false;
    }
  }
  async function api<T>(endpoint: string, method = "GET", payload?: unknown) {
    let csrf: string | undefined;
    if (!sessionId || method !== "GET") {
      const session = await readSession();
      if (!session.data) return { status: session.status, data: null };
      csrf = method === "GET" ? undefined : session.data.csrf;
    }
    return request<T>(endpoint, method, payload, csrf);
  }
  function authFailure(status: number) {
    return status === 401 || status === 403;
  }
  function canLeave() {
    if (saving) return false;
    return !(dirty || dateDirty) || window.confirm("Discard your unsaved application changes?");
  }
  function close(history: boolean, switching = false) {
    turn++;
    host?.remove();
    host = main = null;
    entries = editor = null;
    lastEntry = null;
    dirty = dateDirty = saving = false;
    const restore = opener?.isConnected ? opener : trackerNav;
    opener = null;
    if (switching) return;
    workspace!.dispatchEvent(new CustomEvent("naukri247:context-changed", { detail: { pane: "tracker", open: false, history } }));
    if (!workspace!.hasAttribute("data-visible-detail")) {
      window.scrollTo(0, resultsScroll);
      restore?.focus({ preventScroll: true });
    }
  }
  function open(trigger: HTMLElement | null, history: boolean, entry?: string) {
    if (host && entry && !canLeave()) return;
    if (!host) {
      opener = trigger;
      resultsScroll = window.scrollY;
      host = node("div", "", "profile-panel tracker-panel");
      host.id = "profile-panel";
      host.tabIndex = -1;
      host.dataset.jobsScroll = String(resultsScroll);
      host.setAttribute("role", "dialog");
      host.setAttribute("aria-label", "Application tracker");

      const bar = node("div", "", "profile-panel-bar");
      const profile = button("Profile", () => {
        if (workspace!.hasAttribute("data-panel-standalone")) {
          if (canLeave()) location.assign("/profile");
        } else openerEvent(document.querySelector<HTMLElement>("#open-profile") ?? profile, "profile");
      });
      const results = button("Results", () => {});
      results.dataset.resultsToggle = "";
      results.setAttribute("aria-controls", "job-results");
      const back = button("← Back to job", () => {});
      back.dataset.backToJob = "";
      back.hidden = true;
      const expand = button("⤢", () => {}, "btn tiny pane-icon");
      expand.dataset.paneExpand = "profile";
      expand.setAttribute("aria-label", "Expand tracker");
      const leave = button("×", () => { if (canLeave()) close(true); }, "btn tiny pane-icon");
      leave.id = "profile-panel-close";
      leave.setAttribute("aria-label", "Close");
      append(bar, node("span", "Tracker", "panel-label"), profile, results, expand, leave, back);

      main = node("section", "", "profile-app tracker-body");
      main.id = "profile-panel-body";
      append(host, bar, main);
      append(workspace!, host);
    }
    workspace!.dispatchEvent(new CustomEvent("naukri247:context-changed", { detail: { pane: "tracker", open: true, history } }));
    if (!host.hidden) host.querySelector<HTMLElement>("#profile-panel-close")?.focus({ preventScroll: true });
    if (entry) void openEntry(entry);
    else if (!main?.childElementCount) void loadList();
  }

  function renderList(focus = false) {
    const current = entries ?? [];
    editor = null;
    dirty = dateDirty = false;
    const body = stage("Application tracker", focus);
    if (!body) return;
    append(body, node("p", current.length === 1 ? "1 application" : current.length + " applications", "tracker-count meta"));
    if (!current.length) {
      const empty = node("section", "", "tracker-empty");
      append(empty, node("h2", "Start with a job"), node("p", "Save a role to revisit it, or choose Applied on a job to track your progress."));
      append(empty, button("Browse jobs", () => close(true), "btn primary"));
      append(body, empty);
      return;
    }
    const board = node("div", "", "tracker-board");
    for (const lane of group(current, order)) {
      const section = node("section", "", "tracker-lane");
      const heading = node("h2", lane.label);
      heading.id = "tracker-lane-" + lane.status;
      const count = node("span", String(lane.entries.length), "tracker-lane-count");
      count.setAttribute("aria-hidden", "true");
      append(heading, " ", count);
      section.setAttribute("aria-labelledby", heading.id);
      append(section, heading);
      if (!lane.entries.length) {
        section.classList.add("tracker-lane-empty");
        append(section, node("p", "No applications", "meta"));
      } else {
        const list = node("ul", "", "tracker-cards");
        for (const entry of lane.entries) {
          const item = node("li");
          const edit = button(entry.title, () => void openEntry(entry.id), "tracker-card");
          edit.dataset.trackerEntry = entry.id;
          append(edit, node("span", [entry.company, entry.location].filter(Boolean).join(" · "), "meta"));
          const publication = node("span", "", "meta");
          appendDate(publication, dateParts(entry, validateDate, validTime, elapsed));
          append(edit, publication);
          if (entry.nextStep) {
            const next = node("span", entry.nextStep, "tracker-next");
            if (entry.nextStepOn) append(next, " · ", date(entry.nextStepOn));
            append(edit, next);
          }
          const expiry = listingNote(entry);
          if (expiry) append(edit, expiry);
          append(item, edit);
          append(list, item);
        }
        append(section, list);
      }
      append(board, section);
    }
    append(body, board);
    if (focus && lastEntry) {
      Array.from(body.querySelectorAll<HTMLButtonElement>("[data-tracker-entry]"))
        .find(el => el.dataset.trackerEntry === lastEntry)?.focus({ preventScroll: true });
    }
  }

  async function loadList(focus = false) {
    const request = ++turn;
    const body = stage("Application tracker", focus);
    if (!body) return;
    editor = null;
    dirty = dateDirty = false;
    problem(body, "Loading your applications…");
    body.setAttribute("aria-busy", "true");
    const result = await api<Entry[]>(path);
    if (request !== turn) return;
    body.removeAttribute("aria-busy");
    if (authFailure(result.status)) return signedOut();
    if (result.data) {
      entries = result.data;
      renderList(focus);
    } else {
      if (entries) renderList(focus);
      else stage("Application tracker", focus);
      problem(body, "Your tracker is taking a break. Try again in a moment.", () => void loadList(true));
    }
  }

  async function openEntry(id: string) {
    const request = ++turn;
    const body = stage("Application details", true);
    if (!body) return;
    editor = null;
    dirty = dateDirty = false;
    lastEntry = id;
    previousStep();
    problem(body, "Loading your application…");
    body.setAttribute("aria-busy", "true");
    const result = await api<Detail>(path + "/" + id);
    if (request !== turn) return;
    body.removeAttribute("aria-busy");
    if (authFailure(result.status)) return signedOut();
    if (!result.data) {
      stage("Application details", true);
      previousStep();
      if (result.status === 404) problem(body, "This application is no longer available.");
      else problem(body, "Your application is taking a break.", () => void openEntry(id));
      return;
    }
    editor = result.data;
    renderEditor(true);
  }

  function select(options: ReadonlyArray<readonly [string, string]>) {
    const input = node("select");
    for (const [key, text] of options) {
      const option = node("option", text);
      option.value = key;
      append(input, option);
    }
    return input;
  }

  function renderEditor(focus = false) {
    if (!editor) return;
    let entry = editor;
    const body = stage(entry.title, focus);
    if (!body) return;
    body.classList.add("tracker-editing");
    previousStep();
    append(body, node("p", [entry.company, entry.location || missingLocation].filter(Boolean).join(" · "), "tracker-company meta"));
    const publication = node("p", "", "meta");
    appendDate(publication, dateParts(entry, validateDate, validTime, elapsed));
    append(body, publication);
    const expiry = listingNote(entry);
    if (expiry) append(body, expiry);
    const source = safeLink(entry.jobLink);
    if (source) {
      const posting = link("Original posting ↗", source);
      posting.target = "_blank";
      posting.rel = "noopener noreferrer";
      append(body, posting);
    }
    if (entry.description) {
      const description = node("details", "", "tracker-snapshot");
      append(description, node("summary", "Job description"), node("p", entry.description, "meta"));
      append(body, description);
    }

    const nudge = node("section", "", "tracker-nudge");
    const nudgeFeedback = node("p", "", "meta tracker-feedback");
    nudgeFeedback.setAttribute("role", "status");
    const nudgeRetry = node("div", "", "tracker-actions");
    append(body, nudge, nudgeFeedback, nudgeRetry);
    const layout = node("div", "", "tracker-editor");
    const form = node("form", "", "tracker-fields");
    form.setAttribute("aria-label", "Edit application");
    const status = select(order);
    status.name = "status";
    status.value = entry.status;
    const statusLabel = node("label", "Status", "tracker-field");
    const hint = node("p", "", "meta tracker-status-hint");
    hint.id = "tracker-status-hint";
    status.setAttribute("aria-describedby", hint.id);
    append(statusLabel, status);
    const statusField = node("div", "", "tracker-status");
    append(statusField, statusLabel, hint);
    append(form, statusField);

    const statusDate = node("input");
    statusDate.type = "date";
    statusDate.name = "statusOn";
    statusDate.min = minDate;
    statusDate.required = true;
    const statusDateTitle = node("span");
    const statusDateField = node("label", "", "tracker-field");
    append(statusDateField, statusDateTitle, statusDate);
    append(form, statusDateField);

    const appliedDate = node("input");
    const appliedField = node("label", "Applied date", "tracker-field");
    appliedDate.type = "date";
    appliedDate.name = "appliedOn";
    appliedDate.value = entry.appliedOn ?? "";
    append(appliedField, appliedDate);
    append(form, appliedField);

    function boundAppliedDate(preserveExisting = false) {
      const today = localToday();
      const legacyDate = preserveExisting && appliedDate.value &&
        (appliedDate.value < minDate || appliedDate.value > today);
      appliedDate.min = legacyDate ? "" : minDate;
      appliedDate.max = legacyDate ? "" : today;
    }
    boundAppliedDate(true);
    appliedDate.addEventListener("input", () => boundAppliedDate());

    function showStatusFields() {
      hint.textContent = hints[status.value as keyof typeof hints] ?? "";
      const changed = status.value !== entry.status;
      statusDateField.hidden = statusDate.disabled = !changed;
      statusDateTitle.textContent = changed ? label(status.value) + " date" : "";
      statusDate.value = statusDate.max = localToday();
      // When switching to Applied, the new step uses the single visible Applied date control.
      appliedField.hidden = appliedDate.disabled = changed && status.value === "applied";
    }
    status.addEventListener("change", showStatusFields);
    showStatusFields();

    for (const [name, title, type, limit] of editorFields) {
      if (name === "appliedOn") continue;
      const field = node("label", title, "tracker-field");
      const input = type === "select" ? select([["", "No referral status"], ["asked", "Asked"], ["referred", "Referred"], ["declined", "Declined"]])
        : type === "textarea" ? node("textarea") : node("input");
      if (input instanceof HTMLInputElement) input.type = type;
      if (limit && (input instanceof HTMLInputElement || input instanceof HTMLTextAreaElement)) input.maxLength = limit;
      if (input instanceof HTMLTextAreaElement) input.rows = 4;
      input.name = name;
      input.value = entry[name] ?? "";
      append(field, input);
      append(form, field);
    }
    form.addEventListener("input", () => { dirty = true; });
    const tools = node("div", "", "tracker-actions tracker-form-actions");
    const save = node("button", "Save changes", "btn primary");
    save.type = "submit";
    const remove = button("Remove application", () => {
      if (!saving && !editing && window.confirm("Remove this application and its status history?")) void change("DELETE");
    });
    append(tools, save, remove);
    const feedback = node("p", "", "meta tracker-feedback");
    feedback.setAttribute("role", "status");
    const retryTools = node("div", "", "tracker-actions");
    append(form, tools, feedback, retryTools);

    const timeline = node("section", "", "tracker-timeline");
    const title = node("h2", "Status timeline");
    title.tabIndex = -1;
    const history = node("ol");
    append(timeline, title, history);
    append(layout, timeline, form);
    append(body, layout);
    let editing: Step | null = null;
    const timeZone = Intl.DateTimeFormat().resolvedOptions().timeZone;

    function paintNudge() {
      nudge.hidden = !entry.suggestNoReply;
      nudge.replaceChildren();
      if (!entry.suggestNoReply) return;
      const options = node("div", "", "tracker-actions");
      const mark = button("Mark No reply", () => void respondToNudge(true));
      const wait = button("Still waiting", () => void respondToNudge(false));
      mark.disabled = wait.disabled = editing !== null;
      append(options, mark, wait);
      append(nudge, node("p", "No answer for 30 days — mark as No reply?"), options);
    }

    function paintTimeline(focusVersion?: number) {
      history.replaceChildren();
      for (const item of entry.timeline) {
        const step = node("li");
        const edit = button("Edit date", () => openCorrection(step, edit, item));
        edit.setAttribute("aria-label", "Edit " + label(item.status) + " date, " + formatDate(item.date));
        edit.disabled = editing !== null;
        const actions = node("span", "", "tracker-step-actions");
        append(actions, date(item.date), edit);
        append(step, node("strong", label(item.status)), actions);
        append(history, step);
        if (focusVersion === item.version) edit.focus();
      }
    }

    function openCorrection(step: HTMLLIElement, edit: HTMLButtonElement, item: Step) {
      if (saving || editing) return;
      editing = item;
      save.disabled = remove.disabled = true;
      for (const trigger of Array.from(history.querySelectorAll("button"))) trigger.disabled = true;
      paintNudge();
      edit.hidden = true;

      const correction = node("form", "", "tracker-date-edit");
      correction.noValidate = true;
      const field = node("label", label(item.status) + " date", "tracker-field");
      const input = node("input");
      input.type = "date";
      input.required = true;
      input.min = minDate;
      input.max = localToday();
      input.value = item.date;
      input.setAttribute("aria-describedby", "tracker-date-feedback");
      input.addEventListener("input", () => {
        dateDirty = input.value !== item.date || input.validity.badInput;
        input.removeAttribute("aria-invalid");
        timelineFeedback.textContent = "";
        retry.replaceChildren();
      });
      append(field, input);
      const actions = node("div", "", "tracker-actions");
      const confirm = node("button", "Save date", "btn tiny primary");
      confirm.type = "submit";
      const cancel = button("Cancel", () => finishCorrection(item));
      append(actions, confirm, cancel);
      const timelineFeedback = node("p", "", "meta tracker-feedback");
      timelineFeedback.id = "tracker-date-feedback";
      timelineFeedback.setAttribute("role", "status");
      const retry = node("div", "", "tracker-actions");
      append(correction, field, actions, timelineFeedback, retry);
      append(step, correction);
      input.focus();

      async function correct() {
        input.max = localToday();
        if (!input.validity.valid) {
          input.setAttribute("aria-invalid", "true");
          timelineFeedback.textContent = "Enter a date from 1 Jan 2000 through today.";
          input.focus();
          return;
        }
        const saved = await mutate("/timeline/" + item.version, "PUT", {
          statusOn: input.value, timeZone, version: entry.version,
        }, timelineFeedback, retry, correct, "Saving date…", "The date couldn’t be saved. Try again.");
        if (!saved) return;
        entry = editor = saved;
        if (item.status === "applied") {
          appliedDate.value = saved.appliedOn ?? "";
          boundAppliedDate(true);
        }
        finishCorrection(item);
        nudgeFeedback.textContent = "Date saved.";
      }
      correction.addEventListener("submit", event => { event.preventDefault(); void correct(); });
    }

    function finishCorrection(item: Step) {
      editing = null;
      dateDirty = save.disabled = remove.disabled = false;
      paintNudge();
      paintTimeline(item.version);
    }

    async function respondToNudge(mark: boolean) {
      if (editing) return;
      const payload = mark ? {
        ...Object.fromEntries(editorFields.map(([key]) => [key, entry[key]])),
        status: "no_reply", statusOn: localToday(), timeZone, version: entry.version,
      } : { version: entry.version };
      const saved = await mutate(mark ? "" : "/no-reply-dismissal", "PUT", payload,
        nudgeFeedback, nudgeRetry, () => void respondToNudge(mark), "Saving…", "That change couldn’t be saved. Try again.");
      if (!saved) return;
      const statusWasUnchanged = status.value === entry.status;
      entry = editor = saved;
      if (statusWasUnchanged) status.value = entry.status;
      if (statusWasUnchanged || status.value === entry.status) showStatusFields();
      paintNudge();
      paintTimeline();
      nudgeFeedback.textContent = mark ? "Marked as No reply." : "Still waiting.";
      if (mark) {
        title.focus();
        void refreshJob();
      } else status.focus();
    }

    paintNudge();
    paintTimeline();
    form.addEventListener("submit", event => { event.preventDefault(); void change("PUT"); });

    async function mutate(
      suffix: string, method: "PUT" | "DELETE", payload: unknown,
      message: HTMLElement, retryArea: HTMLElement, retry: () => void, busyText: string, errorText: string,
    ) {
      if (saving) return null;
      saving = true;
      const focused = document.activeElement;
      const enabled = Array.from(body!.querySelectorAll(
        "input:enabled, button:enabled, select:enabled, textarea:enabled",
      ));
      for (const control of enabled) control.setAttribute("disabled", "");
      retryArea.replaceChildren();
      message.textContent = busyText;
      const request = turn;
      const result = await api<Detail>(path + "/" + entry.id + suffix, method, payload);
      if (request !== turn) return null;
      for (const control of enabled) control.removeAttribute("disabled");
      saving = false;
      if (authFailure(result.status)) {
        signedOut();
        return null;
      }
      if (!result.data) {
        message.textContent = result.status === 409
          ? "This entry changed in another tab. Reload it before saving again."
          : result.status === 404 ? "This application or step is no longer available." : errorText;
        if (result.status === 409) append(retryArea, button("Reload entry", () => {
          if (canLeave()) void openEntry(entry.id);
        }));
        else if (result.status !== 404) append(retryArea, button("Try again", retry));
        if (focused instanceof HTMLElement && focused.isConnected) focused.focus();
      } else entries = null;
      return result.data;
    }

    async function change(method: "PUT" | "DELETE") {
      if (saving || editing) return;
      const data = Object.fromEntries(new FormData(form)) as Record<string, string>;
      if (method === "PUT" && data.appliedAtUrl && !safeLink(data.appliedAtUrl.trim())) {
        feedback.textContent = "Use an HTTP or HTTPS link for where you applied.";
        form.querySelector<HTMLElement>('[name="appliedAtUrl"]')?.focus();
        return;
      }
      if (data.appliedOn === (entry.appliedOn ?? "")) delete data.appliedOn;
      const result = await mutate("", method, method === "PUT" ? { ...data, timeZone, version: entry.version } : {},
        feedback, retryTools, () => void change(method),
        method === "PUT" ? "Saving changes…" : "Removing application…",
        method === "PUT" ? "Changes couldn’t be saved. Your draft is still here." : "The application couldn’t be removed. Try again.");
      if (!result) return;
      dirty = false;
      if (method === "DELETE") {
        void loadList(true);
        announce("Application removed.");
      } else {
        editor = result;
        renderEditor();
        const confirmation = main?.querySelector<HTMLElement>(".tracker-fields .tracker-feedback");
        if (confirmation) confirmation.textContent = "Changes saved.";
        main?.querySelector<HTMLElement>('.tracker-form-actions button[type="submit"]')?.focus();
      }
      void refreshJob();
    }
  }

  function paintJob(section: HTMLElement, item: { id: string; state: JobState; busy: boolean }, note = "", retry?: () => void) {
    if (!section.isConnected || lifetime.signal.aborted) return;
    const { state, busy } = item;
    const status = section.querySelector<HTMLElement>("[data-track-status]")!;
    const extra = section.querySelector<HTMLElement>("[data-track-extra]")!;
    for (const action of Array.from(section.querySelectorAll<HTMLButtonElement>("[data-track-action]"))) {
      action.disabled = busy;
      const key = action.dataset.trackAction;
      if (key === "save") action.setAttribute("aria-pressed", String(!!state.entry));
      if (key === "hide") action.setAttribute("aria-pressed", String(state.visibility === "hidden"));
      if (key === "not_interested") action.setAttribute("aria-pressed", String(state.visibility === "not_interested"));
    }
    status.textContent = note || (state.visibility !== "visible" ? visibilityText(state.visibility)
      : state.entry ? label(state.entry.status) + " in your tracker." : "");
    const existing = extra.querySelector<HTMLElement>(":focus");
    const focusText = existing?.textContent;
    extra.replaceChildren();
    if (state.visibility !== "visible" && !busy) append(extra, button("Undo", () => void act(item.id, "show", section)));
    if (state.entry && !busy) append(extra, button("Open tracker entry", () => openerEvent(
      document.activeElement as HTMLElement, "tracker", state.entry!.id,
    )));
    if (retry) append(extra, button("Try again", retry));
    if (focusText) Array.from(extra.querySelectorAll("button")).find(el => el.textContent === focusText)?.focus();
  }
  function visibilityText(visibility: Visibility) {
    return visibility === "hidden" ? "Job hidden from your results." : "Marked not interested.";
  }
  function visibility(id: string, hidden: boolean, committed = false) {
    workspace!.dispatchEvent(new CustomEvent("naukri247:job-visibility", { detail: { id, hidden, committed } }));
  }
  function currentJob(id?: string) {
    const section = workspace!.querySelector<HTMLElement>("[data-job-tracker]");
    return section && (!id || panels.get(section)?.id === id) ? section : null;
  }
  function showJobSignIn(section: HTMLElement) {
    const item = panels.get(section);
    if (item) {
      item.state = { visibility: "visible", entry: null };
      visibility(item.id, false);
      paintJob(section, item, "Sign in to save or track this job.");
      section.querySelectorAll<HTMLButtonElement>("[data-track-action]").forEach(button => { button.disabled = true; });
    }
    const actions = section.querySelector("[data-track-extra]");
    if (actions) append(actions, link("Sign in", "/signin?next=" + encodeURIComponent(location.pathname + location.search)));
  }
  async function refreshJob() {
    const section = currentJob();
    const item = section ? panels.get(section) : null;
    if (!section || !item || item.busy) return;
    const prior = item.state;
    const result = await api<JobState>(path + "/jobs/" + item.id);
    if (item.busy || item.state !== prior || !section.isConnected || lifetime.signal.aborted) return;
    if (authFailure(result.status)) {
      showJobSignIn(section);
    } else if (result.data) {
      item.state = result.data;
      visibility(item.id, item.state.visibility !== "visible");
      paintJob(section, item);
    } else {
      paintJob(section, item, "Job actions are temporarily unavailable.", () => void refreshJob());
    }
  }
  async function act(id: string, action: JobAction, section: HTMLElement | null = currentJob(id)) {
    const item = (section && panels.get(section)) ?? { id, state: { visibility: "hidden", entry: null } as JobState, busy: false };
    if (item.busy || lifetime.signal.aborted) return;
    const prior = item.state;
    const suppression = action === "hide" || action === "not_interested" || action === "show";
    const next = action === "hide" ? "hidden" : action === "show" ? "visible" : "not_interested";
    const trigger = document.activeElement as HTMLElement;
    item.busy = true;
    if (suppression) visibility(id, next !== "visible");
    if (section) paintJob(section, item, "Updating…");
    const payload = action === "save" || action === "applied"
      ? { action, statusOn: localToday(), timeZone: Intl.DateTimeFormat().resolvedOptions().timeZone }
      : { action };
    const result = await api<JobState>(path + "/jobs/" + id, "PUT", payload);
    item.busy = false;
    if (lifetime.signal.aborted || item.state !== prior) {
      if (section?.isConnected && !lifetime.signal.aborted) showJobSignIn(section);
      return;
    }
    if (!result.data) {
      if (suppression) visibility(id, prior.visibility !== "visible");
      const retry = () => { void act(id, action, currentJob(id)); };
      const failure = authFailure(result.status) ? "Sign in to save or track this job." : "That change couldn’t be saved.";
      if (section?.isConnected) {
        if (authFailure(result.status)) showJobSignIn(section);
        else paintJob(section, item, failure, retry);
      } else announce(failure, button("Try again", retry));
      if (trigger.isConnected) trigger.focus({ preventScroll: true });
      return;
    }
    item.state = result.data;
    if (suppression) {
      visibility(id, item.state.visibility !== "visible", true);
      if (item.state.visibility === "visible") {
        if (undoId === id) undoId = "";
        announce("Job restored to your results.");
      } else {
        undoId = id;
        announce(visibilityText(item.state.visibility), button("Undo", () => void act(id, "show")));
      }
    }
    const active = section?.isConnected && currentJob(id) === section;
    if (active && section) {
      // A direct link may save a sibling other than the current card. Refresh the
      // same account-scoped results without changing the open detail or its URL.
      if (!suppression && !prior.entry && item.state.entry &&
          section.closest("#job-panel")?.querySelector(".identical-openings") &&
          !workspace?.querySelector('.cards .card[aria-current="page"]')?.getAttribute("href")?.startsWith("/jobs/" + id + "?")) {
        visibility(id, item.state.visibility !== "visible", true);
      }
      paintJob(section, item, action === "show" ? "Job restored to your results." : "");
      if (action === "applied" && item.state.entry) openerEvent(trigger, "tracker", item.state.entry.id);
      else if (action === "hide" || action === "not_interested") section.querySelector<HTMLButtonElement>("[data-track-extra] button")?.focus();
      else if (trigger.isConnected) trigger.focus({ preventScroll: true });
      else if (action === "show") section.querySelector<HTMLButtonElement>('[data-track-action="hide"]')?.focus();
    }
    if (action === "save" && host && !lastEntry) void loadList();
  }

  function mountJob() {
    const section = currentJob();
    if (!section || panels.has(section)) return;
    const id = section.closest<HTMLElement>("#job-panel")?.dataset.jobId ?? "";
    if (!/^[1-9][0-9]{0,17}$/.test(id)) {
      section.hidden = true;
      return;
    }
    panels.set(section, { id, state: { visibility: "visible", entry: null }, busy: false });
    void refreshJob();
  }
  const observer = new MutationObserver(mountJob);
  observer.observe(workspace, { childList: true, subtree: true });
  mountJob();
  workspace.addEventListener("click", event => {
    if (!(event.target instanceof Element)) return;
    const action = event.target.closest<HTMLButtonElement>("[data-track-action]");
    const section = action?.closest<HTMLElement>("[data-job-tracker]");
    if (!section || !action) return;
    const item = panels.get(section);
    if (item) void act(item.id, action.dataset.trackAction as JobAction, section);
  });
  trackerNav?.addEventListener("click", event => {
    if (event.button || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey || event.defaultPrevented) return;
    event.preventDefault();
    openerEvent(trackerNav, "tracker");
  });
  workspace.addEventListener("naukri247:tracker-request", event => {
    const action = (event as CustomEvent<{ open: boolean; history: boolean; switching?: boolean; trigger?: HTMLElement; entry?: string }>).detail;
    if (action.open) open(action.trigger ?? trackerNav, action.history, action.entry);
    else if (canLeave()) close(action.history, action.switching);
    else event.preventDefault();
  });
  if (new URLSearchParams(location.search).get("pane") === "tracker") open(trackerNav, false);
  window.addEventListener("focus", () => void checkSession());
  document.addEventListener("visibilitychange", () => {
    if (document.visibilityState === "visible") void checkSession();
  });
  window.addEventListener("naukri247-signout", endSession);
  window.addEventListener("pagehide", () => { observer.disconnect(); endSession(); });
}

export const TRACKER_SCRIPT = `(${trackerClient.toString()})(${JSON.stringify(statuses)},${JSON.stringify(statusHints)},${JSON.stringify(fields)},${JSON.stringify(earliestDate)},${JSON.stringify(LOCATION_NOT_STATED)},${groupTrackerEntries.toString()},${trackerLink.toString()},${localTrackerDate.toString()},${formatTrackerDate.toString()},${publicationParts.toString()},${validPublication.toString()},${appendPublication.toString()},${validPostingTime.toString()},${publicationAge.toString()});`;
