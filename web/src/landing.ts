import type { HomeStats } from "./stats.ts";
import { visibleSavedJobs } from "./snapshot.ts";
import { agoLabel, formatIstDate } from "./time.ts";
import type { PreviewSnapshot } from "./types.ts";

const counts = new Intl.NumberFormat("en-IN");

function formatCount(value: number): string {
  return counts.format(value);
}

function escapeHtml(value: string): string {
  return value
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#39;");
}

const ARROW_SVG = `<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12h14M13 6l6 6-6 6"/></svg>`;
const CHECK_SVG = `<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m5 12 5 5 9-10"/></svg>`;
const TICK_SVG = `<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m5 12 5 5 9-10"/></svg>`;
const STAR_SVG = `<svg width="22" height="22" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><path d="M12 2c.6 4.6 2.4 6.4 7 7-4.6.6-6.4 2.4-7 7-.6-4.6-2.4-6.4-7-7 4.6-.6 6.4-2.4 7-7z" transform="translate(0 2.5)"/></svg>`;

const EXAMPLE_ROLES = [
  ["Firmware Developer", "Hyderabad", "3–5 years", "Chips & Electronics", "Workday"],
  ["Backend Engineer, Payments", "Bengaluru", "2–4 years", "Software & IT", "Greenhouse"],
  ["SDE Intern", "Gurugram", "0–1 years", "Internship", "Keka"],
  ["ASIC Verification Engineer", "Bengaluru", "4–7 years", "Chips & Electronics", "Workday"],
  ["Data Engineer", "Pune", "1–3 years", "Software & IT", "Ashby"],
  ["Frontend Developer, React", "Remote, India", "2+ years", "Software & IT", "Lever"],
  ["Embedded Systems Engineer", "Chennai", "0–2 years", "Fresher-friendly", "Zoho Recruit"],
  ["Machine Learning Engineer", "Hyderabad", "3+ years", "Software & IT", "Greenhouse"],
  ["Platform Reliability Engineer", "Noida", "4+ years", "Software & IT", "Workable"],
  ["Physical Design Engineer", "Bengaluru", "5+ years", "Chips & Electronics", "Eightfold"],
  ["Android Developer", "Mumbai", "2–5 years", "Software & IT", "Keka"],
  ["Graduate Engineer Trainee", "Noida", "0 years", "Fresher-friendly", "Company site"],
  ["QA Automation Engineer", "Chennai", "1–3 years", "Software & IT", "Freshteam"],
  ["Analog Layout Engineer", "Hyderabad", "3–6 years", "Chips & Electronics", "Phenom"],
  ["DevOps Engineer", "Pune", "2–4 years", "Software & IT", "Teamtailor"],
  ["Product Engineer", "Remote, India", "1+ years", "Software & IT", "Recruitee"],
  ["Hardware Design Intern", "Bengaluru", "0–1 years", "Internship", "Workday"],
  ["Full-Stack Developer", "Kochi", "1–3 years", "Software & IT", "Workable"],
] as const;

export const LANDING_HIRING_SYSTEMS = [
  "Greenhouse",
  "Keka",
  "Workable",
  "Ashby",
  "Workday",
  "Zoho Recruit",
  "Teamtailor",
  "Recruitee",
  "Freshteam",
  "Lever",
  "Phenom",
  "Eightfold",
  "Company career sites",
] as const;

interface ExampleJob {
  t: string;
  c: string;
  l: string;
  y: string;
  s: number;
  why: string[];
  ok: string[];
  no: string[];
  ab: string;
}

const EXAMPLE_FOR_YOU: readonly ExampleJob[] = [
  {
    t: "Firmware Developer",
    c: "Memory chip maker",
    l: "Hyderabad",
    y: "2–4 years",
    s: 91,
    why: ["C++ and RTOS match skills on your profile", "2–4 years overlaps your 2 years", "Hyderabad is one of your places"],
    ok: ["C++", "RTOS", "I2C", "Embedded C"],
    no: ["Yocto"],
    ab: "Write and test firmware for storage controllers. Work with hardware teams on bring-up and debugging.",
  },
  {
    t: "Embedded Software Engineer",
    c: "Automotive electronics company",
    l: "Bengaluru",
    y: "1–3 years",
    s: 86,
    why: ["Embedded C matches a skill on your profile", "1–3 years overlaps your 2 years", "Bengaluru is one of your places"],
    ok: ["Embedded C", "CAN", "RTOS"],
    no: ["AUTOSAR"],
    ab: "Build software for vehicle control units on microcontrollers. Write unit tests and join code reviews.",
  },
  {
    t: "Board Bring-up Engineer",
    c: "Networking hardware company",
    l: "Bengaluru",
    y: "2–5 years",
    s: 74,
    why: ["Linux drivers matches a skill on your profile", "2–5 years overlaps your 2 years"],
    ok: ["C", "Linux drivers"],
    no: ["PCIe", "Python"],
    ab: "Bring up new boards, debug drivers and work with the lab on signal issues.",
  },
  {
    t: "Junior Embedded Developer",
    c: "IoT startup",
    l: "Hyderabad",
    y: "0–2 years",
    s: 68,
    why: ["C++ matches a skill on your profile", "0–2 years overlaps your 2 years"],
    ok: ["C++", "I2C"],
    no: ["BLE"],
    ab: "Write firmware for low-power sensors and help test devices in the field.",
  },
  {
    t: "Validation Engineer",
    c: "Semiconductor company",
    l: "Bengaluru",
    y: "3–6 years",
    s: 57,
    why: ["Python matches a skill on your profile", "Employer asks for 3–6 years, a little above yours"],
    ok: ["Python"],
    no: ["SystemVerilog", "UVM"],
    ab: "Validate new silicon in the lab and automate test benches.",
  },
];

