const PREFIX = "/api/search";
const LIMIT = 5;

function select(label: string, name: string, options: [string, string][]): string {
  return `<label>${label}<select name="${name}" data-filter="${name}">${options.map(([value, text]) => `<option value="${value}">${text}</option>`).join("")}</select></label>`;
}
function choices(label: string, name: string, options: [string, string][] = []): string {
  return `<fieldset><legend>${label}</legend><div class="matching-choices" data-choices="${name}">${options.map(([value, text]) => `<label class="check"><input type="checkbox" name="${name}" value="${value}" data-filter="${name}">${text}</label>`).join("")}</div></fieldset>`;
}
function check(label: string, name: string): string {
  return `<label class="check"><input name="${name}" type="checkbox" data-filter="${name}">${label}</label>`;
}
function lines(label: string, name: string): string {
  return `<label>${label}<textarea name="${name}" data-filter="${name}" rows="2" maxlength="6440" aria-describedby="match-lines-hint"></textarea></label>`;
}

const SEARCH_FILTERS = `
  <form class="filters matching-filters" method="post" action="/api/matching/jobs" autocomplete="off" hidden>
    ${select("Posted within", "postedWithinDays", [["", "Any time"], ["1", "1 day"], ["3", "3 days"], ["7", "7 days"], ["30", "30 days"]])}
    ${lines("Locations", "locations")}
    <p class="meta" id="match-lines-hint">Enter one item per line.</p>
    ${check("Include remote jobs open to India", "remoteIndia")}
    <details class="matching-more-filters">
      <summary>More filters</summary>
      ${select("Field", "field", [["", "All fields"], ["software_it", "Software &amp; IT"], ["hardware_electronics", "Chips &amp; Electronics"]])}
      ${choices("Target roles", "roles")}
      ${choices("Job types", "jobTypes", [["full_time", "Full-time"], ["internship", "Internship"], ["contract", "Contract"], ["part_time", "Part-time"], ["apprenticeship", "Apprenticeship"]])}
      ${choices("Work modes", "workModes", [["remote", "Remote"], ["hybrid", "Hybrid"], ["onsite", "On-site"]])}
      <fieldset><legend>Experience in years</legend>
        <div class="matching-years"><label>Min<input name="experienceMin" data-filter="experience" type="number" min="0" max="60"></label>
        <label>Max<input name="experienceMax" data-filter="experience" type="number" min="0" max="60"></label></div>
        ${check("Use estimated experience in filters", "useEstimatedExperience")}
        <p class="meta">Use labelled Naukri24x7 estimates when the employer gives no years.</p>
        ${check("Hide jobs with unknown experience", "hideUnknownExperience")}
      </fieldset>
      ${select("Experience level", "fresherLevel", [["", "Any"], ["fresher", "Freshers · 0 yrs"], ["early_career", "Early career · ≤1 yr"]])}
      ${check("Open to relocation", "relocate")}
      ${check("Hide jobs without a location", "hideUnknownLocation")}
      ${lines("Must-have skills", "mustHaveSkills")}
      ${check("Match my profile’s qualifications", "educationEligibility")}
      ${lines("Only these companies", "includeCompanies")}
      ${lines("Exclude these companies", "excludeCompanies")}
      <label>Minimum salary (INR/year)<input type="number" name="minimumSalaryInr" data-filter="minimumSalaryInr" min="0" max="1000000000"></label>
      ${check("Hide jobs without salary", "hideUnstatedSalary")}
      <label>Minimum match (%)<input type="number" name="minimumMatchPercent" data-filter="minimumMatchPercent" min="0" max="100"></label>
      ${check("Show matches below 40%", "showMore")}
    </details>
    <div class="matching-filter-actions">
      <button type="submit" class="btn primary tiny">Apply filters</button>
      <button type="button" class="btn tiny" data-search-back>Back to your search</button>
    </div>
  </form>`;

