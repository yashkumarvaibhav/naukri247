// Sent as a nonce-bound same-origin script. All personal state stays in memory for this page.
const SECTIONS: [string, string][] = [["basics","Basics & summary"],["education","Education"],["experience","Experience"],["projects","Projects"],["skills","Skills"],["achievements","Achievements"],["certifications","Certifications"],["publications","Publications"],["availability","Availability"],["preferences","Work preferences"]];
const LINK_LABELS = ["LinkedIn","GitHub","Portfolio","LeetCode","Codeforces","Code360","Kaggle","HackerRank","CodeChef","Stack Overflow","Medium","Behance","Dribbble"];

// The page frame is drawn by the server so layout, rail and headings paint before any API call returns.
const PROFILE_FRAME = `<div class="profile-top"><h1 class="page-title">Build your profile</h1><p id="profile-save-state" role="status">Loading your profile…</p></div>`
  + `<div class="profile-shell"><aside class="profile-rail" aria-label="Profile tools"><section class="profile-completion" aria-label="Profile completion"><strong>Profile completion</strong><div class="profile-meter" aria-hidden="true"><i></i></div></section>`
  + `<nav class="profile-sections" aria-label="Profile sections">${SECTIONS.map(([, title]) => `<button type="button" class="btn" disabled>${title.replace("&", "&amp;")}</button>`).join("")}</nav>`
  + `<section class="profile-resume" aria-label="Resume"><span class="btn primary" aria-disabled="true">Upload resume</span><button type="button" class="btn" disabled>Start from scratch</button><p class="meta">PDF or Word (.docx), up to 2 MB</p></section></aside>`
  + `<div class="profile-viewbar" role="group" aria-label="Profile view"><button type="button" class="btn tiny" aria-pressed="true" disabled>Edit</button><button type="button" class="btn tiny" aria-pressed="false" disabled>Preview</button></div>`
  + `<div class="profile-main"><div class="profile-section profile-skeleton" aria-hidden="true"><i></i><i></i><i></i><i></i><i></i><i></i></div></div>`
  + `<aside class="profile-preview" aria-labelledby="profile-preview-heading"><h2 class="kicker" id="profile-preview-heading">Preview</h2><div class="profile-skeleton" aria-hidden="true"><i></i><i></i><i></i><i></i></div></aside></div>`;
const PROFILE_VIEW_FRAME = `<div class="profile-identity"><div class="profile-identity-copy"><h1 class="page-title" id="profile-identity-name">Your profile</h1><p id="profile-save-state" role="status">Loading your profile…</p></div></div>`
  + `<div class="profile-saved" aria-hidden="true"><div class="profile-saved-section profile-skeleton"><i></i><i></i><i></i></div><div class="profile-saved-section profile-skeleton"><i></i><i></i><i></i><i></i></div></div>`;
export const PROFILE_MAIN = `<section id="profile-editor" class="profile-app" aria-busy="true" data-view="edit" data-mode="editor">${PROFILE_FRAME}</section>`;
export const PROFILE_VIEW_MAIN = `<section id="profile-editor" class="profile-app" aria-busy="true" data-mode="saved">${PROFILE_VIEW_FRAME}</section>`;

type Field = [string, string, string?, string?];
const fields: Record<string, Field[]> = {
  basics: [["name","Full name"],["headline","Headline"],["city","Current city"],["contactEmail","Profile contact email","email"],["phone","Phone","tel"],["links","Profile links","profilelinks"]],
  education: [["institute","Institute"],["degree","Degree"],["branch","Branch"],["start","Start month","month"],["end","End / graduation month","month"],["expectedGraduation","Expected graduation","checkbox"],["grade","CGPA or percentage"],["coursework","Coursework (one per line)","lines"]],
  experience: [["company","Company"],["role","Role"],["type","Experience type","select","full_time:Full-time|internship:Internship|contract:Contract|freelance:Freelance"],["start","Start month","month"],["end","End month","month"],["ongoing","Currently working here","checkbox"],["location","Location"],["workMode","Work mode","select","remote:Remote|hybrid:Hybrid|onsite:Onsite"],["skills","Tech used","skills"],["bullets","Experience bullets (one per line)","lines"]],
  projects: [["title","Project title"],["oneLiner","One-line description","textarea"],["role","Your role"],["teamSize","Team size (1 for solo)","number"],["start","Start month","month"],["end","End month","month"],["links","Project links","links"],["skills","Tech stack","skills"],["bullets","Project bullets (one per line)","lines"]],
  achievements: [["title","Achievement"],["issuer","Awarded by"],["date","Date","date"],["description","Description","textarea"],["link","Link","url"]],
  certifications: [["title","Certification"],["issuer","Issuer"],["date","Issued on","date"],["expiry","Expires on","date"],["credentialId","Credential ID"],["description","Description","textarea"],["link","Credential link","url"]],
  publications: [["title","Publication title"],["publisher","Publisher"],["authors","Authors"],["date","Published on","date"],["description","Description","textarea"],["link","Publication link","url"]],
  availability: [["noticeDays","Notice period (days)","number"],["earliestJoining","Earliest joining date","date"],["graduation","Graduation date","date"]],
  preferences: [["roles","Target roles","roles"],["jobTypes","Job types","checks","full_time:Full-time|internship:Internship|contract:Contract|part_time:Part-time"],["workModes","Work modes","checks","remote:Remote|hybrid:Hybrid|onsite:Onsite"],["locations","Preferred locations (one per line)","lines"],["relocate","Open to relocate","checkbox"],["remoteIndia","Include remote roles open to India","checkbox"],["salaryMin","Expected annual salary minimum (INR)","number"],["salaryMax","Expected annual salary maximum (INR)","number"],["stipendMin","Expected monthly stipend minimum (INR)","number"],["companyTypes","Company types","checks","product:Product|services:Services|gcc:GCC|startup:Startup|consulting:Consulting"]],
};

// Helpers below are serialised into the page script with toString(), so each must be self-contained.

/** Review summary computed from the parser's per-section states (not from the API's message text). */
export function resumeReviewSummary(sections: Record<string, string> | null | undefined): string {
  const states = Object.values(sections || {});
  const empty = states.filter(state => state === "Empty").length;
  if (states.length === 0 || empty === states.length)
    return "We read the file but couldn't find clear sections. We've filled what we could — please check the empty parts.";
  return empty === 0
    ? `We filled all ${states.length} sections. Check each one before saving.`
    : `We filled ${states.length - empty} of ${states.length} sections. ${empty} ${empty === 1 ? "section is marked Empty and needs" : "sections are marked Empty and need"} your help.`;
}

/** Live mirror of the API's completion rule (Profiles.computed): 25% each for basics, background, 5+ skills, preferences. */
export function profileCompletion(profile: Record<string, any> | null | undefined): { checks: Record<string, boolean>; percent: number } {
  const p = profile || {};
  const text = (v: unknown) => typeof v === "string" && v.trim() !== "";
  const list = (v: unknown): any[] => Array.isArray(v) ? v : [];
  const b = p.basics || {}, pref = p.preferences || {};
  const checks: Record<string, boolean> = {
    basics: text(b.name) && text(b.headline) && text(b.city),
    background: list(p.education).some(e => text(e?.institute) && text(e?.degree))
      || list(p.experience).some(e => text(e?.company) && text(e?.role) && text(e?.type))
      || list(p.projects).some(e => text(e?.title) && text(e?.oneLiner)),
    skills: list(p.skills).length >= 5,
    preferences: list(pref.roles).length > 0 && list(pref.jobTypes).length > 0 && list(pref.workModes).length > 0
      && (pref.remoteIndia === true || list(pref.locations).some(text)),
  };
  return { checks, percent: Object.values(checks).filter(Boolean).length * 25 };
}