const ROLE_ART: Record<string, string> = {
  backend: '<rect x="14" y="14" width="72" height="18" rx="5"/><rect x="14" y="41" width="72" height="18" rx="5"/><rect x="14" y="68" width="72" height="18" rx="5"/><circle cx="26" cy="23" r="2.5" class="a"/><circle cx="26" cy="50" r="2.5" class="a"/><circle cx="26" cy="77" r="2.5" class="a"/><path d="M60 23h16M60 50h16M60 77h16"/>',
  frontend: '<rect x="10" y="16" width="80" height="64" rx="8"/><path d="M10 30h80"/><circle cx="19" cy="23" r="2" class="a"/><rect x="20" y="40" width="28" height="30" rx="4" class="a"/><path d="M56 42h24M56 52h18M56 62h22"/>',
  mobile: '<rect x="30" y="8" width="40" height="84" rx="9"/><path d="M44 15h12"/><rect x="37" y="26" width="26" height="16" rx="3" class="a"/><rect x="37" y="48" width="26" height="10" rx="3"/><rect x="37" y="63" width="26" height="10" rx="3"/>',
  data: '<circle cx="22" cy="30" r="7"/><circle cx="22" cy="70" r="7"/><circle cx="52" cy="50" r="9" class="a"/><circle cx="82" cy="26" r="7"/><circle cx="82" cy="74" r="7"/><path d="M29 32l15 12M29 68l15-12M60 46l16-16M60 54l16 16"/>',
  devops: '<path d="M50 50c-10-14-20-20-30-20a20 20 0 0 0 0 40c10 0 20-6 30-20s20-20 30-20a20 20 0 0 1 0 40c-10 0-20-6-30-20z"/><circle cx="80" cy="30" r="4" class="a"/><path d="M84 24l4-6" class="a"/>',
  qa: '<rect x="20" y="12" width="60" height="76" rx="8"/><path d="M32 32l5 5 9-10M32 52l5 5 9-10" class="a"/><path d="M54 34h16M54 54h16M32 74h38"/>',
  firmware: '<rect x="28" y="28" width="44" height="44" rx="5"/><rect x="40" y="40" width="20" height="20" rx="3" class="a"/><path d="M38 28v-10M50 28v-10M62 28v-10M38 72v10M50 72v10M62 72v10M28 38h-10M28 50h-10M28 62h-10M72 38h10M72 50h10M72 62h10"/>',
  vlsi: '<rect x="12" y="12" width="76" height="76" rx="6"/><path d="M12 36h20v-24M88 64h-24v24M36 88V64h-24M64 12v24h24"/><rect x="38" y="38" width="24" height="24" rx="3" class="a"/>',
  analog: '<path d="M8 50c8-26 16-26 24 0s16 26 24 0 16-26 24 0"/><path d="M8 78h18l4-8 6 16 6-16 6 16 4-8h40" class="a"/>',
  hardware: '<rect x="12" y="18" width="76" height="64" rx="6"/><circle cx="28" cy="34" r="4" class="a"/><circle cx="72" cy="66" r="4" class="a"/><path d="M32 34h20l10 10v18h6M28 38v24h18"/><rect x="44" y="52" width="14" height="14" rx="2"/>',
  intern: '<path d="M10 40l40-18 40 18-40 18z"/><path d="M28 48v18c0 6 10 12 22 12s22-6 22-12V48"/><path d="M86 42v22" class="a"/><circle cx="86" cy="68" r="4" class="a"/>',
  fresher: '<path d="M50 88V48"/><path d="M50 60c-18 0-28-10-28-28 18 0 28 10 28 28z" class="a"/><path d="M50 50c0-16 10-26 26-26 0 16-10 26-26 26z"/>',
};

const ROLE_CAROUSEL = [
  ["backend", "Backend & platform", "APIs, services, databases", "backend"],
  ["firmware", "Firmware & embedded", "C, RTOS, drivers, bring-up", "firmware"],
  ["data", "Data & ML", "Pipelines, models, analytics", "data engineer"],
  ["vlsi", "VLSI & ASIC", "RTL, verification, physical design", "vlsi"],
  ["frontend", "Frontend", "React, design systems, web apps", "frontend"],
  ["mobile", "Mobile", "Android, iOS, Flutter", "android"],
  ["analog", "Analog & RF", "Layout, mixed-signal, RF", "analog"],
  ["devops", "DevOps & SRE", "Cloud, CI, reliability", "devops"],
  ["hardware", "Hardware & PCB", "Board design, test, power", "hardware"],
  ["qa", "QA & testing", "Automation, test plans", "qa"],
  ["intern", "Internships", "Paid roles for students", "intern"],
  ["fresher", "Freshers", "0–1 years, graduate trainee roles", "graduate"],
] as const;

const CHIP_PINS = [24, 54, 84, 114, 144, 174, 204] as const;

function matchBand(score: number): [string, string] {
  return score >= 80 ? ["s", "Strong match"] : score >= 60 ? ["g", "Good match"] : ["p", "Possible match"];
}

/** The landing-page catalog status line (D-069, LJ-8). */
export function landingCatalogStatus(stats: HomeStats, now: number): {
  text: string;
  title: string;
  live: boolean;
  attrs: string;
} {
  if (stats.kind === "snapshot") {
    return { text: "", title: "", live: false, attrs: "hidden" };
  }
  const cached = stats.kind === "cached";
  const { telemetry, activityAt, liveUntil, updatedAt } = stats.stats;
  const live = telemetry === "current" && liveUntil !== null && Date.parse(liveUntil) > now;
  let text = "";
  let title = "";
  if (live) {
    text = "Live · scanning employers";
  } else if (telemetry === "current") {
    if (activityAt !== null) {
      text = `${cached ? "Last known numbers, last catalog activity" : "Last catalog activity"} ${agoLabel(activityAt, now)}`;
      title = formatIstDate(activityAt) ?? "";
    } else {
      text = cached ? "Last known numbers" : "Catalog activity is temporarily unavailable";
    }
  } else if (updatedAt !== null) {
    text = `${cached ? "Last known numbers, updated" : "Updated"} ${agoLabel(updatedAt, now)}`;
    title = formatIstDate(updatedAt) ?? "";
  } else if (cached) {
    text = "Last known numbers";
  }
  const attrs = [
    `data-catalog-telemetry="${telemetry}"`,
    `data-catalog-cached="${cached ? "1" : "0"}"`,
    `data-activity-at="${escapeHtml(activityAt ?? "")}"`,
    `data-live-until="${escapeHtml(liveUntil ?? "")}"`,
    `data-updated-at="${escapeHtml(updatedAt ?? "")}"`,
    title ? `title="${escapeHtml(title)}"` : "",
    text ? "" : "hidden",
  ].filter(Boolean).join(" ");
  return { text, title, live, attrs };
}

function renderProofStats(snapshot: PreviewSnapshot | null, stats: HomeStats, now: number): string {
  if (stats.kind === "snapshot") {
    const visible = snapshot ? visibleSavedJobs(snapshot, now) : [];
    if (snapshot === null || visible.length === 0) {
      return `<div><strong data-catalog-jobs-count></strong> <span data-catalog-jobs-label>Live job totals are temporarily unavailable.</span></div>
        <div data-catalog-companies hidden><strong data-catalog-companies-count></strong> <span>companies hiring</span></div>
        <div><strong data-n="3">3</strong> <span>checks a day</span></div>`;
    }
    const companies = new Set(visible.map((job) => job.company)).size;
    const dated = formatIstDate(snapshot.exportedAt);
    return `<div><strong data-n="${visible.length}" data-catalog-jobs-count>${formatCount(visible.length)}</strong> <span data-catalog-jobs-label>jobs in the saved list${dated ? ` from ${escapeHtml(dated)}` : ""}</span></div>
      <div data-catalog-companies><strong data-n="${companies}" data-catalog-companies-count>${formatCount(companies)}</strong> <span>companies hiring</span></div>
      <div><strong data-n="3">3</strong> <span>checks a day</span></div>`;
  }
  return `<div><strong data-n="${stats.stats.jobs}" data-catalog-jobs-count>${formatCount(stats.stats.jobs)}</strong> <span data-catalog-jobs-label>open tech jobs</span></div>
    <div data-catalog-companies><strong data-n="${stats.stats.companies}" data-catalog-companies-count>${formatCount(stats.stats.companies)}</strong> <span>companies hiring</span></div>
    <div><strong data-n="3">3</strong> <span>checks a day</span></div>`;
}

function renderRingCards(): string {
  const total = EXAMPLE_ROLES.length;
  return EXAMPLE_ROLES.map(([title, city, years, tag, source], index) => {
    const deg = (index * 360) / total;
    const cos = Math.cos((deg * Math.PI) / 180);
    const back = cos < 0;
    const front = index === 0;
    const opacity = (cos > 0 ? 0.32 + 0.68 * cos : 0.1 + 0.22 * (1 + cos)).toFixed(3);
    const cls = `jc${front ? " fr" : ""}${back ? " bk" : ""}`;
    return `<div class="${cls}" style="--t:${deg.toFixed(2)}deg;opacity:${opacity}"><div class="jc-f"><p class="src">via ${escapeHtml(source)}</p><h3>${escapeHtml(title)}</h3><p class="jm">${escapeHtml(city)} · ${escapeHtml(years)}</p><span class="tag">${escapeHtml(tag)}</span></div></div>`;
  }).join("");
}