export const SEARCH_CONTROLS = `
  <div class="search-controls" hidden>
    <div class="search-toolbar">
      <div class="search-sort" role="group" aria-label="Sort matches">
        <button type="button" class="btn tiny" data-match-sort="best_match" aria-pressed="true">Best match</button>
        <button type="button" class="btn tiny" data-match-sort="newest" aria-pressed="false">Newest</button>
      </div>
      <button type="button" class="btn tiny" data-search-toggle aria-expanded="false" aria-controls="matching-editor">Edit search</button>
    </div>
    <div class="search-chips" role="group" aria-label="Active search filters" data-search-chips hidden></div>
    <div class="search-actions">
      <p class="meta" data-search-experience role="status"></p>
      <button type="button" class="btn tiny" data-search-profile-years hidden>Use profile years</button>
    </div>
    <p class="meta" data-search-any hidden>Showing any role, place and work mode. Choose yours in Edit search.</p>
    <section class="matching-summary" id="matching-editor" aria-labelledby="matching-summary-title" hidden>
      <h2 id="matching-summary-title">Your search</h2>
      <div class="search-overview">
        <details class="search-picker" data-search-picker>
          <summary><span>Saved searches</span><strong data-search-active>Default search</strong></summary>
          <div class="search-picker-content">
            <ul class="search-picker-list" data-search-options></ul>
            <div class="search-actions">
              <button type="button" class="btn tiny" data-search-command="new">Save as a new search</button>
              <button type="button" class="btn tiny" data-search-command="save" hidden>Save changes</button>
              <button type="button" class="btn tiny" data-search-command="rename" hidden>Rename search</button>
              <button type="button" class="btn tiny" data-search-command="delete" hidden>Delete search</button>
            </div>
            <p class="meta" data-search-limit hidden>You have 5 saved searches. Delete one to save another.</p>
          </div>
        </details>
        <p>We'll show you jobs that …</p>
        <ul class="search-lines" data-search-lines></ul>
        <div class="search-actions">
          <button type="button" class="btn tiny" data-search-edit-filters>Edit filters</button>
          <button type="button" class="btn tiny" data-search-command="default">Save as my default</button>
          <button type="button" class="btn tiny" data-search-command="reset">Reset to my profile</button>
        </div>
      </div>
      ${SEARCH_FILTERS}
      <p class="meta search-status" data-search-status role="status"></p>
      <button type="button" class="btn tiny" data-search-command="reload" hidden>Reload saved searches</button>
    </section>
  </div>
  <dialog class="search-dialog" aria-labelledby="search-dialog-title">
    <form method="dialog" autocomplete="off" data-search-dialog-form>
      <h2 id="search-dialog-title"></h2>
      <p data-search-dialog-copy></p>
      <label data-search-name-field hidden>Search name <input type="text" name="searchName" maxlength="60"></label>
      <p class="meta search-status" data-search-dialog-status role="status"></p>
      <div class="search-actions">
        <button type="button" class="btn tiny" data-search-dialog-cancel>Cancel</button>
        <button type="submit" class="btn primary tiny" data-search-dialog-submit></button>
      </div>
    </form>
  </dialog>`;

export type Filters = Record<string, string | number | boolean | string[] | null>;
interface SavedSearch { id: string; name: string | null; version: number; filters: Filters }
interface Library {
  profileFilters: Filters;
  profileExperienceYears: number;
  defaultSearch: SavedSearch | null;
  saved: SavedSearch[];
  roles: { id: string; name: string }[];
}
interface SearchWorkspace {
  request: (route: string, method: string, signal: AbortSignal, body?: object) => Promise<Response | null>;
  changed: () => void;
  defaultChanged: () => void;
  years: (min: number | null, max: number | null, unit: "year") => string;
  fail: (response: Response, code: string) => boolean;
}