/** Returns the trimmed link when it is an http(s) URL the API accepts (java.net.URI rules), otherwise null. */
export function safeHttpUrl(value: unknown): string | null {
  if (typeof value !== "string") return null;
  const s = value.trim();
  if (s === "" || s.length > 2048 || /[\s"<>\\^`{|}[\]]/.test(s)) return null;
  const authority = /^https?:\/\/([^/?#]*)/i.exec(s)?.[1];
  if (authority === undefined || authority.includes("@")) return null;
  const host = authority.replace(/:\d{1,5}$/, "");
  if (!/^\d{1,3}(?:\.\d{1,3}){3}$/.test(host) && !/^(?:[a-z0-9](?:[a-z0-9-]*[a-z0-9])?\.)*[a-z](?:[a-z0-9-]*[a-z0-9])?\.?$/i.test(host)) return null;
  try { new URL(s); } catch { return null; }
  return s;
}

/** Suggests a profile-link label from the URL host ("" when there is no well-known match). */
export function suggestLinkLabel(value: unknown): string {
  if (typeof value !== "string" || value.trim() === "") return "";
  let host = "", path = "";
  try {
    const raw = value.trim();
    const url = new URL(/^[a-z][a-z0-9+.-]*:\/\//i.test(raw) ? raw : "https://" + raw);
    host = url.hostname.toLowerCase().replace(/^www\./, ""); path = url.pathname.toLowerCase();
  } catch { return ""; }
  const on = (domain: string) => host === domain || host.endsWith("." + domain);
  if (on("naukri.com") && path.startsWith("/code360")) return "Code360";
  const known: [string, string][] = [["linkedin.com","LinkedIn"],["github.com","GitHub"],["leetcode.com","LeetCode"],["leetcode.cn","LeetCode"],["codeforces.com","Codeforces"],["codingninjas.com","Code360"],["kaggle.com","Kaggle"],["hackerrank.com","HackerRank"],["codechef.com","CodeChef"],["stackoverflow.com","Stack Overflow"],["medium.com","Medium"],["behance.net","Behance"],["dribbble.com","Dribbble"]];
  for (const [domain, label] of known) if (on(domain)) return label;
  return "";
}

/** Links as saved: rows without a URL are dropped, values trimmed, a missing label falls back to the host. */
export function cleanLinks(links: unknown): { label: string; url: string }[] {
  const out: { label: string; url: string }[] = [];
  for (const link of Array.isArray(links) ? links : []) {
    if (!link || typeof link !== "object") continue;
    const url = typeof link.url === "string" ? link.url.trim() : "";
    if (url === "") continue;
    let label = typeof link.label === "string" ? link.label.trim() : "";
    if (label === "") { try { label = new URL(url).hostname.replace(/^www\./, ""); } catch { label = "Link"; } }
    out.push({ label: label.slice(0, 80), url });
  }
  return out.slice(0, 10);
}

/** Editor rows: saved links first, then empty LinkedIn / GitHub / Portfolio rows that are missing (max 10). */
export function withDefaultLinks(links: unknown): { label: string; url: string }[] {
  const list = (Array.isArray(links) ? links : []).filter(link => link && typeof link === "object").map(link => ({
    label: typeof link.label === "string" ? link.label : "", url: typeof link.url === "string" ? link.url : "",
  }));
  for (const label of ["LinkedIn", "GitHub", "Portfolio"])
    if (list.length < 10 && !list.some(link => link.label.trim().toLowerCase() === label.toLowerCase())) list.push({ label, url: "" });
  return list;
}

/** "2023-08", "2027-06" → "Aug 2023 – Jun 2027". */
export function formatPeriod(start: unknown, end: unknown, current = false, expected = false): string {
  const names = ["Jan","Feb","Mar","Apr","May","Jun","Jul","Aug","Sep","Oct","Nov","Dec"];
  const month = (v: unknown): string => {
    if (typeof v !== "string") return "";
    const m = /^(\d{4})-(\d{2})/.exec(v.trim());
    if (!m) return v.trim();
    const name = names[Number(m[2]) - 1];
    return name ? name + " " + m[1] : m[1]!;
  };
  const from = month(start), to = current ? "Present" : month(end);
  const range = from && to ? from + " – " + to : from || to;
  return range && expected && !current ? range + " (expected)" : range;
}

/** "2027-07-01" → "1 Jul 2027". */
export function formatDay(value: unknown): string {
  if (typeof value !== "string") return "";
  const m = /^(\d{4})-(\d{2})-(\d{2})/.exec(value.trim());
  const name = m ? ["Jan","Feb","Mar","Apr","May","Jun","Jul","Aug","Sep","Oct","Nov","Dec"][Number(m[2]) - 1] : undefined;
  return m && name ? Number(m[3]) + " " + name + " " + m[1] : value.trim();
}

// Serialized with the editor so both entry points use the same limits, request and messages.
export function resumeReader() {
  const resumeMessages:Record<string,string>={
    resume_wrong_type:"We can read PDF or Word (.docx) files. Please upload one of those, or fill your profile by hand.",
    resume_too_large:"That file is over 2 MB. Try exporting a smaller PDF, or fill your profile by hand.",
    resume_password:"This PDF is password-protected, so we can't read it. Upload an unlocked copy or fill your profile by hand.",
    resume_scanned:"This looks like a scanned image — there's no text we can read. Upload a PDF exported from Word/Docs/LaTeX, or fill your profile by hand.",
    resume_invalid:"We read the file but couldn't find clear sections. We've filled what we could — please check the empty parts.",
    resume_limit:"This file needs more resources than we can safely use. Try a shorter PDF, or fill your profile by hand.",
    resume_timeout:"Reading this file took too long. Try a simpler PDF, or fill your profile by hand.",
    resume_busy:"We're reading other resumes right now. Please try again in a moment.",
    resume_rate_limited:"You've reached the resume upload limit. Please wait before trying again.",
    resume_storage_disabled:"Private resume storage isn't available. Your profile can still be saved.",
    resume_copy_limit:"You have five private copies. Delete a copy before keeping another.",
    resume_storage_unavailable:"Your profile was saved, but we couldn't confirm the private copy. Check your copies before retrying.",
  };
  function resumeError(code:string,status:number):string{return resumeMessages[code]||(status===413?resumeMessages.resume_too_large!:"We couldn't read the resume right now. Try again, or fill your profile by hand.");}
  async function read(file:File,csrf:string,waiting:()=>void) {
    if(file.size>2097152)return {error:resumeMessages.resume_too_large!,status:413};
    waiting();
    const stopWaiting=window.naukri247Wait?.("READING YOUR RESUME");
    try {
      const response=await fetch("/api/profile/resume",{method:"POST",credentials:"same-origin",cache:"no-store",headers:{"Content-Type":"application/octet-stream","X-CSRF-Token":csrf},body:file});
      const data=await response.json().catch(()=>null) as Record<string,any>|null;
      if(!response.ok||!data?.profile||typeof data.profile!=="object"||Array.isArray(data.profile))
        return {error:resumeError(data?.code,response.status),status:response.status};
      return {data,status:response.status};
    } catch {return {error:resumeError("",503),status:503};}
    finally {stopWaiting?.();}
  }
  return {read,resumeError};
}

const helpers = { resumeReader, resumeReviewSummary, profileCompletion, safeHttpUrl, suggestLinkLabel, cleanLinks, withDefaultLinks, formatPeriod, formatDay };
type Helpers = typeof helpers;

function profileClient(schema: Record<string, Field[]>, sections: [string, string][], linkLabels: string[], frame: string, viewFrame: string, h: Helpers) {
  const {read,resumeError}=h.resumeReader();
  type Row=Record<string, any>;
  let root:HTMLElement|null=document.getElementById("profile-editor");
  let surface:"page"|"panel"="page",screen:"saved"|"editor"="saved",directEdit=false,returnToSaved=false,copiesLoaded=false;
  let savedProfile:Row|null=null,panelHost:HTMLElement|null=null,opener:HTMLElement|null=null,panelScroll=0,scrollMarked=false;
  const workspace=document.querySelector<HTMLElement>(".jobs-shell:not([data-panel-standalone])");
  let savedBody:HTMLElement|null=null, editorDialog:HTMLDialogElement|null=null, editorTrigger:HTMLElement|null=null;
  let editorLabel="", sectionOnly=false, newEntry=false;
  const RECHECK_MS=60000;
  let draft: Row | null=null, version=0, csrf="", sessionId="", busy=false, reading=false, dirty=false, conflicted=false, active="basics", generation=0;
  let lastCheck=0, checking=false, offline=false, firstLoad=true, view="edit", stats: Row | null=null, livePending=0;
  let resumeFile:File|null=null, imported:Row|null=null, original:Row|null=null, importMessage="", importError="", storageEnabled=false, keepCopy=false, copies:Row[]=[], copyVersion=0, originalDirty=false, copyNote="";
  const choices:Record<string,string>={};
  const autoLabel=new WeakSet<object>(), otherLabel=new WeakSet<object>();
  function clearImport():void{resumeFile=null;imported=null;original=null;keepCopy=false;copyVersion=0;importMessage="";importError="";}
  let catalog: {skills:{Name:string;Category:string;Aliases:string[]|null}[];roles:{id:string;name:string;domains:string[]}[]}={skills:[],roles:[]}, catalogReady=false;
  const groups="languages:Languages|frameworks:Frameworks / libraries|databases:Databases|cloud_devops:Cloud / DevOps|ml_ai:ML / AI|tools:Tools|concepts:Concepts|electronics:Electronics|certifications:Certifications|other:Other";
  const groupNames:Record<string,string>=Object.fromEntries(groups.split("|").map(g=>g.split(":")));
  const words:Record<string,string>={full_time:"Full-time",internship:"Internship",contract:"Contract",freelance:"Freelance",part_time:"Part-time",remote:"Remote",hybrid:"Hybrid",onsite:"Onsite",product:"Product",services:"Services",gcc:"GCC",startup:"Startup",consulting:"Consulting",beginner:"beginner",intermediate:"intermediate",advanced:"advanced"};
  const checkNames:[string,string][]=[["basics","Name, headline and city"],["background","Education, experience or a project"],["skills","At least 5 skills"],["preferences","Work preferences"]];
  const titleOf=(id:string)=>sections.find(s=>s[0]===id)?.[1]||id;
  function node<K extends keyof HTMLElementTagNameMap>(tag:K,text="",attrs:Record<string,string>={}):HTMLElementTagNameMap[K]{const n=document.createElement(tag);n.textContent=text;for(const [k,v]of Object.entries(attrs))n.setAttribute(k,v);return n;}
  function append(parent:Node|null|undefined,...children:(Node|null|undefined)[]):void{if(parent)for(const child of children)if(child)parent.appendChild(child);}
  function button(text:string,fn:()=>void,cls="btn tiny"):HTMLButtonElement{const b=node("button",text,{type:"button",class:cls});b.addEventListener("click",fn);return b;}
  function message(text:string):void{const m=root!.querySelector("#profile-message");if(m)m.textContent=text;}
  function saveState():string{return version?(dirty?"Unsaved changes":"Saved ✓"):"New draft · not saved";}
  function changed():void{dirty=true;const s=root!.querySelector("#profile-save-state");if(s)s.textContent="Unsaved changes";scheduleLive();}
  function scheduleLive():void{if(livePending)return;livePending=requestAnimationFrame(()=>{livePending=0;refreshLive();});}
  function prepare(profile:Row):Row{if(!profile.basics||typeof profile.basics!=="object")profile.basics={};profile.basics.links=h.withDefaultLinks(profile.basics.links);return profile;}
  function payload():Row{const p=structuredClone(draft!);p.basics={...(p.basics||{}),links:h.cleanLinks(p.basics?.links)};return p;}
  async function api(path:string,data?:unknown,method?:string):Promise<{status:number;data:Row}>{try{const r=await fetch(path,{method:method||(data?"PUT":"GET"),credentials:"same-origin",cache:"no-store",headers:data?{"Content-Type":"application/json","X-CSRF-Token":csrf}:{},body:data?JSON.stringify(data):undefined});let payload:Row={};try{payload=await r.json() as Row;}catch{/* Proxy limits may intentionally have no body. Preserve the HTTP status. */}return {status:r.status,data:payload};}catch{return {status:503,data:{code:"unavailable"}};}}
  function ended():void{removeEditorDialog();dirty=false;generation++;offline=false;view="edit";screen="saved";returnToSaved=false;directEdit=false;draft=null;savedProfile=null;stats=null;clearImport();copies=[];copiesLoaded=false;copyNote="";csrf="";catalog={skills:[],roles:[]};catalogReady=false;dialogName("Sign in to open your profile");if(surface==="panel"&&root){root.hidden=false;root.dataset.mode="saved";root.setAttribute("aria-busy","false");root.replaceChildren(node("h1","Sign in to open your profile",{id:"profile-identity-name"}),node("p","Your session has ended or this account is unavailable."),node("a","Sign in",{href:"/signin",class:"btn primary"}));syncPanelBar();return;}if(!root)return;root.hidden=false;root.dataset.view="edit";root.dataset.mode="editor";root.setAttribute("aria-busy","false");root.replaceChildren(node("h1","Sign in to open your profile"),node("p","Your session has ended or this account is unavailable."),node("a","Sign in",{href:"/signin",class:"btn primary"}));}
  function error(text:string):void{if(!root)return;dialogName("Your profile is taking a break");root.replaceChildren(node("h1","Your profile is taking a break",{id:"profile-identity-name"}),node("p",text),node("div","",{class:"profile-actions"}));const actions=root.lastElementChild!;append(actions,button("Try again",()=>{void load();},"btn primary"),node("a","Browse jobs",{href:"/jobs",class:"btn"}));root.setAttribute("aria-busy","false");syncPanelBar();}

  // ---- Read-only rendering shared by the live preview and the resume review ----
  function txt(v:unknown):string{return typeof v==="string"?v.trim():typeof v==="number"&&Number.isFinite(v)?String(v):"";}
  function filled(v:unknown):boolean{if(Array.isArray(v))return v.some(filled);if(v&&typeof v==="object")return Object.values(v).some(filled);if(typeof v==="string")return v.trim()!=="";if(typeof v==="number")return Number.isFinite(v);return v===true;}
  function joined(cls:string,...parts:unknown[]):HTMLElement|null{const t=parts.map(txt).filter(Boolean).join(" · ");return t?node("p",t,{class:cls}):null;}
  function strong(text:string):HTMLElement|null{if(!text)return null;const p=node("p","",{class:"entry-title"});append(p,node("strong",text));return p;}
  function anchor(label:string,url:unknown):HTMLAnchorElement|null{const safe=h.safeHttpUrl(url);if(!safe)return null;let text=label.trim();if(!text){try{text=new URL(safe).hostname.replace(/^www\./,"");}catch{text="Link";}}return node("a",text,{href:safe,target:"_blank",rel:"noopener noreferrer"});}
  function linkRow(links:unknown):HTMLElement|null{const list=(Array.isArray(links)?links:[]).map((l:Row)=>anchor(txt(l?.label),l?.url)).filter(Boolean);if(!list.length)return null;const p=node("p","",{class:"entry-links"});append(p,...list);return p;}
  function chipList(names:string[]):HTMLElement|null{if(!names.length)return null;const box=node("div","",{class:"chips"});for(const n of names)append(box,node("span",n,{class:"chip"}));return box;}
  function skillNames(list:unknown):string[]{return (Array.isArray(list)?list:[]).map((s:Row)=>txt(s?.name)).filter(Boolean);}
  function bulletList(items:unknown):HTMLElement|null{const list=(Array.isArray(items)?items:[]).map(txt).filter(Boolean);if(!list.length)return null;const ul=node("ul","",{class:"entry-bullets"});for(const item of list)append(ul,node("li",item));return ul;}
  function entry(key:string,e:Row):HTMLElement{
    const box=node("div","",{class:"entry"});
    if(key==="education"){const courses=(Array.isArray(e.coursework)?e.coursework:[]).map(txt).filter(Boolean);append(box,strong(txt(e.institute)),joined("entry-sub",e.degree,e.branch),joined("entry-meta",surface==="panel"?"":h.formatPeriod(e.start,e.end,false,e.expectedGraduation===true),txt(e.grade)?"Grade "+txt(e.grade):""),courses.length?node("p","Coursework: "+courses.join(", "),{class:"entry-meta"}):null);}
    else if(key==="experience"){append(box,strong(txt(e.company)||txt(e.role)),joined("entry-sub",txt(e.company)?e.role:"",words[e.type]||""),joined("entry-meta",surface==="panel"?"":h.formatPeriod(e.start,e.end,e.ongoing===true),e.location,words[e.workMode]||""),chipList(skillNames(e.skills)),bulletList(e.bullets));}
    else if(key==="projects"){const size=Number(e.teamSize);append(box,strong(txt(e.title)),txt(e.oneLiner)?node("p",txt(e.oneLiner),{class:"entry-sub"}):null,joined("entry-meta",e.role,size===1?"Solo":size>1?"Team of "+size:"",surface==="panel"?"":h.formatPeriod(e.start,e.end)),linkRow(e.links),chipList(skillNames(e.skills)),bulletList(e.bullets));}
    else{const day=(v:unknown,prefix="")=>{const d=h.formatDay(v);return d?prefix+d:"";};const meta=key==="certifications"?[e.issuer,day(e.date,"Issued "),day(e.expiry,"Expires ")]:key==="publications"?[e.publisher,e.authors,day(e.date)]:[e.issuer,day(e.date)];
      append(box,strong(txt(e.title)),joined("entry-meta",...meta),key==="certifications"&&txt(e.credentialId)?node("p","Credential ID "+txt(e.credentialId),{class:"entry-meta"}):null,txt(e.description)?node("p",txt(e.description),{class:"entry-text"}):null,linkRow([{label:key==="certifications"?"Credential":key==="publications"?"Read":"Link",url:e.link}]));}
    if(surface==="panel"){
      const date=key==="education"||key==="experience"||key==="projects"
        ? h.formatPeriod(e.start,e.end,e.ongoing===true,e.expectedGraduation===true) : h.formatDay(e.date);
      if(date)append(box,node("p",date,{class:"entry-period"}));
    }
    return box;
  }
  function skillsBlock(list:unknown):HTMLElement|null{
    const items=(Array.isArray(list)?list:[]).filter((s:Row)=>txt(s?.name));if(!items.length)return null;const box=node("div","",{class:"entry-skills"});
    for(const g of Object.keys(groupNames)){const inGroup=items.filter((s:Row)=>(groupNames[s.group]?s.group:"other")===g);if(!inGroup.length)continue;append(box,node("p",groupNames[g]!,{class:"entry-meta"}));const chips=node("div","",{class:"chips"});
      for(const s of inGroup){const years=Number(s.years);append(chips,node("span",txt(s.name)+(words[s.level]?" · "+words[s.level]:"")+(years>0?" · "+years+(years===1?" yr":" yrs"):""),{class:s.custom?"chip custom":"chip"}));}append(box,chips);}
    return box;
  }
  function facts(rows:[string,string][]):HTMLElement|null{const shown=rows.filter(([,v])=>v);if(!shown.length)return null;const dl=node("dl","",{class:"entry-facts"});for(const [k,v]of shown){const row=node("div");append(row,node("dt",k),node("dd",v));append(dl,row);}return dl;}
  function availabilityBlock(a:Row):HTMLElement|null{return facts([["Notice period",typeof a.noticeDays==="number"?a.noticeDays+" days":""],["Earliest joining",h.formatDay(a.earliestJoining)],["Graduation",h.formatDay(a.graduation)]]);}
  function preferencesBlock(p:Row):HTMLElement|null{
    const names=(v:unknown,map:(x:string)=>string)=>(Array.isArray(v)?v:[]).map(x=>map(String(x)).trim()).filter(Boolean).join(", ");
    const inr=new Intl.NumberFormat("en-IN"),amount=(v:unknown)=>typeof v==="number"&&v>0?"₹"+inr.format(v):"";
    const min=amount(p.salaryMin),max=amount(p.salaryMax),salary=min&&max?min+" – "+max+" a year":min?"From "+min+" a year":max?"Up to "+max+" a year":"";
    const where=[names(p.locations,x=>x),p.remoteIndia===true?"remote roles open to India":"",p.relocate===true?"open to relocate":""].filter(Boolean).join(" · ");
    return facts([["Roles",names(p.roles,id=>catalog.roles.find(r=>r.id===id)?.name||id.replaceAll("_"," "))],["Job types",names(p.jobTypes,x=>words[x]||x)],["Work modes",names(p.workModes,x=>words[x]||x)],["Locations",where],["Salary",salary],["Stipend",amount(p.stipendMin)?"From "+amount(p.stipendMin)+" a month":""],["Company types",names(p.companyTypes,x=>words[x]||x)]]);
  }
  function addPrompt(text:string,section:string,focus=""):HTMLElement{const b=button("",()=>{go(section);if(focus)root!.querySelector<HTMLElement>(focus)?.focus();},"preview-add");append(b,node("span","+ ",{"aria-hidden":"true"}),document.createTextNode(text));return b;}
  function basicsBlock(b:Row,preview:boolean):HTMLElement{
    const box=node("div","",{class:"entry entry-basics"}),name=txt(b.name);
    append(box,preview?(name?node("h3",name,{class:"preview-name"}):addPrompt("Add your name","basics","#profile-basics-name")):strong(name),txt(b.headline)?node("p",txt(b.headline),{class:"entry-sub"}):null,joined("entry-meta",b.city,b.contactEmail,b.phone),linkRow(b.links));
    return box;
  }
  function sectionBody(key:string,value:unknown):HTMLElement|null{
    if(key==="basics")return basicsBlock((value||{}) as Row,false);
    if(key==="summary")return txt(value)?node("p",txt(value),{class:"entry-text"}):null;
    if(key==="skills")return skillsBlock(value);
    if(key==="availability")return availabilityBlock((value||{}) as Row);
    if(key==="preferences")return preferencesBlock((value||{}) as Row);
    const items=(Array.isArray(value)?value:[]).filter(filled);if(!items.length)return null;
    const box=node("div","",{class:"entries"});for(const e of items)append(box,entry(key,e));return box;
  }
  function refreshLive():void{
    if(!draft)return;const p=draft;
    const doc=root!.querySelector(".preview-doc");
    if(doc){const out:Node[]=[basicsBlock(p.basics||{},true)];
      const add=(key:string,title:string,prompt:string,value:unknown,focus="")=>{const body=sectionBody(key,value);if(body){const s=node("section","",{class:"preview-section"});append(s,node("h4",title),body);out.push(s);}else out.push(addPrompt(prompt,key==="summary"?"basics":key,focus));};
      add("summary","Summary","Add a summary",p.summary,"#profile-main-summary");
      for(const [id,title]of sections)if(id!=="basics")add(id,title,"Add "+title.toLowerCase(),p[id]);
      doc.replaceChildren(...out);}
    const c=h.profileCompletion(p);
    const pct=root!.querySelector("#profile-completion-percent");if(pct)pct.textContent=c.percent+"% profile complete";
    const bar=root!.querySelector<HTMLElement>(".profile-meter i");if(bar)bar.style.width=c.percent+"%";
    const list=root!.querySelector(".profile-checklist");if(list){list.replaceChildren();for(const [k,label]of checkNames){const ok=!!c.checks[k];const li=node("li","",ok?{class:"done"}:{});append(li,node("span",ok?"✓":"○",{"aria-hidden":"true"}),node("span",ok?"Done: ":"To do: ",{class:"sr-only"}),document.createTextNode(label));append(list,li);}}
    root!.querySelectorAll<HTMLElement>(".nav-count").forEach(span=>{const id=span.dataset.section||"";const v=p[id];span.textContent=Array.isArray(v)?(v.filter(filled).length||"")+"":(id==="basics"?c.checks.basics:id==="preferences"?c.checks.preferences:filled(v))?"✓":"";});
  }

  // ---- Editors ----
  function field(parent:HTMLElement,obj:Row,spec:Field,path:string):void {
    const [key,label,kind="text",options=""]=spec;const id="profile-"+path+"-"+key;const wrap=node("div","",{class:"profile-field"});append(parent,wrap);
    if(kind==="skills"){skillEditor(wrap,obj,key,label,path);return;}
    if(kind==="profilelinks"){wrap.classList.add("profile-links-field");linkEditor(wrap,obj,key,label);return;}
    if(kind==="links"){repeat(wrap,obj,key,label,[["label","Label"],["url","URL","url"]],10,path);return;}
    if(kind==="checks"||kind==="roles"){
      const fs=node("fieldset");append(fs,node("legend",label));const selected=obj[key] as string[]||[];
      const opts=kind==="roles"?catalog.roles.map(r=>[r.id,r.name+" · "+(r.domains.length===2?"Both fields":r.domains[0]==="software_it"?"Software & IT":"Chips & Electronics")]):options.split("|").map(o=>o.split(":"));
      for(const [value,title]of opts){const l=node("label","",{class:"profile-check"});const c=node("input","",{type:"checkbox",value:value!});c.checked=selected.includes(value!);c.addEventListener("change",()=>{const list=(obj[key]||[])as string[];obj[key]=c.checked?[...list,value]:list.filter(v=>v!==value);changed();});append(l,c,document.createTextNode(title!));append(fs,l);}append(wrap,fs);return;
    }
    const labelNode=node("label",label,{for:id});append(wrap,labelNode);
    const input=kind==="textarea"||kind==="lines"?node("textarea"):kind==="select"?node("select"):node("input");input.id=id;input.name=id;input.setAttribute("autocomplete","off");
    if(input instanceof HTMLSelectElement){append(input,node("option","Not specified",{value:""}));for(const o of options.split("|")){const [v,t]=o.split(":");append(input,node("option",t!,{value:v!}));}}
    else if(input instanceof HTMLInputElement){input.type=kind; if(kind==="checkbox"){input.checked=!!obj[key];wrap.classList.add("profile-check");}if(kind==="number"){input.min="0";input.step=key==="experienceOverride"||key==="years"?"0.1":"1";if(key==="experienceOverride")input.max="80";}if(kind==="url")input.placeholder="https://";}
    if(!(input instanceof HTMLInputElement&&kind==="checkbox"))input.value=kind==="lines"?(obj[key]||[]).join("\n"):obj[key]??"";
    if(input instanceof HTMLTextAreaElement)input.rows=kind==="lines"?4:5;
    const max=key==="summary"?5000:kind==="url"?2048:kind==="textarea"?3000:kind==="lines"?30000:254;if(input instanceof HTMLInputElement||input instanceof HTMLTextAreaElement)input.maxLength=max;
    input.addEventListener("input",()=>{obj[key]=kind==="checkbox"?(input as HTMLInputElement).checked:kind==="number"?(input.value===""?null:Number(input.value)):kind==="lines"?(input.value===""?[]:input.value.split("\n")):input.value;if(key==="ongoing"&&(input as HTMLInputElement).checked){obj.end="";const end=parent.querySelector<HTMLInputElement>('input[name$="-end"]');if(end)end.value="";}changed();});append(wrap,input);
  }
  function linkEditor(parent:HTMLElement,obj:Row,key:string,title:string):void{
    const list=(Array.isArray(obj[key])?obj[key]:(obj[key]=[])) as Row[];const box=node("fieldset","",{class:"profile-links"});append(parent,box);
    const hints:Record<string,string>={LinkedIn:"https://linkedin.com/in/…",GitHub:"https://github.com/…",LeetCode:"https://leetcode.com/u/…",Codeforces:"https://codeforces.com/profile/…",Kaggle:"https://kaggle.com/…"};
    function draw(focusLast=false):void{
      box.replaceChildren(node("legend",title));
      list.forEach((link,i)=>{
        const row=node("div","",{class:"profile-link"}),urlId="profile-link-"+i+"-url";
        const preset=linkLabels.find(l=>l.toLowerCase()===txt(link.label).toLowerCase());
        const select=node("select","",{id:"profile-link-"+i+"-label","aria-label":"Label for link "+(i+1)});append(select,node("option","Choose a label",{value:""}));for(const l of linkLabels)append(select,node("option",l,{value:l}));append(select,node("option","Other",{value:"Other"}));
        select.value=preset||(txt(link.label)||otherLabel.has(link)?"Other":"");
        const custom=node("input","",{type:"text",id:"profile-link-"+i+"-custom",class:"link-custom","aria-label":"Custom label for link "+(i+1),placeholder:"Label, for example Blog",autocomplete:"off"});custom.maxLength=80;custom.value=select.value==="Other"?link.label||"":"";custom.hidden=select.value!=="Other";
        const urlBox=node("div","",{class:"link-url"}),urlLabel=node("label","",{for:urlId,class:"sr-only"});
        const url=node("input","",{type:"url",id:urlId,name:urlId,inputmode:"url",autocomplete:"off"});url.maxLength=2048;url.value=link.url||"";
        const hint=node("p","",{class:"field-hint",id:urlId+"-hint"});url.setAttribute("aria-describedby",hint.id);
        const remove=button("Remove",()=>{list.splice(i,1);changed();draw();});
        const names=()=>{const name=txt(link.label)||"Link";urlLabel.textContent=name+" URL";url.placeholder=hints[name]||"https://";remove.setAttribute("aria-label","Remove "+name+" link");};
        const check=(show:boolean)=>{const v=url.value.trim(),bad=v!==""&&!h.safeHttpUrl(v);url.setAttribute("aria-invalid",String(bad));if(!bad)hint.textContent="";else if(show)hint.textContent="Use a full link that starts with https://";};
        select.addEventListener("change",()=>{autoLabel.delete(link);if(select.value==="Other"){otherLabel.add(link);link.label="";custom.value="";custom.hidden=false;custom.focus();}else{otherLabel.delete(link);link.label=select.value;custom.hidden=true;}names();changed();});
        custom.addEventListener("input",()=>{autoLabel.delete(link);link.label=custom.value;names();changed();});
        url.addEventListener("input",()=>{link.url=url.value;const suggestion=h.suggestLinkLabel(url.value);if(suggestion&&suggestion!==link.label&&((!txt(link.label)&&!otherLabel.has(link))||autoLabel.has(link))){link.label=suggestion;autoLabel.add(link);select.value=suggestion;custom.hidden=true;names();}check(false);changed();});
        url.addEventListener("change",()=>{const v=url.value.trim();if(v&&!/^[a-z][a-z0-9+.-]*:/i.test(v)&&/^[a-z0-9-]+(\.[a-z0-9-]+)+(:\d+)?([/?#]|$)/i.test(v)){url.value="https://"+v;link.url=url.value;changed();}check(true);});
        names();check(true);append(urlBox,urlLabel,url);append(row,select,custom,urlBox,remove,hint);append(box,row);
      });
      const add=button("+ Add link",()=>{list.push({label:"",url:""});changed();draw(true);},"btn");add.disabled=list.length>=10;append(box,add);
      if(list.length>=10)append(box,node("p","Up to 10 links.",{class:"meta"}));
      if(focusLast){const urls=box.querySelectorAll<HTMLInputElement>('input[type="url"]');urls[urls.length-1]?.focus();}
    }
    draw();
  }
  function controls(row:HTMLElement,list:Row[],i:number,rerender:()=>void,label:string):void{const bar=node("div","",{class:"profile-row-actions"});const up=button("↑ Move up",()=>{[list[i-1],list[i]]=[list[i]!,list[i-1]!];changed();rerender();});up.disabled=i===0;up.setAttribute("aria-label","Move "+label+" "+(i+1)+" up");const down=button("↓ Move down",()=>{[list[i+1],list[i]]=[list[i]!,list[i+1]!];changed();rerender();});down.disabled=i===list.length-1;down.setAttribute("aria-label","Move "+label+" "+(i+1)+" down");append(bar,up,down,button("Remove",()=>{list.splice(i,1);changed();rerender();}));append(row,bar);}
  function repeat(parent:HTMLElement,obj:Row,key:string,label:string,specs:Field[],limit:number,path:string):void{
    const box=node("div","",{class:"profile-repeat"});append(parent,box);const list=(obj[key]||[]) as Row[];obj[key]=list;
    const plural=label.toLowerCase()+(/s$|^education$|^experience$/i.test(label)?"":"s");
    function draw():void{box.replaceChildren();if(!list.length)append(box,node("p","No "+plural+" added yet.",{class:"muted"}));list.forEach((item,i)=>{const row=node("fieldset","",{class:"profile-entry"});append(row,node("legend",label+" "+(i+1)));for(const spec of specs)field(row,item,spec,path+"-"+key+"-"+i);controls(row,list,i,draw,label);append(box,row);});const add=button("+ Add "+label.toLowerCase(),()=>{list.push({});changed();draw();const row=box.querySelectorAll(".profile-entry");row[row.length-1]?.querySelector<HTMLInputElement>("input")?.focus();},"btn");add.disabled=list.length>=limit;append(box,add);}draw();
  }
  function normalize(s:string):string{return s.trim().toLowerCase().replace(/[^\p{L}\p{N}+#./]+/gu," ").trim().replace(/\s+/g," ");}
  function known(value:string):{Name:string;Category:string;Aliases:string[]|null}|undefined{const n=normalize(value);return catalog.skills.find(s=>normalize(s.Name)===n)||catalog.skills.find(s=>(s.Aliases||[]).some(a=>normalize(a)===n));}
  function skillEditor(parent:HTMLElement,obj:Row,key:string,title:string,path:string):void{
    const box=node("div","",{class:"profile-skills"});append(parent,box);const list=(obj[key]||[])as Row[];obj[key]=list;
    function draw():void{box.replaceChildren(node("h3",title));const search=node("input","",{type:"search",placeholder:"Search name or alias",id:"skill-search-"+path+"-"+key});const searchLabel=node("label","Find a skill",{for:search.id});const results=node("div","",{class:"skill-results"});append(box,searchLabel,search,results);
      function add(name:string,custom:boolean,category="other"):void{const entry=known(name);if(entry){name=entry.Name;custom=false;}if(!name.trim()||list.some(s=>normalize(s.name)===normalize(name))){message("That skill is already included or empty.");return;}if(list.length>=200){message("Use up to 200 skills in this list.");return;}const cat=entry?.Category||category;const group=({language:"languages",framework:"frameworks",database:"databases",cloud:"cloud_devops",data:"ml_ai",ml:"ml_ai",hardware:"electronics",security:"tools",chips_electronics:"electronics",certification:"certifications",concept:"concepts",tool:"tools",tools:"tools"}as Record<string,string>)[cat]||"other";list.push({name,custom,group,level:"",years:null});changed();draw();}
      function searchResults():void{results.replaceChildren();const q=search.value.trim();if(!q)return;const n=normalize(q);const matches=catalog.skills.filter(s=>normalize(s.Name).includes(n)||(s.Aliases||[]).some(a=>normalize(a).includes(n))).slice(0,30);for(const s of matches)append(results,button(s.Name+" · "+s.Category,()=>add(s.Name,false,s.Category)));append(results,button("Add as custom: "+q,()=>add(q,true)));}search.addEventListener("input",searchResults);
      if(!list.length)append(box,node("p","No skills added yet.",{class:"muted"}));
      for(const group of groups.split("|")){const [g,title]=group.split(":");const entries=list.map((s,i)=>({s,i})).filter(({s})=>(s.group||"other")===g);if(!entries.length)continue;append(box,node("h4",title!));for(const {s,i}of entries){const card=node("fieldset","",{class:"profile-skill"});append(card,node("legend",s.name+(s.custom?" · Custom":" · Catalog")));field(card,s,["group","Skill group","select",groups],path+"-skill-"+i);field(card,s,["level","Level","select","beginner:Beginner|intermediate:Intermediate|advanced:Advanced"],path+"-skill-"+i);field(card,s,["years","Years using this skill","number"],path+"-skill-"+i);const select=card.querySelector("select");select?.addEventListener("change",draw);const position=entries.findIndex(entry=>entry.i===i);const actions=node("div","",{class:"profile-row-actions"});const up=button("↑ Move up",()=>{const previous=entries[position-1]!.i;[list[previous],list[i]]=[list[i]!,list[previous]!];changed();draw();});up.disabled=position===0;up.setAttribute("aria-label","Move "+s.name+" up in "+title);const down=button("↓ Move down",()=>{const next=entries[position+1]!.i;[list[next],list[i]]=[list[i]!,list[next]!];changed();draw();});down.disabled=position===entries.length-1;down.setAttribute("aria-label","Move "+s.name+" down in "+title);append(actions,up,down,button("Remove",()=>{list.splice(i,1);changed();draw();}));append(card,actions);append(box,card);}}
    }draw();
  }

  // ---- Resume import ----
  function toTop():void{if(surface==="panel"&&root)root.scrollTop=0;else window.scrollTo({top:0,left:0,behavior:"instant"});}
  async function readResume(file:File):Promise<void>{
    if(busy||!draft)return;keepCopy=false;importError="";copyNote="";
    const turn=generation;
    const result=await read(file,csrf,()=>{busy=true;reading=true;render();toTop();});
    busy=false;reading=false;if(turn!==generation)return;
    if(result.status===401||result.status===403){ended();return;}
    if(!result.data){importError=result.error;render();toTop();return;}
    reviewResume(file,result.data);
  }
  function reviewResume(file:File,data:Row):void{
    if(!draft)return;
    original=structuredClone(draft);originalDirty=dirty;imported=data;resumeFile=file;keepCopy=false;copyVersion=0;importMessage=h.resumeReviewSummary(data.sections);
    const incoming=data.profile as Row;
    // Imported links labelled with a bare host ("github.com") get the picker label suggested from the host.
    if(Array.isArray(incoming.basics?.links))incoming.basics.links=incoming.basics.links.map((l:Row)=>{const label=txt(l?.label),suggestion=!label||/^[a-z0-9-]+(\.[a-z0-9-]+)+$/i.test(label)?h.suggestLinkLabel(l?.url):"";return suggestion?{...l,label:suggestion}:l;});
    for(const key of Object.keys(incoming)){choices[key]=version?"keep":"use";if(!version && (key!=="basics"||Object.keys(incoming.basics||{}).length))draft[key]=structuredClone(incoming[key]);}
    prepare(draft);changed();render();toTop();
  }
  function startFromScratch():void{if(busy)return;if(original){draft=prepare(structuredClone(original));dirty=originalDirty;}clearImport();active="basics";view="edit";render();root!.querySelector<HTMLInputElement>("#profile-basics-name")?.focus();}
  function reviewPanel():HTMLElement{
    const panel=node("section","",{class:"resume-import","aria-labelledby":"resume-review-heading"});const cards=node("div","",{class:"resume-review-cards"});
    append(panel,node("h2","Review your resume draft",{id:"resume-review-heading",class:"resume-review-heading"}),node("p",importMessage,{role:"status"}),node("p","Nothing is saved until you confirm.",{class:"meta"}));
    const review=imported!;
    for(const [key,title]of [["basics","Contact & links"],...sections.filter(([id])=>id!=="basics"),["summary","Summary"]] as [string,string][]){
      const card=node("article","",{class:"resume-card"});const value=review.profile[key];const status=review.sections?.[key]||(filled(key==="basics"?{...(value||{}),links:h.cleanLinks(value?.links)}:value)?"Check this":"Empty");
      const head=node("div","",{class:"resume-card-head"});append(head,node("h3",title),node("span",status,{class:"chip"}));append(card,head,sectionBody(key,value)||node("p","Nothing found.",{class:"muted"}));
      if(key==="skills"&&Array.isArray(value))append(card,button("Add more skills",()=>go("skills")));
      if(version&&original){const id="resume-merge-"+key;const select=node("select","",{id});append(select,node("option","Keep mine",{value:"keep"}),node("option","Use resume",{value:"use"}));if(Array.isArray(value))append(select,node("option","Add resume items",{value:"add"}));select.value=choices[key]||"keep";
        select.addEventListener("change",()=>{choices[key]=select.value;const chosen=select.value==="keep"?original![key]:select.value==="add"?[...(original![key]||[]),...(value||[])]:value;draft![key]=structuredClone(chosen);if(key==="basics")prepare(draft!);changed();render();});append(card,node("label",title+" import choice",{for:id}),select);}
      if(key!=="summary")append(card,button("Edit "+title,()=>go(key)));append(cards,card);
    }
    append(panel,cards);
    if(storageEnabled){const check=node("input","",{type:"checkbox",id:"resume-keep"});check.checked=keepCopy;check.addEventListener("change",()=>{keepCopy=check.checked;});const label=node("label","",{class:"profile-check"});append(label,check,document.createTextNode("Keep a private copy of my resume"));append(panel,label,node("p","A copy is kept privately only after you save your profile.",{class:"meta"}));}
    return panel;
  }
  async function refreshCopies():Promise<void>{const r=await api("/api/profile/resume");if(r.status===401||r.status===403){ended();return;}if(r.status===200){storageEnabled=!!r.data.storageEnabled;copies=r.data.copies||[];copiesLoaded=true;}}
  async function deleteCopy(id:string):Promise<void>{const turn=generation;const r=await api("/api/profile/resume/"+id,{},"DELETE");if(turn!==generation)return;if(r.status===401||r.status===403){ended();return;}if(r.status===200){await refreshCopies();copyNote="Private resume copy deleted. Your saved profile is unchanged.";}else copyNote="We couldn't delete this copy. Try again.";render();}
  function showSaved():void{
    screen="saved";returnToSaved=false;directEdit=false;
    if(surface==="page")history.replaceState(null,"","/profile");
    const trigger=editorTrigger;
    removeEditorDialog();
    renderSaved();
    if(trigger?.isConnected)trigger.focus({preventScroll:true});
    else if(trigger)panelHost?.querySelector<HTMLElement>("#profile-panel-edit")?.focus({preventScroll:true});
  }
  function removeEditorDialog():void{
    if(!editorDialog)return;
    editorDialog.close();
    editorDialog.remove();
    editorDialog=null;editorTrigger=null;editorLabel="";sectionOnly=false;newEntry=false;
    root=savedBody;
    panelHost?.querySelector(".profile-panel-bar")?.removeAttribute("aria-hidden");
  }
  async function keepResumeCopy(savedVersion:number):Promise<void>{if(!resumeFile)return;copyVersion=savedVersion;const turn=generation;try{const r=await fetch("/api/profile/resume?saveVersion="+savedVersion,{method:"POST",cache:"no-store",credentials:"same-origin",headers:{"Content-Type":"application/octet-stream","X-CSRF-Token":csrf},body:resumeFile});if(turn!==generation)return;if(r.status===401||r.status===403){ended();return;}if(!r.ok){const data=await r.json() as Row;await refreshCopies();render();message(resumeError(data.code,r.status));return;}clearImport();await refreshCopies();if(returnToSaved)showSaved();else render();message("Profile saved and private resume copy kept.");}catch{if(turn===generation){render();message(resumeError("resume_storage_unavailable",503));}}}

  // ---- Page layout: rail · editor · preview ----
  function go(section:string):void{active=section;view="edit";render();root!.querySelector<HTMLElement>("#section-heading")?.focus();}
  function rail():HTMLElement{
    const aside=node("aside","",{class:"profile-rail","aria-label":"Profile tools"});
    const done=node("section","",{class:"profile-completion","aria-label":"Profile completion"}),meter=node("div","",{class:"profile-meter","aria-hidden":"true"});append(meter,node("i"));
    append(done,node("strong","",{id:"profile-completion-percent"}),meter,node("ul","",{class:"profile-checklist"}));
    const nav=node("nav","",{class:"profile-sections","aria-label":"Profile sections"});
    for(const [id,title]of sections){const b=button(title,()=>go(id),"btn");append(b,node("span","",{class:"nav-count","aria-hidden":"true","data-section":id}));b.setAttribute("aria-pressed",String(active===id));append(nav,b);}
    const box=node("section","",{class:"profile-resume","aria-label":"Resume"});
    const picker=node("input","",{type:"file",accept:".pdf,.docx",id:"resume-file",hidden:""});picker.disabled=busy;picker.addEventListener("change",()=>{const f=picker.files?.[0];if(f)void readResume(f);picker.value="";});
    const upload=node("label","Upload resume",{id:"profile-upload",for:"resume-file",class:"btn primary",tabindex:"0",role:"button"});if(busy)upload.setAttribute("aria-disabled","true");upload.addEventListener("keydown",event=>{if(event.key==="Enter"||event.key===" "){event.preventDefault();picker.click();}});
    append(box,upload,picker,button("Start from scratch",startFromScratch,"btn"),node("p","PDF or Word (.docx), up to 2 MB",{class:"meta"}));
    if(copies.length){append(box,node("p","Private resume copies",{class:"kicker"}));for(const copy of copies){const row=node("div","",{class:"profile-copy"});append(row,node("span",(String(copy.media_type).includes("pdf")?"PDF":"Word")+(copy.state==="stored"?" · saved ":" · unconfirmed · ")+h.formatDay(String(copy.created_at||"").slice(0,10))),button("Delete copy",()=>{void deleteCopy(copy.id);}));append(box,row);}}
    if(copyNote)append(box,node("p",copyNote,{role:"status",class:"meta"}));
    if(surface==="panel"){const tools=node("details","",{class:"profile-tools"});append(tools,node("summary","Resume and progress"),done,box);append(aside,nav,tools);}
    else append(aside,done,nav,box);
    return aside;
  }
  function viewbar():HTMLElement{const bar=node("div","",{class:"profile-viewbar",role:"group","aria-label":"Profile view"});for(const [id,title]of [["edit","Edit"],["preview","Preview"]] as [string,string][]){const b=button(title,()=>{view=id;root!.dataset.view=view;bar.querySelectorAll("button").forEach(other=>other.setAttribute("aria-pressed",String(other===b)));},"btn tiny");b.setAttribute("aria-pressed",String(view===id));append(bar,b);}return bar;}
  function connection():void{
    if(!root)return;const host=root.querySelector<HTMLElement>(".profile-main")||root.querySelector<HTMLElement>(".profile-saved");if(!host)return;let notice=root.querySelector<HTMLElement>("#profile-connection");
    if(!offline){notice?.remove();return;}if(notice)return;
    notice=node("div","",{id:"profile-connection",class:"profile-notice"});append(notice,node("p","We can't reach our servers right now. Your draft is still here.",{role:"status"}),button("Check again",()=>{void revalidate(true);}));host.insertBefore(notice,host.firstChild);
  }
  function experienceTotals(editing:boolean):HTMLElement|null{
    if(!stats||typeof stats.effectiveYears!=="number")return null;
    const years=(value:number)=>value+" "+(value===1?"year":"years");
    const totals=node("div","",{class:"profile-experience-totals"});
    append(totals,node("p",(editing?"Last saved for matching: ":"Years used for matching: ")+years(stats.effectiveYears)+(stats.overridden?" (manual override)":" (calculated full-time)")),
      node("p","Calculated full-time: "+years(stats.fullTimeYears)+" · Internships: "+years(stats.internshipYears),{class:"meta"}));
    if(stats.unknownFullTimePeriods||stats.unknownInternshipPeriods)
      append(totals,node("p",stats.unknownFullTimePeriods+" full-time and "+stats.unknownInternshipPeriods+" internship periods have unknown duration.",{class:"meta"}));
    return totals;
  }
  function mainColumn():HTMLElement{
    const main=node("div","",{class:"profile-main"});
    if(reading)append(main,node("p","Reading your resume…",{role:"status",class:"profile-notice"}));
    if(importError)append(main,node("p",importError,{role:"alert",class:"profile-notice"}));
    if(imported)append(main,reviewPanel());
    if(copyVersion&&resumeFile)append(main,button("Retry keeping private copy",()=>{void keepResumeCopy(copyVersion);},"btn"));
    const form=node("form","",{class:"profile-form"});const content=node("div","",{class:"profile-section"});append(content,node("h2",titleOf(active),{id:"section-heading",tabindex:"-1"}));
    if(newEntry){
      const entries=draft![active] as Row[];
      const index=entries.length-1;
      for(const spec of schema[active]!)field(content,entries[index]!,spec,"main-"+active+"-"+index);
    }else if(active==="skills")skillEditor(content,draft!,"skills","Your grouped skills","main");
    else if(["basics","availability","preferences"].includes(active)){const obj=draft![active] as Row;for(const spec of schema[active]!)field(content,obj,spec,active);if(active==="basics"){field(content,draft!,["summary","Summary","textarea"],"main");append(content,node("p","Contact details here do not change your verified account email or username.",{class:"muted"}));}}
    else{
      if(active==="experience"){
        append(content,experienceTotals(true));
        field(content,draft!,["experienceOverride","Override full-time years (optional)","number"],"main");
        const hint="profile-experience-override-hint";
        append(content,node("p","Leave blank to use the calculated full-time total. Internships, contract and freelance work are tracked separately.",{id:hint,class:"meta"}));
        content.querySelector("#profile-main-experienceOverride")?.setAttribute("aria-describedby",hint);
      }
      repeat(content,draft!,active,active==="experience"?"Experience":active==="education"?"Education":active==="projects"?"Project":active==="achievements"?"Achievement":active==="certifications"?"Certification":"Publication",schema[active]!,active==="education"?30:40,"main");
    }
    append(form,content);const actions=node("div","",{class:"profile-actions"});const save=node("button",imported?"Looks good — save profile":"Save profile",{type:"submit",class:"btn primary"});save.disabled=busy||conflicted;
    const cancel=button("Cancel",()=>{cancelEdit();},"btn");append(actions,save,cancel);if(surface==="page")append(actions,node("a","Browse jobs",{href:"/jobs",class:"btn"}));else if(editorDialog)append(actions,node("a","Open full editor",{href:"/profile?edit=1",class:"btn"}));append(actions,node("p","",{id:"profile-message",role:"status"}));append(form,actions);form.addEventListener("submit",event=>{event.preventDefault();void saveProfile(save);});append(main,form);
    return main;
  }
  function render(computed?:Row):void {
    if(!draft||!root)return;if(computed)stats=computed;screen="editor";root.setAttribute("aria-busy","false");root.dataset.view=view;root.dataset.mode="editor";
    const top=node("div","",{class:"profile-top"});append(top,node("h1","Build your profile",{class:"page-title"}),node("p",saveState(),{id:"profile-save-state",role:"status"}));
    const shell=node("div","",{class:"profile-shell"});const preview=node("aside","",{class:"profile-preview","aria-labelledby":"profile-preview-heading"});append(preview,node("h2","Preview",{class:"kicker",id:"profile-preview-heading"}),node("div","",{class:"preview-doc"}));
    if(editorDialog)top.querySelector("h1")?.replaceWith(node("h2",editorLabel,{class:"page-title",id:"profile-dialog-title",tabindex:"-1"}));
    append(shell,sectionOnly?null:rail(),editorDialog?null:viewbar(),mainColumn(),editorDialog?null:preview);root.replaceChildren(top,shell);
    refreshLive();connection();if(conflicted)conflict();dialogName(txt(draft.basics?.name)||"Your profile");syncPanelBar();
  }
  function conflict():void{message("A newer profile was saved in another tab. Your draft is still here. Review it, then reload the saved version before editing again.");const m=root!.querySelector("#profile-message");append(m,button("Review saved version",()=>{void review();},"btn"));}
  async function review():Promise<void>{const r=await api("/api/profile");if(r.status===401||r.status===403){ended();return;}if(r.status!==200){message("We couldn't load the saved version. Your draft is still here.");return;}const dialog=node("dialog","",{class:"profile-review","aria-labelledby":"review-heading"});append(dialog,node("h2","Latest saved profile",{id:"review-heading",tabindex:"-1"}),node("p","Compare with your draft. Replacing the draft requires the button below."));
    const values=r.data.profile as Row;
    const names:Record<string,string>={name:"Name",headline:"Headline",city:"City",contactEmail:"Contact email",phone:"Phone",oneLiner:"Description",teamSize:"Team size",ongoing:"Current",workMode:"Work mode",jobTypes:"Job types",workModes:"Work modes",salaryMin:"Minimum annual salary (INR)",salaryMax:"Maximum annual salary (INR)",stipendMin:"Monthly stipend (INR)",remoteIndia:"Remote in India",relocate:"Open to relocate",noticeDays:"Notice period (days)",earliestJoining:"Earliest joining",experienceOverride:"Full-time years override"};
    function readable(value:unknown,key:string):HTMLElement{const block=node("div","",{class:"profile-review-value"});if(value===null||value===""||value===undefined)return block;if(Array.isArray(value)){value.forEach((item,i)=>append(block,readable(item,typeof item==="object"?String(i+1):key)));return block;}if(typeof value==="object"){for(const [k,v]of Object.entries(value))append(block,readable(v,names[k]||k.replace(/([A-Z])/g," $1").replaceAll("_"," ")));return block;}let text=typeof value==="boolean"?(value?"Yes":"No"):String(value);if(key==="roles")text=catalog.roles.find(role=>role.id===text)?.name||text;append(block,node("p",(key?key+": ":"")+text.replaceAll("_"," ")));return block;}
    for(const [id,title]of sections){const area=node("section");append(area,node("h3",title!),readable(values[id!],""));if(id==="basics")append(area,node("p",values.summary||""));append(dialog,area);}append(dialog,readable(values.experienceOverride,"Full-time years override"),button("Keep my draft",()=>dialog.remove()),button("Replace draft with saved version",()=>{dialog.remove();savedProfile=structuredClone(r.data.profile);draft=prepare(r.data.profile);version=r.data.version;dirty=false;conflicted=false;newEntry=false;if(editorDialog)editorLabel="Edit "+titleOf(active).toLowerCase();clearImport();render(r.data.computed);},"btn primary"));append(root!,dialog);dialog.showModal();dialog.querySelector<HTMLElement>("#review-heading")?.focus({preventScroll:true});dialog.scrollTop=0;}
  function linkProblem():string{
    const bad=(link:unknown)=>txt(link)!==""&&!h.safeHttpUrl(link);const p=draft!;
    if((p.basics?.links||[]).some((l:Row)=>bad(l?.url)))return "Check your profile links: each one needs a full link that starts with https://. Your draft is still here.";
    if((p.projects||[]).some((e:Row)=>(e?.links||[]).some((l:Row)=>bad(l?.url))))return "Check your project links: each one needs a full link that starts with https://. Your draft is still here.";
    for(const key of ["achievements","certifications","publications"])if((p[key]||[]).some((e:Row)=>bad(e?.link)))return "Check the links in "+titleOf(key)+": each one needs a full link that starts with https://. Your draft is still here.";
    return "";
  }
  function notifyProfileSaved():void{
    window.dispatchEvent(new Event("naukri247:profile-saved"));
    if(typeof BroadcastChannel!=="undefined"){
      const channel=new BroadcastChannel("naukri247-profile");
      channel.postMessage("saved");channel.close();
    }
  }
  async function saveProfile(save:HTMLButtonElement):Promise<void>{if(busy||!draft||conflicted)return;const problem=linkProblem();if(problem){message(problem);return;}busy=true;save.disabled=true;const body=payload(),sent=JSON.stringify(body),turn=generation;message("Saving…");const status=root?.querySelector("#profile-save-state");if(status)status.textContent="Saving…";const r=await api("/api/profile",{version,profile:body},"PUT");busy=false;if(turn!==generation)return;if(r.status===401||r.status===403){ended();return;}if(r.status===200){version=r.data.version;stats=r.data.computed;notifyProfileSaved();const retain=!!(imported&&keepCopy&&resumeFile);if(!retain)clearImport();if(JSON.stringify(payload())===sent){savedProfile=structuredClone(r.data.profile);draft=prepare(r.data.profile);dirty=false;if(returnToSaved&&!retain)showSaved();else{render(r.data.computed);if(retain)await keepResumeCopy(version);}}else{dirty=true;message("Saved the submitted version. Your newer edits are still unsaved.");save.disabled=false;}return;}save.disabled=false;if(status)status.textContent=saveState();if(r.status===409){conflicted=true;save.disabled=true;conflict();return;}message(r.status===400?"Check "+(r.data.field||"the profile fields")+" and try saving again. Your draft is still here.":r.status===413?"This profile is too large. Shorten long descriptions and try again. Your draft is still here.":"We couldn't save right now. Your draft is still here. Try Save profile again when connected.");}
  function hasDetail(p:Row):boolean{const b=p.basics||{};if(txt(b.headline)||txt(b.city)||txt(b.phone)||txt(p.summary)||h.cleanLinks(b.links).length)return true;for(const key of ["education","experience","projects","skills","achievements","certifications","publications","availability","preferences"])if(filled(p[key]))return true;return false;}
  function dialogName(text:string):void{panelHost?.setAttribute("aria-label",text);}
  function leaveBlocked():boolean{if(!busy||!root)return false;if(reading){message("Still reading your resume. It stays here until that finishes.");return true;}message("Still saving your profile. It stays here until that finishes.");const status=root.querySelector("#profile-save-state");if(status)status.textContent="Saving…";return true;}
  function allowLeave(text:string):boolean{if(leaveBlocked())return false;if(screen!=="editor"||!dirty||!draft)return true;if(window.confirm(text)){dirty=false;return true;}return false;}
  function syncPanelBar():void{
    if(!panelHost)return;
    let bar=panelHost.querySelector<HTMLElement>(".profile-panel-bar");
    if(!bar){
      bar=node("div","",{class:"profile-panel-bar"});panelHost.insertBefore(bar,panelHost.firstChild);
      const back=button("← Back to job",()=>{},"btn tiny");back.setAttribute("data-back-to-job","");back.hidden=true;
      const expand=button("⤢",()=>{},"btn tiny pane-icon");expand.dataset.paneExpand="profile";expand.setAttribute("aria-label","Expand profile");
      const close=button("×",()=>{if(allowLeave("Close your profile? Your unsaved profile changes will be lost."))closePanel(true);},"btn tiny pane-icon");
      close.id="profile-panel-close";close.setAttribute("aria-label","Close");
      const full=node("a","Open full page",{href:"/profile",class:"btn tiny"});
      const results=button("Results",()=>{},"btn tiny");results.setAttribute("data-results-toggle","");results.setAttribute("aria-controls","job-results");
      const editor=node("a","Full editor",{href:"/profile?edit=1",class:"btn tiny profile-full-editor"});
      const tracker=button("Tracker",()=>{workspace?.dispatchEvent(new CustomEvent("naukri247:open-context",{detail:{pane:"tracker",trigger:document.getElementById("open-tracker")}}));},"btn tiny");
      append(bar,node("span","Profile",{class:"panel-label"}),tracker,results,full,editor,expand,close,back);
    }
  }
  function profileTile(name:string,cls="identity-tile"):HTMLElement{
    const letters=name.split(/\s+/u).slice(0,2).map(word=>Array.from(word)[0]||"").join("").toUpperCase();
    return node("span",letters,{class:cls,"aria-hidden":"true"});
  }
  function cardEdit(label:string,section:string,add=false,compact=false):HTMLButtonElement{
    const edit=button(compact?"+":label,()=>{void enterEdit(section,edit,add);},"btn tiny");
    if(compact)edit.setAttribute("aria-label",label);
    return edit;
  }
  function profileIntro(p:Row):HTMLElement|null{
    const b=p.basics||{},recentEducation=(p.education||[]).at(-1);
    const details=facts([["Location",txt(b.city)],["Email",txt(b.contactEmail)],["Phone",txt(b.phone)],["College",txt(recentEducation?.institute)]]);
    const links=linkRow(b.links);
    const summary=txt(p.summary);
    if(!details&&!links&&!summary)return null;
    const grid=node("div","",{class:"profile-intro-grid"});
    if(details||links){const block=node("section","",{class:"profile-saved-section"});append(block,node("h2","Details"),details,links);append(grid,block);}
    if(summary){const block=node("section","",{class:"profile-saved-section"});append(block,node("h2","Bio"),node("h3","Summary",{class:"sr-only"}),node("p",summary,{class:"entry-text"}));append(grid,block);}
    return grid;
  }
  function addReadMore(entryNode:HTMLElement):void{
    for(const text of entryNode.querySelectorAll<HTMLElement>(".entry-text, .entry-bullets, .entry-sub")){
      if((text.textContent||"").trim().length<135)continue;
      text.classList.add("entry-clamp");
      const more=button("More",()=>{
        const open=text.classList.toggle("entry-unclamped");
        more.textContent=open?"Less":"More";
        more.setAttribute("aria-expanded",String(open));
      },"entry-more");
      more.setAttribute("aria-expanded","false");text.parentNode?.insertBefore(more,text.nextSibling);
    }
  }
  function renderSaved():void{if(!root||!savedProfile)return;const p=savedProfile;screen="saved";root.setAttribute("aria-busy","false");root.dataset.mode="saved";root.dataset.view="saved";const name=txt(p.basics?.name)||"Your profile",headline=txt(p.basics?.headline),detail=hasDetail(p);
    dialogName(name);const top=node("div","",{class:"profile-identity"}),copy=node("div","",{class:"profile-identity-copy"});append(copy,node("h1",name,{class:"page-title",id:"profile-identity-name"}));
    const hint=headline||(surface==="panel"?txt((p.education||[]).at(-1)?.institute):"")||(detail?"":"Add a headline that describes what you do.");
    if(hint)append(copy,node("p",hint,{class:headline?"entry-sub":"muted"}));
    if(surface==="panel"){
      const city=txt(p.basics?.city);if(city)append(copy,node("span",city,{class:"chip profile-location"}));
      append(top,profileTile(name));
    }else{
      const meta=joined("entry-meta",p.basics?.city,p.basics?.contactEmail,p.basics?.phone);if(meta)append(copy,meta);
      const links=linkRow(p.basics?.links);if(links)append(copy,links);
    }
    const actions=node("div","",{class:"profile-identity-actions"});
    const edit=cardEdit("Edit profile","basics");edit.id=surface==="panel"?"profile-panel-edit":"profile-edit";
    if(surface==="page")edit.className="btn primary";
    append(actions,edit);
    const c=h.profileCompletion(p);
    append(actions,node("p",version?"Saved ✓":"Not saved yet",{id:surface==="panel"?"profile-saved-state":"profile-save-state",role:"status"}),node("p",c.percent+"% profile complete",{class:"meta",id:surface==="panel"?"profile-saved-completion":"profile-completion-percent"}));append(top,copy,actions);
    const saved=node("div","",{class:"profile-saved"}),mainIds=new Set(["summary","education","experience","projects"]);const empty:string[]=[];let firstEmpty="basics",mainCount=0,supportCount=0;
    const mainStack=node("div","",{class:"profile-saved-stack","data-stack":"main"}),supportStack=node("div","",{class:"profile-saved-stack","data-stack":"support"});
    const add=(key:string,title:string,value:unknown)=>{
      const body=key==="summary"?(txt(value)?node("p",txt(value),{class:"entry-text"}):null):sectionBody(key,value);
      const totals=key==="experience"&&(body||typeof p.experienceOverride==="number"||c.percent===100)?experienceTotals(false):null;
      if(!body&&!totals){if(!empty.length)firstEmpty=key==="summary"?"basics":key;empty.push(title);return;}
      const weight=mainIds.has(key)?"main":"support";
      const section=node("section","",{class:"profile-saved-section","data-weight":weight,"aria-label":title});
      if(surface==="panel"){
        const count=Array.isArray(value)?value.filter(filled).length:0;
        const bar=node("div","",{class:"profile-section-bar"});
        append(bar,node("h2",title),count?node("span",String(count),{class:"section-count meta"}):null);
        const edit=cardEdit("Edit "+title.toLowerCase(),key);append(bar,edit);
        if(count)append(bar,cardEdit("Add "+title.toLowerCase(),key,true,true));
        for(const item of body?.querySelectorAll<HTMLElement>(".entry")??[]){
          const label=item.querySelector(".entry-title")?.textContent||title;
          item.insertBefore(profileTile(label,"identity-tile entry-tile"),item.firstChild);
          addReadMore(item);
        }
        append(section,bar,totals,body);append(saved,section);
        return;
      }
      append(section,node("h2",title),totals,totals?cardEdit("Edit experience",key):null,body);append(weight==="main"?mainStack:supportStack,section);if(weight==="main")mainCount++;else supportCount++;
    };
    if(surface==="page")add("summary","Summary",p.summary);
    for(const [id,title]of sections)if(id!=="basics")add(id,title,p[id]);
    if(surface==="page"){
      if(mainCount&&supportCount){saved.dataset.balance="split";append(saved,mainStack,supportStack);}
      else append(saved,...Array.from(mainStack.children),...Array.from(supportStack.children));
    }
    if(!detail){const card=node("section","",{class:"profile-empty-card"});append(card,node("h2","Nothing else is saved yet"),node("p","Edit your profile to add experience, projects, skills and what you're looking for."),button("Add the missing sections",()=>{void enterEdit("basics");},"btn"));append(saved,card);}
    else if(empty.length){const card=node("section","",{class:"profile-empty-card"});append(card,node("h2","Some sections are still empty"),node("p",empty.join(", ")+"."),button("Add the empty sections",()=>{void enterEdit(firstEmpty);},"btn"));append(saved,card);}
    root.replaceChildren(top);
    if(surface==="panel")append(root,profileIntro(p));
    append(root,saved);syncPanelBar();connection();
  }
  function cancelEdit():void{if(!allowLeave("Discard these edits? Your unsaved profile changes will be lost."))return;dirty=false;conflicted=false;clearImport();if(savedProfile)draft=prepare(structuredClone(savedProfile));showSaved();(surface==="panel"?panelHost?.querySelector<HTMLElement>("#profile-panel-edit"):root?.querySelector<HTMLElement>("#profile-edit"))?.focus({preventScroll:true});}
  async function ensureEditorData(turn:number):Promise<boolean>{
    const [cat,stored]=await Promise.all([catalogReady?Promise.resolve({status:200,data:catalog as Row}):api("/api/profile/catalog"),copiesLoaded?Promise.resolve({status:200,data:{storageEnabled,copies}}):api("/api/profile/resume")]);
    if(turn!==generation)return false;if(cat.status===401||cat.status===403||stored.status===401||stored.status===403){ended();return false;}if(cat.status!==200)return false;
    catalog=cat.data as typeof catalog;catalogReady=true;if(stored.status===200){storageEnabled=!!stored.data.storageEnabled;copies=stored.data.copies||[];copiesLoaded=true;}return true;
  }
  async function enterEdit(section="basics",trigger?:HTMLElement,add=false):Promise<void>{
    if(!root||!savedProfile)return;
    if(screen==="editor"&&catalogReady){go(section);return;}
    returnToSaved=true;directEdit=false;screen="editor";active=section;view="edit";draft=prepare(structuredClone(savedProfile));dirty=false;conflicted=false;
    if(surface==="panel"&&panelHost){
      editorTrigger=trigger??null;sectionOnly=section!=="basics";
      const entries=draft[section] as Row[]|undefined;
      if(add&&schema[section]&&Array.isArray(entries)&&entries.length<(section==="education"?30:40)){
        entries.push({});newEntry=true;dirty=true;
      }
      editorLabel=(add?"Add ":"Edit ")+(section==="basics"?"profile":titleOf(section).toLowerCase());
      editorDialog=node("dialog","",{class:"profile-editor-dialog","aria-labelledby":"profile-dialog-title"});
      root=node("section","",{class:"profile-app",id:"profile-dialog-editor"});
      const dialogBar=node("div","",{class:"profile-dialog-bar"});
      const close=button("×",cancelEdit,"btn tiny pane-icon");close.setAttribute("aria-label","Close editor");
      const theme=document.querySelector<HTMLFormElement>('.header form[action="/theme"]')?.cloneNode(true) as HTMLFormElement|undefined;
      theme?.querySelector("#theme-status")?.remove();
      append(dialogBar,theme??null,close);
      append(editorDialog,dialogBar,root);append(panelHost,editorDialog);
      panelHost.querySelector(".profile-panel-bar")?.setAttribute("aria-hidden","true");
      editorDialog.addEventListener("cancel",event=>{event.preventDefault();cancelEdit();});
      bindSurface(root);
    }
    root.setAttribute("aria-busy","true");root.dataset.mode="editor";root.innerHTML=frame;
    if(editorDialog)root.querySelector("h1")?.replaceWith(node("h2",editorLabel,{class:"page-title",id:"profile-dialog-title",tabindex:"-1"}));
    const status=root.querySelector("#profile-save-state");if(status)status.textContent="Loading the editor…";syncPanelBar();
    editorDialog?.showModal();
    if(surface==="page")history.pushState({profile:"edit"},"","/profile?edit=1");
    const turn=++generation;const ok=await ensureEditorData(turn);if(turn!==generation||!root)return;if(!ok){if(!savedProfile)return;screen="saved";returnToSaved=false;if(surface==="page")history.replaceState(null,"","/profile");removeEditorDialog();renderSaved();const note=node("div","",{id:"profile-editor-error",class:"profile-notice",role:"alert"});append(note,node("p","We couldn't open the editor. Your saved profile is still here."),button("Try again",()=>{void enterEdit(section);},"btn"));const saved=root.querySelector(".profile-saved");if(saved)saved.insertBefore(note,saved.firstChild);return;}
    render();
    if(newEntry)root.querySelector<HTMLElement>(".profile-form input")?.focus({preventScroll:true});
    else root.querySelector<HTMLElement>("#section-heading")?.focus();
  }
  function closePanel(historyChange:boolean,switching=false):void{
    generation++;dirty=false;draft=null;savedProfile=null;stats=null;clearImport();copies=[];copiesLoaded=false;copyNote="";csrf="";screen="saved";returnToSaved=false;
    removeEditorDialog();
    panelHost?.remove();panelHost=null;root=null;savedBody=null;surface="page";
    const back=opener;opener=null;
    if(switching)return;
    workspace?.dispatchEvent(new CustomEvent("naukri247:context-changed",{detail:{pane:"profile",open:false,history:historyChange}}));
    if(!workspace?.hasAttribute("data-visible-detail")){window.scrollTo(0,panelScroll);back?.focus({preventScroll:true});window.scrollTo(0,panelScroll);}
  }
  function bindSurface(element:HTMLElement):void{if(element.dataset.profileDrag==="1")return;element.dataset.profileDrag="1";element.addEventListener("dragover",event=>{if(screen==="editor"&&event.dataTransfer?.types.includes("Files"))event.preventDefault();});element.addEventListener("drop",event=>{const f=event.dataTransfer?.files[0];if(!f||screen!=="editor")return;event.preventDefault();void readResume(f);});}
  function openPanel(trigger:HTMLElement,historyChange:boolean):void{
    if(!workspace)return;
    if(panelHost){
      if(historyChange)workspace.dispatchEvent(new CustomEvent("naukri247:context-changed",{detail:{pane:"profile",open:true,history:true}}));
      if(!panelHost.hidden)panelHost.querySelector<HTMLElement>("#profile-panel-close")?.focus({preventScroll:true});
      return;
    }
    opener=trigger;if(!scrollMarked)panelScroll=window.scrollY;scrollMarked=false;
    panelHost=node("div","",{id:"profile-panel",class:"profile-panel",role:"dialog","aria-modal":"false","aria-label":"Your profile","data-jobs-scroll":String(panelScroll)});
    const body=node("section","",{id:"profile-panel-body",class:"profile-app","aria-busy":"true","data-mode":"saved"});
    body.innerHTML=viewFrame;append(panelHost,body);workspace.appendChild(panelHost);
    surface="panel";root=body;savedBody=body;screen="saved";directEdit=false;returnToSaved=false;bindSurface(body);
    syncPanelBar();
    workspace.dispatchEvent(new CustomEvent("naukri247:context-changed",{detail:{pane:"profile",open:true,history:historyChange}}));
    if(!panelHost.hidden)panelHost.querySelector<HTMLElement>("#profile-panel-close")?.focus({preventScroll:true});
    void load();
  }
  // Saved view waits only for the session and profile. The editor still starts catalog and copies with them.
  async function load(welcome?:{file:File;data:Row;session:string}):Promise<void>{
    const turn=++generation;clearImport();offline=false;copyNote="";if(!root)return;root.setAttribute("aria-busy","true");const editing=screen==="editor";
    if(editing){if(!root.querySelector(".profile-shell"))root.innerHTML=frame;}else if(!root.querySelector("#profile-save-state"))root.innerHTML=viewFrame;
    const stopWaiting=surface==="page"&&firstLoad?window.naukri247Wait?.("LOADING PROFILE"):undefined;
    if(surface==="page")firstLoad=false;
    const [boot,r,cat,stored]=await Promise.all([api("/api/auth/me"),api("/api/profile"),editing?(catalogReady?Promise.resolve({status:200,data:catalog as Row}):api("/api/profile/catalog")):Promise.resolve(null),editing?api("/api/profile/resume"):Promise.resolve(null)]).finally(()=>stopWaiting?.());
    if(turn!==generation||!root)return;
    const replies=[boot,r,...(cat?[cat]:[]),...(stored?[stored]:[])];
    if(welcome){
      // Keep the prompt intact until the editor is ready and the same session acknowledges it.
      if(!welcome.session||boot.data.sessionId!==welcome.session||boot.data.onboarding||boot.data.adminOnly||
         replies.some(x=>x.status!==200)||!r.data.profile)throw new Error("Profile unavailable");
      const ack=await api("/api/account/profile-prompt",{},"POST");
      if(turn!==generation||!root)return;
      if(ack.status!==200||!ack.data.ok)throw new Error("Prompt unavailable");
      history.replaceState(null,"","/profile?edit=1");
      document.title="Build your profile — naukri24x7";
      document.querySelector('.nav a[aria-current]')?.removeAttribute("aria-current");
      document.querySelector(".account-page")!.replaceWith(root);
      bindSurface(root);
    }
    if(replies.some(x=>x.status===401||x.status===403)||boot.data.onboarding===true){ended();return;}
    if(boot.status!==200){error("We can't reach our servers right now. Your saved profile hasn't been replaced.");return;}
    if(r.status!==200||(cat!==null&&cat.status!==200)){error("We couldn't load your profile and catalog. Try again when connected.");return;}
    csrf=boot.data.csrf;sessionId=boot.data.sessionId;lastCheck=Date.now();
    if(cat&&cat.status===200){catalog=cat.data as typeof catalog;catalogReady=true;}
    if(stored&&stored.status===200){storageEnabled=!!stored.data.storageEnabled;copies=stored.data.copies||[];copiesLoaded=true;}
    savedProfile=structuredClone(r.data.profile);draft=prepare(structuredClone(r.data.profile));version=r.data.version;dirty=false;conflicted=false;stats=r.data.computed;
    if(welcome)reviewResume(welcome.file,welcome.data);
    else if(editing)render(r.data.computed);else renderSaved();
  }
  // Silent, throttled session check: never hides the page; scrubs only when the session ended or changed.
  async function revalidate(force=false):Promise<void>{
    if(!draft||checking)return;const now=Date.now();if(!force&&now-lastCheck<RECHECK_MS)return;
    checking=true;lastCheck=now;const turn=generation;const r=await api("/api/auth/me");checking=false;
    if(turn!==generation||!draft)return;
    if(r.status===401||r.status===403||(r.status===200&&(r.data.sessionId!==sessionId||r.data.onboarding===true))){ended();return;}
    offline=r.status!==200;if(!offline&&typeof r.data.csrf==="string")csrf=r.data.csrf;connection();
  }
  function installListeners():void{
    const mark=document.documentElement;if(mark.dataset.profileListeners==="1")return;mark.dataset.profileListeners="1";
    window.addEventListener("focus",()=>{void revalidate();});
    document.addEventListener("visibilitychange",()=>{if(document.visibilityState==="visible")void revalidate();});
    window.addEventListener("beforeunload",event=>{if(screen==="editor"&&draft&&(busy||dirty)){event.preventDefault();event.returnValue="";}});
    document.addEventListener("click",event=>{const target=event.target instanceof Element?event.target.closest("a"):null;const plain=!!target&&!event.defaultPrevented&&event.button===0&&!event.ctrlKey&&!event.metaKey&&!event.shiftKey&&!event.altKey&&!target.hasAttribute("download")&&(!target.target||target.target==="_self");if(screen==="editor"&&plain&&leaveBlocked()){event.preventDefault();return;}if(screen!=="editor"||!dirty||!draft||!plain||!target)return;const url=new URL(target.href,location.href);if(url.origin===location.origin&&url.pathname===location.pathname&&url.search===location.search&&url.hash)return;if(!window.confirm("Leave this page? Your unsaved profile changes will be lost.")){event.preventDefault();return;}dirty=false;});
    window.addEventListener("pagehide",()=>{dirty=false;generation++;draft=null;savedProfile=null;stats=null;clearImport();copies=[];copiesLoaded=false;csrf="";catalog={skills:[],roles:[]};catalogReady=false;if(surface==="page"&&root){root.replaceChildren();document.title="naukri24x7";}removeEditorDialog();panelHost?.remove();panelHost=null;savedBody=null;if(surface==="panel")root=null;});
    window.addEventListener("pageshow",event=>{if(event.persisted)location.reload();});
    window.addEventListener("popstate",()=>{if(surface!=="page"||!root)return;const editing=new URLSearchParams(location.search).get("edit")==="1";if(screen==="editor"&&!editing){if(!allowLeave("Leave this page? Your unsaved profile changes will be lost.")){history.pushState({profile:"edit"},"","/profile?edit=1");return;}dirty=false;clearImport();if(savedProfile)draft=prepare(structuredClone(savedProfile));screen="saved";returnToSaved=false;directEdit=false;renderSaved();}});
    window.addEventListener("naukri247-signout",ended);
    const channel=typeof BroadcastChannel!=="undefined"?new BroadcastChannel("naukri247-account"):null;channel?.addEventListener("message",ended);
    const openerLink=document.getElementById("open-profile");
    if(workspace&&openerLink&&openerLink.dataset.profileBound!=="1"){
      openerLink.dataset.profileBound="1";
      const markScroll=()=>{panelScroll=window.scrollY;scrollMarked=true;};
      openerLink.addEventListener("pointerdown",markScroll);
      openerLink.addEventListener("keydown",event=>{if(event.key==="Enter"||event.key===" ")markScroll();});
      openerLink.addEventListener("click",event=>{
        if(event.defaultPrevented||event.button!==0||event.metaKey||event.ctrlKey||event.shiftKey||event.altKey)return;
        event.preventDefault();workspace.dispatchEvent(new CustomEvent("naukri247:open-context",{detail:{pane:"profile",trigger:openerLink}}));
      });
      workspace.addEventListener("naukri247:profile-request",event=>{
        const action=(event as CustomEvent<{open:boolean;history:boolean;trigger?:HTMLElement;switching?:boolean}>).detail;
        if(action.open)openPanel(action.trigger??openerLink,action.history);
        else if(allowLeave("Close your profile? Your unsaved profile changes will be lost."))closePanel(action.history,action.switching);
        else event.preventDefault();
      });
      if(new URLSearchParams(location.search).get("pane")==="profile")openPanel(openerLink,false);
    }
  }
  if(root){const params=new URLSearchParams(location.search);directEdit=params.get("edit")==="1";screen=directEdit?"editor":"saved";returnToSaved=false;bindSurface(root);void load();}
  installListeners();
  if(document.getElementById("account-panel")){
    return async (file:File,token:string,session:string,notice:(text:string,reading?:boolean)=>void)=>{
      const turn=generation;
      const result=await read(file,token,()=>notice("Reading your resume…",true));
      if(turn!==generation)return;
      if(!result.data){notice(result.error);return;}
      csrf=token;screen="editor";directEdit=true;firstLoad=false;
      root=node("section","",{id:"profile-editor",class:"profile-app","data-view":"edit","data-mode":"editor"});
      try{await load({file,data:result.data,session});}
      catch{root=null;notice("We couldn't open your profile. Try again, or fill your profile by hand.");}
    };
  }
}
export const PROFILE_SCRIPT = `(${profileClient.toString()})(${JSON.stringify(fields)},${JSON.stringify(SECTIONS)},${JSON.stringify(LINK_LABELS)},${JSON.stringify(PROFILE_FRAME).replaceAll("<", "\\u003c")},${JSON.stringify(PROFILE_VIEW_FRAME).replaceAll("<", "\\u003c")},{${Object.entries(helpers).map(([name, fn]) => name + ":" + fn.toString()).join(",")}});`;