function renderExamplePane(job: ExampleJob): string {
  return `<div class="pn"><span class="co">${escapeHtml(job.c)}</span><h4>${escapeHtml(job.t)}</h4><span class="me">${escapeHtml(job.l)} · ${escapeHtml(job.y)} · Full-time</span><div class="pn-a"><span class="mini pri">Apply on employer site ↗</span><span class="mini gho">Save</span></div><p class="pn-h">Why this job</p><ul>${job.why.map((w) => `<li>${CHECK_SVG}${escapeHtml(w)}</li>`).join("")}</ul><p class="pn-h">Skills</p><div class="sk">${job.ok.map((k) => `<span class="ok">${CHECK_SVG}${escapeHtml(k)}</span>`).join("")}${job.no.map((k) => `<span class="no">${escapeHtml(k)}</span>`).join("")}</div><p class="pn-h">About the role</p><p class="ab">${escapeHtml(job.ab)}</p></div>`;
}

function renderExampleList(): string {
  return EXAMPLE_FOR_YOU.map((job, index) => {
    const [bandCls, bandText] = matchBand(job.s);
    return `<button class="fy${index === 0 ? " on" : ""}" type="button" data-i="${index}"><span class="mr" style="--v:${job.s}"><svg viewBox="0 0 36 36" aria-hidden="true"><circle class="t" cx="18" cy="18" r="15.5"/><circle class="v" cx="18" cy="18" r="15.5" pathLength="100"/></svg><b>${job.s}%</b></span><span class="fy-b"><span class="co">${escapeHtml(job.c)}</span><span class="ti">${escapeHtml(job.t)}</span><span class="me">${escapeHtml(job.l)} · ${escapeHtml(job.y)}</span><span class="bd ${bandCls}">${bandText}</span></span></button>`;
  }).join("");
}

function renderCarousel(): string {
  return ROLE_CAROUSEL.map(([key, title, desc, query]) => {
    const href = `/jobs?q=${encodeURIComponent(query)}`;
    return `<a class="rc sq" href="${href}" data-slot="role-${key}.webp" draggable="false"><div class="rc-art" data-role-img="/img/roles/role-${key}.webp"><svg viewBox="0 0 100 100" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${ROLE_ART[key] ?? ""}</svg></div><div class="rc-b"><h3>${escapeHtml(title)}</h3><p>${escapeHtml(desc)}</p><span class="rc-go">Search “${escapeHtml(query)}” ${ARROW_SVG}</span></div></a>`;
  }).join("");
}