/** Mount search controls on a single ranked view. All drafts and labels live in its DOM or memory. */
function searchPreferencesClient(browse: HTMLElement, workspace: SearchWorkspace, prefix: string, limit: number) {
  const get = <T extends HTMLElement = HTMLElement>(selector: string) => browse.querySelector<T>(selector)!;
  const form = get<HTMLFormElement>(".matching-filters");
  const editor = get("#matching-editor");
  const overview = get(".search-overview");
  const toggle = get<HTMLButtonElement>("[data-search-toggle]");
  const editAll = get<HTMLButtonElement>("[data-search-edit-filters]");
  const useProfileYears = get<HTMLButtonElement>("[data-search-profile-years]");
  const sortButtons = browse.querySelectorAll<HTMLButtonElement>("[data-match-sort]");
  const picker = get<HTMLDetailsElement>("[data-search-picker]");
  const dialog = get<HTMLDialogElement>(".search-dialog");
  const nameInput = get<HTMLInputElement>('[name="searchName"]');
  const status = get("[data-search-status]");
  const dialogStatus = get("[data-search-dialog-status]");
  const reload = get<HTMLButtonElement>('[data-search-command="reload"]');
  const cancel = get<HTMLButtonElement>("[data-search-dialog-cancel]");
  const submit = get<HTMLButtonElement>("[data-search-dialog-submit]");
  const choices = ["roles", "jobTypes", "workModes"];
  const lines = ["locations", "mustHaveSkills", "includeCompanies", "excludeCompanies"];
  const yearKeys = ["experienceMin", "experienceMax"];
  const number = [...yearKeys, "postedWithinDays", "minimumSalaryInr", "minimumMatchPercent"];
  const flags = ["remoteIndia", "hideUnknownExperience", "useEstimatedExperience", "relocate", "hideUnknownLocation", "educationEligibility", "hideUnstatedSalary", "showMore"];
  const keys = ["field", "fresherLevel", ...choices, ...lines, ...number, ...flags];
  const locationAcronyms = new Set(["apac", "asean", "emea", "eu", "latam", "mena", "mmr", "ncr", "nct", "uae", "uk", "us", "usa"]);
  let library: Library | null = null;
  let activeId = "";
  let filters: Filters = {};
  let staleProfile = true;
  let conflicted = false;
  let writing: AbortController | null = null;
  let dialogAction: (() => void) | null = null;
  let retryTimer = 0;
  let retryAt = 0;

  function node<K extends keyof HTMLElementTagNameMap>(tag: K, text = "", css = ""): HTMLElementTagNameMap[K] {
    const element = document.createElement(tag);
    element.textContent = text;
    element.className = css;
    return element;
  }
  function button(text: string, click: () => void): HTMLButtonElement {
    const element = node("button", text, "btn tiny");
    element.type = "button";
    element.addEventListener("click", click);
    return element;
  }
  function selected(): SavedSearch | null {
    return activeId ? library?.saved.find(item => item.id === activeId) ?? null : library?.defaultSearch ?? null;
  }
  function control(name: string): HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement {
    return form.querySelector(`[name="${name}"]`)!;
  }
  function list(value: Filters[string] | undefined): string[] {
    return Array.isArray(value) ? value : [];
  }
  function numberValue(value: Filters[string] | undefined): number | null {
    return typeof value === "number" ? value : null;
  }
  function same(a: Filters[string] | undefined, b: Filters[string] | undefined): boolean {
    return JSON.stringify(a ?? null) === JSON.stringify(b ?? null);
  }
  function hasCustomYears(values: Filters): boolean {
    return yearKeys.some(key => Object.hasOwn(values, key));
  }
  function searchYears(values: Filters): Filters {
    const source = hasCustomYears(values) ? values : library!.profileFilters;
    return { experienceMin: source.experienceMin ?? null, experienceMax: source.experienceMax ?? null };
  }
  function profileSearch(): Filters {
    const defaults = { ...library!.profileFilters };
    for (const key of yearKeys) delete defaults[key];
    return defaults;
  }
  function readField(key: string): Filters[string] {
    if (choices.includes(key)) return [...form.querySelectorAll<HTMLInputElement>(`[name="${key}"]:checked`)].map(input => input.value).sort();
    const input = control(key);
    if (flags.includes(key)) return (input as HTMLInputElement).checked;
    if (lines.includes(key)) return [...new Set(input.value.split(/\r?\n/).map(value => value.trim()).filter(Boolean))].sort();
    if (number.includes(key)) return input.value === "" ? null : Number(input.value);
    return input.value || null;
  }
  function writeField(key: string): void {
    const value = yearKeys.includes(key) ? searchYears(filters)[key] : filters[key];
    if (choices.includes(key)) {
      for (const control of form.querySelectorAll<HTMLInputElement>(`[name="${key}"]`)) control.checked = list(value).includes(control.value);
    } else if (flags.includes(key)) (control(key) as HTMLInputElement).checked = value === true;
    else control(key).value = Array.isArray(value) ? value.join("\n") : String(value ?? "");
  }
  function readForm(): Filters {
    const draft = Object.fromEntries(keys.map(key => [key, readField(key)]));
    if (!hasCustomYears(filters) && yearKeys.every(key => same(draft[key], library!.profileFilters[key]))) {
      for (const key of yearKeys) delete draft[key];
    }
    return draft;
  }
  function different(a: Filters, b: Filters): boolean {
    return hasCustomYears(a) !== hasCustomYears(b)
      || keys.some(key => flags.includes(key) ? (a[key] === true) !== (b[key] === true) : !same(a[key], b[key]));
  }
  function formDirty(): boolean {
    return different(readForm(), filters);
  }
  function sortOf(values: Filters): string {
    return values.sort === "newest" ? "newest" : "best_match";
  }
  function unsaved(): boolean {
    const applied = selected()?.filters ?? profileSearch();
    return formDirty() || different(filters, applied) || sortOf(filters) !== sortOf(applied);
  }
  function requestFilters(): Filters {
    if (activeId || library?.defaultSearch) return filters;
    // Only override profile-derived controls that differ from the live default.
    return Object.fromEntries(keys.filter(key => yearKeys.includes(key)
      ? hasCustomYears(filters)
      : flags.includes(key)
        ? (filters[key] === true) !== (library?.profileFilters[key] === true)
        : !same(filters[key], library?.profileFilters[key]))
      .map(key => [key, filters[key] ?? null]));
  }
  function rankFilters(): Filters {
    const values: Filters = { ...requestFilters(), sort: sortOf(filters) };
    // Matching expects an omitted field for "All fields"; changing either year replaces the pair.
    if (values.fresherLevel === null) delete values.fresherLevel;
    if (values.field === null) values.field = "";
    if (hasCustomYears(values)) Object.assign(values, searchYears(values));
    return values;
  }

  interface Row { key: string; sentence: string; chip: string; off: Filters[string] }
  function activeRows(): Row[] {
    const rows: Row[] = [];
    const add = (key: string, sentence: string, chip: string, off: Filters[string]) => rows.push({ key, sentence, chip, off });
    const array = (key: string, make: (label: string) => string, label: (value: string) => string = value => value) => {
      const values = list(filters[key]).map(label);
      if (values.length) add(key, make(values.join(", ")), values.join(" · "), []);
    };
    const flag = (key: string, sentence: string, chip: string) => { if (filters[key] === true) add(key, sentence, chip, false); };
    if (filters.field) {
      const label = filters.field === "software_it" ? "Software & IT" : "Chips & Electronics";
      add("field", "are in " + label, label, null);
    }
    array("roles", labels => "are in these target roles · " + labels, value => library!.roles.find(role => role.id === value)?.name ?? value);
    const effective = searchYears(filters);
    const min = numberValue(effective.experienceMin);
    const max = numberValue(effective.experienceMax);
    if (min !== null || max !== null) {
      const label = workspace.years(min, max, "year");
      add("experience", "fit " + label.toLowerCase() + " of experience", label, null);
    }
    if (filters.fresherLevel) {
      const label = filters.fresherLevel === "fresher" ? "Freshers" : "Early career";
      add("fresherLevel", "include " + label.toLowerCase() + " roles without usable experience years", label, null);
    }
    flag("useEstimatedExperience", "can use estimated years where employers give none", "Use estimated years");
    flag("hideUnknownExperience", "have usable experience years", "Experience years required");
    const option = (key: string, value: string) => form.querySelector<HTMLInputElement>(`[name="${key}"][value="${value}"]`)?.parentElement?.textContent?.trim() ?? value;
    array("jobTypes", labels => "offer these job types · " + labels, value => option("jobTypes", value));
    array("workModes", labels => "offer these work modes · " + labels, value => option("workModes", value));
    array("locations", labels => "are in these locations · " + labels, value => value.replace(/\p{L}+/gu, word =>
      locationAcronyms.has(word.toLowerCase()) ? word.toUpperCase() : word[0]!.toUpperCase() + word.slice(1)));
    flag("remoteIndia", "include remote openings available from India", "Remote in India");
    flag("relocate", "take relocation into account when scored", "Open to relocation");
    flag("hideUnknownLocation", "state a location", "Stated location");
    if (filters.postedWithinDays) {
      const days = filters.postedWithinDays + (filters.postedWithinDays === 1 ? " day" : " days");
      add("postedWithinDays", "were posted in the last " + days, "Past " + days, null);
    }
    array("includeCompanies", labels => "are at these companies · " + labels);
    array("excludeCompanies", labels => "exclude these companies · " + labels);
    array("mustHaveSkills", labels => "list every required search skill · " + labels);
    flag("educationEligibility", "fit the qualifications in your profile where stated", "Qualification eligibility");
    const salary = numberValue(filters.minimumSalaryInr);
    if (salary !== null) {
      const label = "₹" + salary.toLocaleString("en-IN") + "/year";
      add("minimumSalaryInr", "pay at least " + label + " where salary is stated", label + " minimum", null);
    }
    flag("hideUnstatedSalary", "state their salary", "Stated salary");
    if (filters.minimumMatchPercent !== null && filters.minimumMatchPercent !== undefined) {
      const label = filters.minimumMatchPercent + "% minimum match";
      add("minimumMatchPercent", "meet your " + label, label, null);
    }
    flag("showMore", "can include matches below 40%", "Include matches below 40%");
    return rows;
  }

  function setBusy(): void {
    const busy = Boolean(writing);
    const atLimit = library!.saved.length >= limit;
    const named = Boolean(activeId);
    const editable = !busy && !conflicted && Date.now() >= retryAt;
    for (const control of browse.querySelectorAll<HTMLButtonElement>("[data-search-command]")) {
      const command = control.dataset.searchCommand;
      control.hidden = command === "reload" ? !conflicted : ["save", "rename", "delete"].includes(command!) && !named;
      control.disabled = command === "reload" ? busy : !editable || (command === "new" && atLimit) || (command === "save" && !unsaved());
    }
    for (const control of browse.querySelectorAll<HTMLButtonElement>("[data-search-options] button, [data-search-chips] button")) control.disabled = busy;
    for (const control of sortButtons) control.disabled = busy;
    useProfileYears.disabled = busy;
    for (const control of form.querySelectorAll<HTMLInputElement>("input, select, textarea, button")) control.disabled = busy;
    get("[data-search-limit]").hidden = !atLimit;
    cancel.disabled = busy;
    submit.disabled = busy || Date.now() < retryAt;
    nameInput.readOnly = busy;
  }
  function setEditor(open: boolean): void {
    editor.hidden = !open;
    toggle.setAttribute("aria-expanded", String(open));
    toggle.textContent = open ? "Close editor" : "Edit search";
  }
  function editFilters(key = "postedWithinDays"): void {
    setEditor(true);
    overview.hidden = true;
    form.hidden = false;
    const field = form.querySelector<HTMLElement>(`[data-filter="${key}"]`)!;
    const details = field.closest("details");
    if (details) details.open = true;
    field.focus();
    field.scrollIntoView({ block: "nearest" });
  }
  function showOverview(): void {
    form.hidden = true;
    overview.hidden = false;
    editAll.focus({ preventScroll: true });
  }
  function paintSort(): void {
    for (const button of sortButtons) button.setAttribute("aria-pressed", String(button.dataset.matchSort === sortOf(filters)));
  }
  function paintFilters(): void {
    const descriptions = get("[data-search-lines]");
    const chipBar = get("[data-search-chips]");
    descriptions.replaceChildren();
    chipBar.replaceChildren();
    const effective = searchYears(filters);
    const min = numberValue(effective.experienceMin);
    const max = numberValue(effective.experienceMax);
    const range = min === null && max === null ? "Any years" : workspace.years(min, max, "year");
    const custom = hasCustomYears(filters);
    const stored = selected()?.filters;
    const savedRange = stored && hasCustomYears(stored) && yearKeys.every(key => same(stored[key], filters[key]));
    const source = custom ? savedRange ? "Saved custom range" : "Custom range" : "Follows Profile";
    const total = library!.profileExperienceYears;
    const profile = Number.isFinite(total) ? " · Profile total: " + workspace.years(total, total, "year") : "";
    get("[data-search-experience]").textContent = "Experience: " + range + " · " + source + profile;
    get("[data-search-any]").hidden = filters.remoteIndia === true
      || ["roles", "locations", "workModes"].some(key => list(filters[key]).length > 0);
    useProfileYears.hidden = !custom;
    for (const row of activeRows()) {
      const description = node("li");
      const edit = button("Edit", () => editFilters(row.key));
      edit.setAttribute("aria-label", "Edit " + row.chip);
      description.appendChild(node("span", row.sentence));
      description.appendChild(edit);
      descriptions.appendChild(description);
      const chip = button(row.chip, () => {
        if (row.key === "experience") {
          filters = { ...filters, experienceMin: null, experienceMax: null };
          writeField("experienceMin");
          writeField("experienceMax");
        } else {
          filters = { ...filters, [row.key]: row.off };
          writeField(row.key);
        }
        status.textContent = "";
        paintFilters();
        setBusy();
        get("[data-search-chips]").querySelector("button")?.focus({ preventScroll: true });
        if (!chipBar.childElementCount) toggle.focus({ preventScroll: true });
        workspace.changed();
      });
      chip.className = "btn search-chip";
      const remove = node("span", "×");
      remove.setAttribute("aria-hidden", "true");
      chip.appendChild(remove);
      chip.setAttribute("aria-label", "Remove " + row.chip);
      chipBar.appendChild(chip);
    }
    if (!descriptions.childElementCount) descriptions.appendChild(node("li", "No search filters are active."));
    chipBar.hidden = !chipBar.childElementCount;
  }
  function paintPicker(): void {
    const items = get("[data-search-options]");
    items.replaceChildren();
    get("[data-search-active]").textContent = selected()?.name ?? "Default search";
    for (const option of [{ id: "", name: "Default search" }, ...library!.saved]) {
      const active = option.id === activeId;
      const item = node("li");
      const pick = button(option.name!, () => {
        if (active) { picker.open = false; picker.querySelector("summary")!.focus(); return; }
        const switchTo = () => {
          dialog.close();
          selectSearch(option.id);
          picker.open = false;
          picker.querySelector("summary")!.focus();
          workspace.changed();
        };
        if (unsaved()) prompt("Switch saved search?", "Your unsaved edits will be discarded.", "Switch search", switchTo);
        else switchTo();
      });
      pick.setAttribute("aria-pressed", String(active));
      item.appendChild(pick);
      items.appendChild(item);
    }
  }
  function selectSearch(id: string): void {
    activeId = id;
    filters = { ...(selected()?.filters ?? profileSearch()) };
    for (const key of keys) writeField(key);
    status.textContent = "";
    paintPicker();
    paintSort();
    paintFilters();
    setBusy();
  }
  function install(value: Library, preserve: boolean): void {
    const hadDraft = preserve && library && unsaved();
    const refreshYears = hadDraft && !hasCustomYears(filters)
      && yearKeys.every(key => same(readField(key), library!.profileFilters[key]));
    const previous = selected();
    library = value;
    staleProfile = false;
    const roles = get('[data-choices="roles"]');
    if (!roles.childElementCount) {
      for (const role of value.roles) {
        const label = node("label", "", "check");
        const input = node("input");
        input.type = "checkbox";
        input.name = "roles";
        input.value = role.id;
        input.dataset.filter = "roles";
        label.appendChild(input);
        label.appendChild(document.createTextNode(role.name));
        roles.appendChild(label);
      }
    }
    if (hadDraft) {
      // Preserve the draft and its optimistic version after a background refresh.
      if (previous?.version !== selected()?.version) conflicted = true;
      if (refreshYears) for (const key of yearKeys) writeField(key);
      paintPicker();
      paintFilters();
      setBusy();
      if (conflicted) status.textContent = "This search changed in another tab. Reload saved searches before editing it.";
    } else {
      if (!preserve) conflicted = false;
      selectSearch(activeId && selected() ? activeId : "");
    }
    get(".search-controls").hidden = false;
  }

  function prompt(title: string, copy: string, label: string, run: () => void, name?: string): void {
    get("#search-dialog-title").textContent = title;
    get("[data-search-dialog-copy]").textContent = copy;
    get("[data-search-dialog-copy]").hidden = !copy;
    get("[data-search-name-field]").hidden = name === undefined;
    nameInput.required = name !== undefined;
    nameInput.value = name ?? "";
    dialogStatus.textContent = "";
    submit.textContent = label;
    dialogAction = run;
    if (!dialog.open) dialog.showModal();
    (name === undefined ? cancel : nameInput).focus();
  }
  function error(text: string): void {
    (dialog.open ? dialogStatus : status).textContent = text;
  }
  async function load(signal: AbortSignal): Promise<"ready" | "handled" | "unavailable"> {
    if (!staleProfile && library) return "ready";
    const response = await workspace.request(prefix + "/preferences", "GET", signal);
    if (!response || signal.aborted) return "handled";
    const data = await response.json().catch(() => ({})) as Library & { code?: string };
    if (signal.aborted) return "handled";
    if (workspace.fail(response, data.code ?? "")) return "handled";
    if (!response.ok || !data.profileFilters || !Array.isArray(data.saved) || !Array.isArray(data.roles)) return "unavailable";
    install(data, true);
    return "ready";
  }
  function updateSaved(record: SavedSearch): void {
    const index = library!.saved.findIndex(item => item.id === record.id);
    if (index === -1) library!.saved.push(record);
    else library!.saved[index] = record;
    library!.saved.sort((a, b) => a.name!.localeCompare(b.name!));
  }
  function saveBody(): Filters | null {
    if (formDirty()) {
      error("Apply your filter edits before saving.");
      return null;
    }
    const body: Filters = { ...filters, sort: sortOf(filters) };
    if (body.fresherLevel === null) delete body.fresherLevel;
    if (body.field === null) delete body.field;
    return body;
  }
  async function mutate(route: string, method: string, body: object | undefined, saved: (data: unknown) => void): Promise<void> {
    if (writing || Date.now() < retryAt) return;
    const controller = new AbortController();
    writing = controller;
    setBusy();
    error("");
    try {
      const response = await workspace.request(prefix + route, method, controller.signal, body);
      if (!response || controller.signal.aborted) return;
      const data = (response.status === 204 ? {} : await response.json().catch(() => ({}))) as { code?: string };
      if (controller.signal.aborted || workspace.fail(response, data.code ?? "")) return;
      if (response.ok) {
        const wasOpen = dialog.open;
        dialog.close();
        if (route === "/default") workspace.defaultChanged();
        saved(data);
        if (wasOpen && !document.activeElement?.isConnected) picker.querySelector("summary")!.focus();
      } else if (data.code === "search_conflict") {
        conflicted = true;
        dialog.close();
        status.textContent = "This search changed in another tab. Reload saved searches to see the latest version.";
        reload.hidden = false;
        reload.focus();
      } else if (data.code === "search_name_taken") {
        error("That name is already in use. Try a different name.");
        nameInput.focus();
      } else if (data.code === "invalid_search_name") {
        error("Choose a name between 1 and 60 characters, such as Backend roles.");
        nameInput.focus();
      } else if (data.code === "saved_search_limit") {
        dialog.close();
        status.textContent = "You have 5 saved searches. Reload saved searches to manage them.";
        conflicted = true;
      } else if (response.status === 429) {
        retryAt = Date.now() + (Number(response.headers.get("retry-after")) || 60) * 1000;
        error("Too many changes at once. Try again in a moment.");
        retryTimer = window.setTimeout(setBusy, Math.max(0, retryAt - Date.now()));
      } else if (response.status === 413) {
        error("This search is too large. Shorten your filter lists and try again.");
      } else if (response.status === 400) {
        error("Check your search filters and try again.");
      } else error("Search preferences are temporarily unavailable. Try again.");
    } catch {
      if (!controller.signal.aborted) error("Search preferences are temporarily unavailable. Try again.");
    } finally {
      if (writing === controller) {
        writing = null;
        setBusy();
      }
    }
  }

  form.addEventListener("submit", event => {
    event.preventDefault();
    if (!library || writing) return;
    const draft = readForm();
    const invalid = lines.some(key => list(draft[key]).length > 40 || list(draft[key]).some(value => value.length > 160));
    if (invalid) {
      status.textContent = "Use up to 40 entries per list and 160 characters per entry.";
      return;
    }
    filters = { ...filters, ...draft };
    status.textContent = "";
    paintFilters();
    setBusy();
    showOverview();
    workspace.changed();
  });
  form.addEventListener("input", () => { if (library) setBusy(); });
  useProfileYears.addEventListener("click", () => {
    if (!library || writing) return;
    for (const key of yearKeys) delete filters[key];
    for (const key of yearKeys) writeField(key);
    status.textContent = "";
    paintFilters();
    setBusy();
    toggle.focus({ preventScroll: true });
    workspace.changed();
  });
  toggle.addEventListener("click", () => setEditor(editor.hasAttribute("hidden")));
  editAll.addEventListener("click", () => editFilters());
  get("[data-search-back]").addEventListener("click", showOverview);
  for (const button of sortButtons) {
    button.addEventListener("click", () => {
      const sort = button.dataset.matchSort!;
      if (!library || writing || sort === sortOf(filters)) return;
      filters = { ...filters, sort };
      status.textContent = "";
      paintSort();
      setBusy();
      workspace.changed();
    });
  }
  get("[data-search-dialog-form]").addEventListener("submit", event => {
    event.preventDefault();
    if (!writing) dialogAction?.();
  });
  dialog.addEventListener("cancel", event => { if (writing) event.preventDefault(); });
  cancel.addEventListener("click", () => dialog.close());
  browse.addEventListener("click", event => {
    if (!(event.target instanceof Element) || !library || writing) return;
    const command = event.target.closest<HTMLElement>("[data-search-command]")?.dataset.searchCommand;
    const current = selected();
    const identity = current ? { id: current.id, version: current.version } : {};
    switch (command) {
      case "default": {
        const values = saveBody();
        if (values) void mutate("/default", "PUT", { version: library.defaultSearch?.version ?? 0, filters: values }, data => {
          library!.defaultSearch = data as SavedSearch;
          selectSearch("");
          picker.open = false;
          status.textContent = "Default search saved.";
        });
        break;
      }
      case "reset": {
        const reset = () => { void mutate("/default", "DELETE", { version: library!.defaultSearch?.version ?? 0 }, data => {
          Object.assign(library!, data as Pick<Library, "profileFilters" | "profileExperienceYears">);
          library!.defaultSearch = null;
          selectSearch("");
          status.textContent = "Search reset to your profile.";
          workspace.changed();
        }); };
        if (unsaved()) prompt("Reset to my profile?", "Your unsaved edits will be discarded and the default search will use your profile.", "Reset search", reset);
        else reset();
        break;
      }
      case "new": {
        const values = saveBody();
        if (!values || library.saved.length >= limit) break;
        prompt("Save a new search", "", "Save search", () => { void mutate("/saved", "POST", { name: nameInput.value, filters: values }, data => {
          const record = data as SavedSearch;
          updateSaved(record);
          selectSearch(record.id);
          picker.open = false;
          status.textContent = "Search saved.";
        }); }, "");
        break;
      }
      case "rename":
        if (activeId) prompt("Rename search", "", "Save name", () => { void mutate("/saved", "PUT", { ...identity, name: nameInput.value }, data => {
          updateSaved(data as SavedSearch);
          paintPicker();
          status.textContent = "Search renamed.";
        }); }, current!.name!);
        break;
      case "save": {
        const values = saveBody();
        if (activeId && values) void mutate("/saved", "PUT", { ...identity, filters: values }, data => {
          updateSaved(data as SavedSearch);
          selectSearch(activeId);
          status.textContent = "Search saved.";
        });
        break;
      }
      case "delete":
        if (activeId) prompt("Delete saved search?", "Delete “" + current!.name + "” and return to your default search.", "Delete search", () => {
          void mutate("/saved", "DELETE", identity, () => {
            library!.saved = library!.saved.filter(item => item.id !== current!.id);
            selectSearch("");
            status.textContent = "Saved search deleted.";
            workspace.changed();
          });
        });
        break;
      case "reload": {
        const refresh = () => { void mutate("/preferences", "GET", undefined, data => { install(data as Library, false); workspace.changed(); }); };
        if (unsaved()) prompt("Reload saved searches?", "Your unsaved edits will be discarded.", "Reload searches", refresh);
        else refresh();
        break;
      }
    }
  });

  return {
    load, rankFilters, editFilters,
    refreshProfile() { staleProfile = true; },
    showMore() {
      filters = { ...filters, showMore: true };
      writeField("showMore");
      paintFilters();
      setBusy();
      workspace.changed();
    },
    stop() {
      writing?.abort();
      writing = null;
      window.clearTimeout(retryTimer);
      dialog.close();
    },
  };
}

export const SEARCH_PREFERENCES_CONFIG = [searchPreferencesClient.toString(), JSON.stringify(PREFIX), String(LIMIT)].join(",");
export type SearchPreferencesClient = typeof searchPreferencesClient;