export function renderLandingMain(
  snapshot: PreviewSnapshot | null,
  stats: HomeStats,
  now: number,
  systems: readonly string[] = LANDING_HIRING_SYSTEMS,
): string {
  const status = landingCatalogStatus(stats, now);
  const sysList = systems.length > 0 ? systems : LANDING_HIRING_SYSTEMS;
  const sysHtml = sysList.map((name) => `<span>${escapeHtml(name)}${STAR_SVG}</span>`).join("");
  const pins = CHIP_PINS.map((x) => `<i class="c-p" style="left:${x}px"></i>`).join("");
  const chipSides = [0, 90, 180, 270]
    .map((deg) => `<div class="c-s" style="transform:rotateZ(${deg}deg)"><div class="c-e"></div>${pins}</div>`)
    .join("");
  const examplePane = renderExamplePane(EXAMPLE_FOR_YOU[0]!);

  return `<section class="hero" id="hero">
    <canvas class="field" id="field" aria-hidden="true"></canvas>
    <div class="glow" aria-hidden="true"></div>
    <div class="wrap hero-c">
      <h1 id="landing-title"><span class="ln"><span>Tech jobs, straight </span></span><span class="ln"><span>from the source.</span></span></h1>
      <p class="lede">We check company career sites through the day, merge the duplicates and rank every opening for your profile. Then you apply on the employer’s own site.</p>
      <div class="cta">
        <a class="btn pri" data-mag href="/signup"><span class="roll"><span data-t="Get my matches">Get my matches</span></span><span class="ico">${ARROW_SVG}${ARROW_SVG}</span></a>
        <a class="btn gho" data-mag href="#how"><span class="roll"><span data-t="See how it works">See how it works</span></span></a>
      </div>
      <p class="live${status.live ? " is-live" : ""}" data-catalog-status ${status.attrs}><i aria-hidden="true"></i><span data-catalog-status-text>${escapeHtml(status.text)}</span></p>
    </div>
    <div class="ring-stage" id="stage" aria-hidden="true"><div class="ring" id="ring">${renderRingCards()}</div></div>
    <p class="ring-note">Example roles. <a href="/signin">Sign in</a> to see today’s openings.</p>
  </section>

  <section class="proof" aria-label="naukri24x7 in numbers">
    <div class="wrap stats" role="group" aria-label="Job catalog totals" data-rv>
      ${renderProofStats(snapshot, stats, now)}
    </div>
    <p class="wrap proof-p" data-rv>Read straight from the hiring systems employers already use.</p>
    <div class="marq"><div class="marq-t" id="marq">${sysHtml}${sysHtml}</div></div>
  </section>

  <section class="show" id="product" aria-labelledby="product-title">
    <div class="wrap show-g">
      <div class="show-c" data-rv>
        <h2 id="product-title">Your list, ranked. With reasons.</h2>
        <p>For you scores every job against your skills, years and places, then says why it sits where it does. Every filter stays a chip you can remove.</p>
        <ul class="ticks">
          <li>${TICK_SVG}A match score on every card</li>
          <li>${TICK_SVG}“Why this job” in plain words</li>
          <li>${TICK_SVG}Apply on the employer’s site</li>
        </ul>
      </div>
      <div class="win-wrap" id="winWrap">
        <div class="win sq in" id="win">
          <div class="win-bar" aria-hidden="true"><i></i><i></i><i></i><span class="url">naukri247.tech/jobs</span></div>
          <div class="app">
            <div class="app-hd"><span class="wordmark">naukri<span>24x7</span></span><nav aria-label="App (example)"><span class="on">Jobs</span><span>Tracker</span><span>Profile</span></nav></div>
            <div class="app-tb"><h4>Browse jobs</h4><div class="seg"><span>All jobs</span><span class="on">For you</span></div><span class="prof">Example profile · Firmware · C++ · 2 years</span></div>
            <div class="chips"><span>Electronics (ECE) ×</span><span>0–3 years ×</span><span>Hyderabad ×</span><span>Bengaluru ×</span><span class="clr">Clear all</span></div>
            <div class="app-g"><div class="list" id="list">${renderExampleList()}</div><aside class="pane" id="pane">${examplePane}</aside></div>
          </div>
        </div>
      </div>
    </div>
  </section>

  <section class="how" id="how" aria-labelledby="how-title">
    <div class="how-pin">
      <div class="wrap how-g">
        <h2 id="how-title">From career page to your list.</h2>
        <ol class="steps" id="steps">
          <li data-step="0"><button type="button" class="step-btn" aria-pressed="false"><h3>Collect</h3><p>About three times a day we read openings from company career sites and the hiring systems they use.</p></button></li>
          <li data-step="1"><button type="button" class="step-btn" aria-pressed="false"><h3>Merge</h3><p>The same opening found in two places becomes one listing that keeps the employer’s apply link.</p></button></li>
          <li data-step="2" class="on"><button type="button" class="step-btn" aria-pressed="true"><h3>Match</h3><p>For you ranks it against your profile and says why, like “C++ matches a skill on your profile”.</p></button></li>
          <li data-step="3"><button type="button" class="step-btn" aria-pressed="false"><h3>Apply</h3><p>You apply on the employer’s own page, then mark it Applied in your tracker.</p></button></li>
        </ol>
        <div class="stage sq" id="hstage" data-how-phase="match" aria-hidden="true">
          <div class="hbox" id="hbox">
            <div class="hsrc" style="left:0"><i></i>Greenhouse</div>
            <div class="hsrc" style="left:146px"><i></i>Workday</div>
            <div class="hsrc" style="left:292px"><i></i>Company site</div>
            <div class="hlist" id="hlist" style="top:252px"><p class="hl-h">For you</p><div class="hl-r" style="top:126px"><b>66%</b>Embedded Software Engineer</div><div class="hl-r" style="top:172px"><b>57%</b>Validation Engineer</div></div>
            <div class="hc" id="hc0"><span class="hc-s">Greenhouse</span><b>Data Engineer</b></div>
            <div class="hc" id="hc3"><span class="hc-s">Greenhouse</span><b>SDE Intern</b></div>
            <div class="hc" id="hc2"><span class="hc-s">Company site</span><b>Firmware Developer</b></div>
            <div class="hc" id="hc1"><span class="mr"><svg viewBox="0 0 36 36"><circle class="t" cx="18" cy="18" r="15.5"/><circle class="v" id="hring" cx="18" cy="18" r="15.5" pathLength="100"/></svg><b>91%</b></span><span class="hc-s" id="hsrc1">2 sources</span><b>Firmware Developer</b><span class="hc-why">C++ matches a skill on your profile</span><span class="happ" id="happ">Apply ↗</span></div>
            <div class="hbadge" id="hbadge">1 listing · 2 sources</div>
            <div class="hemp" id="hemp"><div class="he-bar"><i></i><i></i><i></i><span>Employer careers page</span></div><div class="he-b"><b>Firmware Developer</b><span>Hyderabad · Full-time</span><span class="he-btn">Submit application</span></div></div>
            <svg class="hcur" id="hcur" viewBox="0 0 24 24"><path d="M4 2l15 9-6.5 1.6L9.6 19z" fill="#f4f4f5" stroke="#101012" stroke-width="1.4" stroke-linejoin="round"/></svg>
          </div>
        </div>
      </div>
    </div>
  </section>

  <section class="feat" id="features" aria-labelledby="features-title">
    <div class="wrap">
      <h2 class="sec-h" id="features-title" data-rv>Small things that save you hours.</h2>
      <div class="bento">
        <article class="bx sq w2" data-rv>
          <div class="demo fr-d">
            <button class="sw" id="sw" type="button" role="switch" aria-checked="false"><span class="knob" aria-hidden="true"></span>Fresher-friendly</button>
            <ul class="fr-l" id="frl">
              <li data-x="0">Graduate Engineer Trainee<span>0 years</span></li>
              <li data-x="1">Senior Backend Engineer<span>5+ years</span></li>
              <li data-x="0">SDE Intern<span>0–1 years</span></li>
              <li data-x="1">Staff Engineer, Platform<span>8+ years</span></li>
              <li data-x="0">Junior Embedded Developer<span>0–2 years</span></li>
            </ul>
          </div>
          <h3>Fresher‑friendly, for real.</h3>
          <p>One switch keeps the roles open to freshers, so you stop scrolling past “5+ years”.</p>
        </article>
        <article class="bx sq" data-rv style="--d:1">
          <div class="demo yr" id="yr">
            <div class="yr-k"><span><i class="yr-k-emp"></i>Employer: 4–7</span><span><i class="yr-k-you"></i>You</span></div>
            <div class="yr-t"><span class="lane l1"></span><span class="lane l2"></span><span class="emp"></span><span class="you" id="yb"></span>
              <input type="range" id="y1" min="0" max="10" value="5" aria-label="Your minimum years"><input type="range" id="y2" min="0" max="10" value="6" aria-label="Your maximum years"></div>
            <div class="yr-ax" aria-hidden="true"><span>0</span><span>2</span><span>4</span><span>6</span><span>8</span><span>10+</span></div>
            <p class="yr-o" id="yo" aria-live="polite">5–6 years overlaps 4–7. It matches.</p>
          </div>
          <h3>Years that overlap.</h3>
          <p>Drag your range. A job matches when its years overlap yours.</p>
        </article>
        <article class="bx sq" data-rv data-tilt>
          <div class="demo rs go" id="rs">
            <div class="doc" aria-hidden="true"><i></i><i></i><i></i><i></i><i></i><i></i><b>PDF</b></div>
            <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12h14M13 6l6 6-6 6"/></svg>
            <div class="sk-o"><span style="--d:0">C++</span><span style="--d:1">Embedded C</span><span style="--d:2">RTOS</span><span style="--d:3">Verilog</span><span style="--d:4">Python</span><span style="--d:5">2 years</span></div>
          </div>
          <h3>Résumé in, profile out.</h3>
          <p>Upload a PDF. We fill in your skills and years, and you check them.</p>
        </article>
        <article class="bx sq" data-rv data-tilt style="--d:1">
          <div class="demo tk" aria-hidden="true">
            <div class="tk-c"><p>Saved</p><i></i></div><div class="tk-c"><p>Applied</p><i></i><i></i></div><div class="tk-c"><p>Interview</p><i></i></div><div class="tk-c"><p>Offer</p></div>
            <div class="tk-m">Firmware<em>Hyderabad</em></div>
          </div>
          <h3>Track every application.</h3>
          <p>Saved, Applied, Interview, Offer. One place for where each one stands.</p>
        </article>
        <article class="bx sq" data-rv data-tilt style="--d:2">
          <div class="demo" aria-hidden="true">
            <div class="mail sq"><div class="mail-h"><b>naukri24x7</b><span>Today</span></div><p class="mail-s">3 new Strong matches for you</p>
              <ul><li><b>91%</b>Firmware Developer<span>Hyderabad</span></li><li><b>86%</b>Embedded Software Engineer<span>Bengaluru</span></li><li><b>82%</b>RTOS Developer<span>Pune</span></li></ul></div>
          </div>
          <h3>Strong matches by email.</h3>
          <p>Opt in to one email a day with new Strong matches. Turn it off any time.</p>
        </article>
        <article class="bx sq w3" data-rv>
          <div class="emp-g">
            <div><h3>Straight to the employer.</h3><p class="emp-p">Every job links to the employer’s own application page. No reposts and no middlemen between you and the team that’s hiring.</p></div>
            <div class="demo" aria-hidden="true">
              <svg class="ed-path" viewBox="0 0 600 220" preserveAspectRatio="none"><path d="M228 120 C 300 120, 300 66, 372 66"/></svg>
              <div class="ed-card"><b>Firmware Developer</b><span>Hyderabad · 2–4 years</span><span class="mini pri">Apply on employer site ↗</span></div>
              <div class="ed-win"><div class="he-bar"><i></i><i></i><i></i><span>Employer careers page</span></div><div class="he-b"><b>Firmware Developer</b><span>Your application goes to the hiring team.</span><span class="he-btn">Submit application</span></div></div>
            </div>
          </div>
        </article>
      </div>
    </div>
  </section>

  <section class="peach" aria-labelledby="peach-title">
    <div class="wrap pe-g">
      <div class="pe-c" data-rv>
        <h2 id="peach-title">Software, and chips.</h2>
        <p>We follow software roles, and VLSI, embedded, analog and hardware roles too, so ECE graduates get a real list.</p>
        <div class="pe-two">
          <div><h3>Software &amp; IT</h3><p>Backend, frontend, mobile, data, ML, DevOps and QA.</p></div>
          <div><h3>Electronics (ECE)</h3><p>VLSI, ASIC, embedded, firmware, analog and hardware.</p></div>
        </div>
        <a class="btn dk" data-mag href="/signup"><span class="roll"><span data-t="Browse both fields">Browse both fields</span></span></a>
      </div>
      <div class="chip-w" id="chipW" aria-hidden="true">
        <div class="chip" id="chip">
          <div class="c-sh"></div><div class="c-bot"></div>
          ${chipSides}
          <div class="c-top"><div class="die"><span>naukri</span><b>24x7</b></div></div>
        </div>
      </div>
    </div>
  </section>

  <section class="roles" id="roles" aria-labelledby="roles-title">
    <div class="wrap roles-h" data-rv>
      <div><h2 id="roles-title">Search by role, skill or city.</h2><p>Start from a role you know. Each one opens a search you can narrow down.</p></div>
      <div class="arrows"><button class="arw" id="prev" type="button" aria-label="Previous roles"><svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M19 12H5M11 18l-6-6 6-6"/></svg></button><button class="arw" id="next" type="button" aria-label="Next roles"><svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12h14M13 6l6 6-6 6"/></svg></button></div>
    </div>
    <div class="car" id="car" tabindex="0" aria-label="Role searches. Drag, swipe or use the arrow keys.">${renderCarousel()}</div>
  </section>

  <section class="faq" id="faq" aria-labelledby="faq-title">
    <div class="wrap faq-g">
      <div data-rv><h2 id="faq-title">Questions, answered.</h2><p>Anything else? Write to <a href="mailto:privacy@naukri247.tech">privacy@naukri247.tech</a>.</p></div>
      <div data-rv style="--d:1">
        <details open><summary>Where do the jobs come from?<span class="pm" aria-hidden="true"></span></summary><p>From company career sites and the hiring systems they use, such as Greenhouse, Workday and Keka. We don’t copy jobs from LinkedIn, Indeed or Naukri.</p></details>
        <details><summary>How fresh is the list?<span class="pm" aria-hidden="true"></span></summary><p>We check employers about three times a day. When an employer takes a job down, we hide it once we confirm it has closed.</p></details>
        <details><summary>Do I apply through naukri24x7?<span class="pm" aria-hidden="true"></span></summary><p>No. Every job links to the employer’s own application page, so your application goes straight to the team that’s hiring.</p></details>
        <details><summary>How does For you rank jobs?<span class="pm" aria-hidden="true"></span></summary><p>It compares each job with your skills, years, places and job types, gives a match score and shows the reasons. You can remove any filter or save your own default.</p></details>
        <details><summary>Who is it for?<span class="pm" aria-hidden="true"></span></summary><p>Students, freshers and working engineers looking for software or electronics roles in India, including remote roles open to India.</p></details>
        <details><summary>What happens to my data?<span class="pm" aria-hidden="true"></span></summary><p>Your profile is used to rank jobs for you. The privacy notice explains what we store, where it’s kept and how to delete your account.</p></details>
      </div>
    </div>
  </section>

  <section class="end" aria-labelledby="landing-close">
    <div class="wrap" data-rv>
      <h2 id="landing-close">Your next role is already posted.</h2>
      <p>Make your profile once. We’ll keep the list fresh.</p>
      <div class="cta">
        <a class="btn pri" data-mag href="/signup"><span class="roll"><span data-t="Get my matches">Get my matches</span></span><span class="ico">${ARROW_SVG}${ARROW_SVG}</span></a>
        <a class="btn gho" data-mag href="/signin"><span class="roll"><span data-t="Sign in">Sign in</span></span></a>
      </div>
    </div>
  </section>`;
}

const FY_JSON = JSON.stringify(EXAMPLE_FOR_YOU).replaceAll("<", "\\u003c");

export const LANDING_SCRIPT = `(function(){
var root=document.documentElement;
var home=document.querySelector(".landing-page");
if(!home)return;
function start(){
root.classList.add("js");
var $=function(s,r){return(r||document).querySelector(s);};
var $$=function(s,r){return Array.prototype.slice.call((r||document).querySelectorAll(s));};
var RM=matchMedia("(prefers-reduced-motion: reduce)");
var FINE=matchMedia("(pointer: fine)");
var clamp=function(v,a,b){return Math.min(b,Math.max(a,v));};
var lerp=function(a,b,t){return a+(b-a)*t;};
var ease=function(t){return t<.5?4*t*t*t:1-Math.pow(-2*t+2,3)/2;};
var seg=function(p,a,b){return clamp((p-a)/(b-a),0,1);};
var esc=function(s){return String(s).replace(/&/g,"&amp;").replace(/</g,"&lt;").replace(/>/g,"&gt;");};

/* header + mobile sheet */
var hd=$("#hd"),menuD=$("#hdMenu");
var hdScroll=function(){if(hd)hd.classList.toggle("on",scrollY>8);};
hdScroll();
if(menuD){
  menuD.addEventListener("toggle",function(){if(hd)hd.classList.toggle("open",menuD.open);});
  $$("a",menuD).forEach(function(a){a.addEventListener("click",function(){menuD.open=false;});});
  document.addEventListener("keydown",function(e){if(e.key==="Escape"&&menuD.open){menuD.open=false;var sm=$("summary",menuD);if(sm)sm.focus();}});
}

/* buttons */
$$(".btn").forEach(function(b){
  b.addEventListener("pointermove",function(e){
    var r=b.getBoundingClientRect(),x=e.clientX-r.left,y=e.clientY-r.top;
    b.style.setProperty("--px",x+"px");b.style.setProperty("--py",y+"px");
    if(FINE.matches&&!RM.matches&&b.hasAttribute("data-mag")){
      b.style.setProperty("--mx",((x-r.width/2)*.16).toFixed(1)+"px");
      b.style.setProperty("--my",((y-r.height/2)*.3).toFixed(1)+"px");
    }
  });
  b.addEventListener("pointerleave",function(){b.style.setProperty("--mx","0px");b.style.setProperty("--my","0px");});
});

/* product window list + pane */
var FY=${FY_JSON};
var CHK=${JSON.stringify(CHECK_SVG)};
var list=$("#list"),pane=$("#pane");
if(list&&pane){
  list.addEventListener("click",function(e){
    var b=e.target&&e.target.closest?e.target.closest(".fy"):null;
    if(!b)return;
    var sel=+b.getAttribute("data-i");
    $$(".fy",list).forEach(function(x,i){x.classList.toggle("on",i===sel);});
    var j=FY[sel];if(!j)return;
    pane.innerHTML='<div class="pn"><span class="co">'+esc(j.c)+'</span><h4>'+esc(j.t)+'</h4><span class="me">'+esc(j.l)+' · '+esc(j.y)+' · Full-time</span><div class="pn-a"><span class="mini pri">Apply on employer site ↗</span><span class="mini gho">Save</span></div><p class="pn-h">Why this job</p><ul>'+j.why.map(function(w){return'<li>'+CHK+esc(w)+'</li>';}).join("")+'</ul><p class="pn-h">Skills</p><div class="sk">'+j.ok.map(function(k){return'<span class="ok">'+CHK+esc(k)+'</span>';}).join("")+j.no.map(function(k){return'<span class="no">'+esc(k)+'</span>';}).join("")+'</div><p class="pn-h">About the role</p><p class="ab">'+esc(j.ab)+'</p></div>';
  });
}

/* reveal + counters */
var fmt=new Intl.NumberFormat("en-IN");
var count=function(el){
  var raw=el.getAttribute("data-n");
  if(!raw)return;
  var n=+raw;
  if(!Number.isFinite(n))return;
  if(RM.matches){el.textContent=fmt.format(n);return;}
  var t0=performance.now(),D=1400;
  var f=function(t){
    var latest=el.getAttribute("data-n");
    if(latest)n=+latest;
    var k=clamp((t-t0)/D,0,1);
    el.textContent=fmt.format(Math.round(n*(1-Math.pow(1-k,4))));
    if(k<1)requestAnimationFrame(f);
  };
  requestAnimationFrame(f);
};
var io=new IntersectionObserver(function(es){
  es.forEach(function(e){
    if(!e.isIntersecting)return;
    e.target.classList.add("in");
    $$("[data-n]",e.target).forEach(count);
    io.unobserve(e.target);
  });
},{rootMargin:"0px 0px -8% 0px"});
$$("[data-rv]").forEach(function(el){io.observe(el);});
var win=$("#win");
if(win){
  if(RM.matches){win.classList.add("in");}
  else{
    win.classList.remove("in");
    var winIO=new IntersectionObserver(function(es){if(es[0]&&es[0].isIntersecting){win.classList.add("in");winIO.disconnect();}},{threshold:.25});
    winIO.observe(win);
  }
}

/* ring */
var stage=$("#stage"),ring=$("#ring"),cards=ring?$$(".jc",ring):[],N=cards.length;
var R=900,ang=0,vel=0,drag=false,lastX=0,slow=1,front=-1,back=[];
var TILT=7;
var sizeRing=function(){
  if(!stage||!ring)return;
  var w=innerWidth,cw=w<600?236:w<1000?270:300,gap=w<600?22:34;
  R=Math.round(N*(cw+gap)/(2*Math.PI));
  ring.style.top=Math.round(stage.clientHeight*.56-R*Math.sin(TILT*Math.PI/180))+"px";
  stage.style.setProperty("--cw",cw+"px");
  stage.style.setProperty("--R",R+"px");
  stage.style.setProperty("--P",(w<600?1250:w<1000?1600:2000)+"px");
};
var ringFrame=function(){
  if(!ring||!N)return;
  var auto=RM.matches?0:-.07;
  if(!drag){vel*=.94;ang+=vel+auto*slow;}
  ring.style.transform="translateZ("+(-R)+"px) rotateX(-"+TILT+"deg) rotateY("+ang.toFixed(2)+"deg)";
  var best=-2,bi=0;
  for(var i=0;i<N;i++){
    var c=Math.cos((ang+i*360/N)*Math.PI/180);
    cards[i].style.opacity=(c>0?.32+.68*c:.1+.22*(1+c)).toFixed(3);
    var b=c<0;
    if(back[i]!==b){cards[i].classList.toggle("bk",b);back[i]=b;}
    if(c>best){best=c;bi=i;}
  }
  if(bi!==front){if(front>=0)cards[front].classList.remove("fr");cards[bi].classList.add("fr");front=bi;}
};
if(stage){
  stage.addEventListener("pointerdown",function(e){drag=true;lastX=e.clientX;vel=0;stage.setPointerCapture(e.pointerId);stage.classList.add("drag");});
  stage.addEventListener("pointermove",function(e){if(!drag)return;var dx=e.clientX-lastX;lastX=e.clientX;var d=dx*(innerWidth<600?.32:.16);ang+=d;vel=d;});
  var ringEnd=function(){drag=false;stage.classList.remove("drag");};
  stage.addEventListener("pointerup",ringEnd);stage.addEventListener("pointercancel",ringEnd);
  stage.addEventListener("pointerenter",function(e){if(e.pointerType==="mouse")slow=.25;});
  stage.addEventListener("pointerleave",function(){slow=1;});
}

/* particle field */
var cv=$("#field"),cx=cv?cv.getContext("2d"):null,W=0,H=0,P=[],mxT=0,myT=0,mx=0,my=0;
var fieldColors=function(){
  var light=root.getAttribute("data-theme")==="light";
  return light?{o:"#9a3412",d:"#5c5c66"}:{o:"#ff7438",d:"#f4f4f5"};
};
var drawField=function(t){
  if(!cx||!W||!H)return;
  mx+=(mxT-mx)*.04;my+=(myT-my)*.04;
  cx.clearRect(0,0,W,H);
  var rot=t*.00006+mx*.5,tl=.34+my*.2,cs=Math.cos(rot),sn=Math.sin(rot),ct=Math.cos(tl),st=Math.sin(tl),sc=Math.min(W,1500)*.5,ox=W/2,oy=H*.7;
  var col=fieldColors();
  for(var i=0;i<P.length;i++){
    var p=P[i],x=p.x*cs-p.z*sn,z=p.x*sn+p.z*cs,y2=p.y*ct-z*st,z2=p.y*st+z*ct,f=2.8/(2.8+z2),X=ox+x*sc*f,Y=oy+y2*sc*f;
    if(X<-6||X>W+6||Y<-6||Y>H+6)continue;
    cx.globalAlpha=clamp((f-.5)*1.05,.05,.85)*(p.o?1:.5);
    cx.fillStyle=p.o?col.o:col.d;
    cx.beginPath();cx.arc(X,Y,Math.min(3.6,p.s*f*1.15),0,6.283);cx.fill();
  }
  cx.globalAlpha=1;
};
var sizeField=function(){
  if(!cv||!cx)return;
  var d=Math.min(2,devicePixelRatio||1);
  W=cv.clientWidth;H=cv.clientHeight;cv.width=W*d;cv.height=H*d;cx.setTransform(d,0,0,d,0,0);
  var n=W<700?150:360;
  P=[];
  for(var i=0;i<n;i++){var a=Math.random()*6.283,r=.2+Math.pow(Math.random(),.55)*1.6;P.push({x:Math.cos(a)*r,z:Math.sin(a)*r,y:(Math.random()-.5)*(1.1-r*.35),o:Math.random()<.16,s:.5+Math.random()*1.1});}
  drawField(0);
};
if(FINE.matches)addEventListener("pointermove",function(e){mxT=e.clientX/innerWidth-.5;myT=e.clientY/innerHeight-.5;},{passive:true});

/* product window tilt */
var winWrap=$("#winWrap");
var tiltWin=function(){
  if(!win||!winWrap)return;
  if(RM.matches){win.style.transform="";return;}
  var r=winWrap.getBoundingClientRect(),vh=innerHeight,p=ease(clamp((vh-r.top)/(vh*.85),0,1)),q=1-p;
  win.style.transform="rotateX("+(q*16).toFixed(2)+"deg) rotateY("+(-q*16).toFixed(2)+"deg) translateY("+(q*70).toFixed(1)+"px) scale("+(.92+.08*p).toFixed(3)+")";
};

/* how stage */
var how=$("#how"),hs=$("#hstage"),hb=$("#hbox"),steps=$$("#steps li"),hc=[0,1,2,3].map(function(i){return $("#hc"+i);}),hbadge=$("#hbadge"),hlist=$("#hlist"),hemp=$("#hemp"),hcur=$("#hcur"),happ=$("#happ"),hring=$("#hring"),hsrc1=$("#hsrc1");
var SRC=[0, 146, 292],FROM=[0, 1, 2, 0],TO=[[0, 88],[0, 164],[220, 164],[220, 88]];
var mqS=matchMedia("(max-width:900px),(max-height:680px)");
var hp=-1;
var PH=["collect","merge","match","apply"];
var setHow=function(p){
  if(!hs||!hb||Math.abs(p-hp)<.0005)return;
  hp=p;
  for(var i=0;i<4;i++){
    var a=ease(seg(p,.02+i*.035,.14+i*.035));
    var x=lerp(SRC[FROM[i]]-36,TO[i][0],a),y=lerp(0,TO[i][1],a),o=a,s=lerp(.55,1,a);
    var m=ease(seg(p,.27,.45));
    if(i===1||i===2)x=lerp(x,110,m);
    if(i===2){o*=1-seg(p,.38,.47);s*=1-.08*m;}
    if(i===0||i===3){o*=(1-.6*seg(p,.27,.4))*(1-seg(p,.5,.58));}
    if(i===1&&hc[1]){
      var k=ease(seg(p,.5,.7));
      x=lerp(x,12,k);y=lerp(y,294,k);
      hc[1].style.width=lerp(200, 396, k).toFixed(1)+"px";
      hc[1].style.setProperty("--x",ease(seg(p,.6,.7)).toFixed(3));
    }
    if(hc[i]){hc[i].style.opacity=o.toFixed(3);hc[i].style.transform="translate("+x.toFixed(1)+"px,"+y.toFixed(1)+"px) scale("+s.toFixed(3)+")";}
  }
  if(hsrc1)hsrc1.textContent=p>.45?"2 sources":"Workday";
  if(hbadge){hbadge.style.opacity=(seg(p,.41,.47)*(1-seg(p,.52,.56))).toFixed(3);hbadge.style.transform="translate(140px,"+lerp(150, 128, ease(seg(p,.41,.47))).toFixed(1)+"px)";}
  if(hlist){hlist.style.opacity=seg(p,.48,.56).toFixed(3);hlist.style.transform="translateY("+(252+(1-ease(seg(p,.48,.58)))*24).toFixed(1)+"px)";hlist.style.top="0";}
  if(hring)hring.style.strokeDasharray=(91*ease(seg(p,.6,.74))).toFixed(1)+" 100";
  var ck=seg(p,.88,.9)-seg(p,.9,.92);
  if(happ){happ.style.opacity=seg(p,.75,.8).toFixed(3);happ.style.transform="scale("+(1-ck*.12).toFixed(3)+")";}
  var c=ease(seg(p,.79,.88));
  if(hcur){hcur.style.opacity=(seg(p,.77,.8)*(1-seg(p,.96,1))).toFixed(3);hcur.style.transform="translate("+lerp(400, 352, c).toFixed(1)+"px,"+lerp(480, 322, c).toFixed(1)+"px) scale("+(1-ck*.2).toFixed(3)+")";}
  var e=ease(seg(p,.9,.98));
  if(hemp){hemp.style.opacity=e.toFixed(3);hemp.style.transform="translate(60px,"+lerp(110,40,e).toFixed(1)+"px) scale("+lerp(.94,1,e).toFixed(3)+")";}
  var idx=Math.min(3,Math.floor(p*4));
  hs.setAttribute("data-how-phase",PH[idx]||"collect");
  steps.forEach(function(li,i){
    li.classList.toggle("on",i===idx);
    li.style.setProperty("--f",seg(p,i/4,(i+1)/4).toFixed(3));
    var btn=$(".step-btn",li);
    if(btn)btn.setAttribute("aria-pressed",String(i===idx));
  });
};
var sizeStage=function(){if(hb&&hs)hb.style.setProperty("--k",((hs.clientWidth-56)/420).toFixed(4));};
if(hs&&"ResizeObserver" in window)new ResizeObserver(sizeStage).observe(hs);
var howScroll=function(){
  if(!how||mqS.matches||RM.matches)return;
  var r=how.getBoundingClientRect();
  setHow(clamp(-r.top/Math.max(1,r.height-innerHeight),0,1));
};
var auto0=0,howVis=false,holdTill=0,LOOP=10000;
var howAuto=function(t){
  if(!mqS.matches||RM.matches||!howVis||t<holdTill)return;
  if(!auto0)auto0=t;
  var k=((t-auto0)%LOOP)/LOOP;
  setHow(Math.min(1,k*1.12));
};
steps.forEach(function(li,i){
  var btn=$(".step-btn",li)||li;
  btn.addEventListener("click",function(){
    var target=(i+.9)/4;
    if(mqS.matches||RM.matches){
      setHow(target);holdTill=performance.now()+5000;auto0=performance.now()-target/1.12*LOOP;
    }else if(how){
      var r=how.getBoundingClientRect(),top=scrollY+r.top;
      scrollTo({top:top+target*(r.height-innerHeight),behavior:"smooth"});
    }
  });
});
if(RM.matches)setHow(.74);else setHow(0);

/* fresher switch */
var sw=$("#sw"),frl=$("#frl"),swUser=false;
if(sw&&frl){
  var setSw=function(v){sw.setAttribute("aria-checked",String(v));frl.classList.toggle("on",v);};
  sw.addEventListener("click",function(){swUser=true;setSw(sw.getAttribute("aria-checked")!=="true");});
  setInterval(function(){var bx=sw.closest(".bx");if(!swUser&&!RM.matches&&!document.hidden&&bx&&bx.classList.contains("in"))setSw(sw.getAttribute("aria-checked")!=="true");},2800);
}

/* years */
var y1=$("#y1"),y2=$("#y2"),yb=$("#yb"),yo=$("#yo"),yr=$("#yr");
if(y1&&y2&&yb&&yo&&yr){
  var years=function(src){
    var a=+y1.value,b=+y2.value;
    if(a>b){if(src===y1){b=a;y2.value=String(b);}else{a=b;y1.value=String(a);}}
    yb.style.left=(a*10)+"%";yb.style.width=Math.max((b-a)*10,1.5)+"%";
    var ok=a<=7&&b>=4,lab=a===b?(a>=10?"10+":String(a)):(b>=10?a+"+":a+"–"+b);
    yo.textContent=ok?lab+" years overlaps 4–7. It matches.":lab+" years doesn’t overlap 4–7.";
    yo.classList.toggle("no",!ok);yr.classList.toggle("no",!ok);
  };
  y1.addEventListener("input",function(){years(y1);});y2.addEventListener("input",function(){years(y2);});years(y1);
}

/* resume loop */
var rs=$("#rs");
if(rs){
  var rsPlay=function(){
    if(RM.matches){rs.classList.add("go");return;}
    var bx=rs.closest(".bx");
    if(!bx||!bx.classList.contains("in")||document.hidden)return;
    rs.classList.remove("go");void rs.offsetWidth;rs.classList.add("go");
  };
  setTimeout(rsPlay,600);setInterval(rsPlay,6500);
}

/* bento glare + tilt */
if(FINE.matches&&!RM.matches)$$(".bx").forEach(function(b){
  b.addEventListener("pointermove",function(e){
    var r=b.getBoundingClientRect(),x=(e.clientX-r.left)/r.width,y=(e.clientY-r.top)/r.height;
    b.style.setProperty("--gx",(x*100).toFixed(1)+"%");b.style.setProperty("--gy",(y*100).toFixed(1)+"%");
    if(b.hasAttribute("data-tilt")){
      b.style.setProperty("--rx",((.5-y)*6).toFixed(2)+"deg");
      b.style.setProperty("--ry",((x-.5)*7).toFixed(2)+"deg");
    }
  });
  b.addEventListener("pointerleave",function(){b.style.setProperty("--rx","0deg");b.style.setProperty("--ry","0deg");});
});

/* chip */
var chip=$("#chip"),chipW=$("#chipW"),cz=0,cpx=0,cpy=0,cpxT=0,cpyT=0,chipVis=false;
if(chip&&chipW){
  var peach=$(".peach");
  if(peach)peach.addEventListener("pointermove",function(e){
    var r=chipW.getBoundingClientRect();
    cpxT=clamp((e.clientX-r.left)/r.width-.5,-.6,.6);
    cpyT=clamp((e.clientY-r.top)/r.height-.5,-.6,.6);
  });
}
var chipFrame=function(){
  if(!chip)return;
  cz+=RM.matches?0:.18;cpx+=(cpxT-cpx)*.05;cpy+=(cpyT-cpy)*.05;
  chip.style.transform="rotateX("+(56-cpy*18).toFixed(2)+"deg) rotateY("+(cpx*16).toFixed(2)+"deg) rotateZ("+cz.toFixed(2)+"deg)";
};

/* role carousel */
var car=$("#car");
if(car){
  var capId=null,dragClick=null,cx0=0,sl0=0,cvx=0,lx=0,coast=0;
  car.addEventListener("pointerdown",function(e){
    dragClick=null;
    cancelAnimationFrame(coast);
    car.classList.remove("drag");
    if(e.pointerType!=="mouse"||e.button!==0)return;
    capId=e.pointerId;cx0=lx=e.clientX;sl0=car.scrollLeft;cvx=0;
    e.target.setPointerCapture(capId);
  });
  car.addEventListener("pointermove",function(e){
    if(e.pointerId!==capId)return;
    var dx=e.clientX-cx0;
    if(Math.abs(dx)>5)car.classList.add("drag");
    if(car.classList.contains("drag")){car.scrollLeft=sl0-dx;cvx=e.clientX-lx;lx=e.clientX;}
  });
  var carEnd=function(e){
    if(e.pointerId!==capId)return;
    capId=null;
    if(!car.classList.contains("drag"))return;
    if(e.type!=="pointerup"){car.classList.remove("drag");return;}
    dragClick=e.pointerId;
    setTimeout(function(){dragClick=null;},0);
    var v=-cvx;
    var step=function(){
      if(Math.abs(v)<.6){car.classList.remove("drag");return;}
      car.scrollLeft+=v;v*=.93;coast=requestAnimationFrame(step);
    };
    coast=requestAnimationFrame(step);
  };
  car.addEventListener("pointerup",carEnd);car.addEventListener("pointercancel",carEnd);
  car.addEventListener("click",function(e){
    if(dragClick===null||!e.detail||e.pointerId!==dragClick)return;
    dragClick=null;e.preventDefault();e.stopPropagation();
  },true);
  var stepW=function(){var c=$(".rc",car);return c?c.getBoundingClientRect().width+24:300;};
  var prev=$("#prev"),next=$("#next");
  if(prev)prev.addEventListener("click",function(){car.scrollBy({left:-stepW(),behavior:RM.matches?"auto":"smooth"});});
  if(next)next.addEventListener("click",function(){car.scrollBy({left:stepW(),behavior:RM.matches?"auto":"smooth"});});
  car.addEventListener("keydown",function(e){if(e.key==="ArrowRight"){e.preventDefault();car.scrollBy({left:stepW(),behavior:RM.matches?"auto":"smooth"});}if(e.key==="ArrowLeft"){e.preventDefault();car.scrollBy({left:-stepW(),behavior:RM.matches?"auto":"smooth"});}});
}

/* giant wordmark light */
var giant=$("#giant"),ft=$("#ft");
if(giant&&ft)ft.addEventListener("pointermove",function(e){var r=giant.getBoundingClientRect();giant.style.setProperty("--gx",(e.clientX-r.left)+"px");giant.style.setProperty("--gy",(e.clientY-r.top)+"px");});

/* loops + listeners */
var hero=$("#hero"),heroVis=true;
var rafId=0;
var needsAnim=function(){
  if(document.hidden)return false;
  var heroActive=heroVis&&(!RM.matches||drag||Math.abs(vel)>.01);
  var chipActive=chipVis&&!RM.matches;
  var howActive=mqS.matches&&!RM.matches&&howVis;
  return heroActive||chipActive||howActive;
};
var wake=function(){if(!rafId&&needsAnim())rafId=requestAnimationFrame(loop);};
var loop=function(t){
  rafId=0;
  if(document.hidden)return;
  if(heroVis){ringFrame();if(!RM.matches)drawField(t);}
  if(chipVis&&!RM.matches)chipFrame();
  howAuto(t);
  if(needsAnim())rafId=requestAnimationFrame(loop);
};
if(hero)new IntersectionObserver(function(es){heroVis=!!(es[0]&&es[0].isIntersecting);wake();}).observe(hero);
if(chipW)new IntersectionObserver(function(es){chipVis=!!(es[0]&&es[0].isIntersecting);wake();}).observe(chipW);
if(hs)new IntersectionObserver(function(es){howVis=!!(es[0]&&es[0].isIntersecting);wake();},{threshold:.2}).observe(hs);
if(stage)stage.addEventListener("pointerdown",wake);
document.addEventListener("visibilitychange",function(){if(!document.hidden)wake();});
var sq=false;
var onScroll=function(){hdScroll();tiltWin();howScroll();};
addEventListener("scroll",function(){if(sq)return;sq=true;requestAnimationFrame(function(){sq=false;onScroll();});},{passive:true});
var onResize=function(){sizeRing();sizeField();sizeStage();hp=-1;onScroll();if(RM.matches)setHow(.74);else if(mqS.matches)setHow(0);wake();};
addEventListener("resize",onResize,{passive:true});
RM.addEventListener("change",function(){hp=-1;if(RM.matches){setHow(.74);if(win)win.style.transform="";drawField(0);}else onResize();});
mqS.addEventListener("change",function(){hp=-1;onResize();});
new MutationObserver(function(){if(RM.matches)drawField(0);}).observe(root,{attributes:true,attributeFilter:["data-theme"]});

sizeRing();sizeField();sizeStage();ringFrame();chipFrame();onScroll();
wake();
}
requestAnimationFrame(function(){requestAnimationFrame(start);});
})();`;
