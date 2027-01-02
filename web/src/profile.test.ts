import { test } from "node:test";
import assert from "node:assert/strict";
import { forwardAccount } from "./accounts.ts";

test("only profile PUT receives a 256 KiB body budget; auth stays at 8 KiB", async () => {
  const env={NAUKRI247_API_ORIGIN:"https://api.test"};let calls=0;
  const upstream:typeof fetch=async (_url,init)=>{calls++;assert.ok((init?.body as Uint8Array).length>8192);return Response.json({version:1});};
  const request=(path:string,bytes:number,method="PUT")=>new Request("https://naukri247.tech"+path,{method,body:"x".repeat(bytes)});
  assert.equal((await forwardAccount(request("/api/profile",12000),env,upstream)).status,200);
  assert.equal((await forwardAccount(request("/api/profile",262145),env,upstream)).status,413);
  assert.equal((await forwardAccount(request("/api/auth/signup/credentials",8193,"POST"),env,upstream)).status,413);
  assert.equal((await forwardAccount(request("/api/profile/catalog",12000),env,upstream)).status,404);assert.equal(calls,1);
});

import { handleRequest } from "./http.ts";
test("privacy is public without snapshot, account calls or individual job data",async()=>{
  let calls=0;
  const response=await handleRequest(new Request("https://naukri247.tech/privacy"),{ok:false,reason:"missing"} as Parameters<typeof handleRequest>[1],{},async()=>{calls++;throw new Error("offline");});
  const html=await response.text();assert.equal(response.status,200);assert.equal(calls,0);
  for(const value of ["Hong Kong","Resend","Google","privacy@naukri247.tech","do not sell","7 days","encrypted nightly backups","account and profile records","kept in Cloudflare R2 in Asia-Pacific","up to about 8 weeks (14 daily + 8 weekly copies)","A bucket rule deletes anything older than 70 days.","Removed records can remain in these encrypted backups until they age out."])assert.ok(html.includes(value));
  assert.doesNotMatch(html, /does not accept resume|Separate R2 backups|backups are a later step|kept on the API server/);
  assert.doesNotMatch(html.replace(/<section class="legal-additions">[\s\S]*?<\/section>/, ""), /résumé|Résumé/);
  assert.equal(html.match(/résumé/gi)?.length, 4);
  assert.ok(html.includes("If our hosting region changes, we will update this notice first."));
  for (const value of ["Jobs activity is off by default", "We do not add an analytics cookie", "We do not store search text", "after 45 days", "not included in the encrypted account backups", "We do not use advertising trackers or third-party analytics."]) assert.ok(html.includes(value), value);
  assert.equal(html.includes("This site uses no advertising or analytics trackers."), false);
  assert.ok(!html.includes("move to an India region"));
  for (const value of ["Hong Kong", "Azure Database for PostgreSQL in East Asia"]) assert.ok(html.includes(value));
  for (const value of ["We read PDF and DOCX resumes in memory on the API server", "Keep a private copy of my resume", "No imported profile is saved until you confirm it", "a private copy in Cloudflare R2 in Asia-Pacific only when private storage is configured", "off by default", "without extracted text", "delete a retained copy"]) assert.ok(html.includes(value));
  assert.ok(html.includes("Updated 2027-01-01"));
  assert.ok(html.includes("The site owner can view your saved profile, including your contact details, to run this pilot: answering support requests, checking safety and abuse, and checking job matches. Staff can't see it, every view is logged, and we never sell or share it."));
  assert.ok(!html.includes("Your profile is private to your account in this pilot."));
  assert.ok(html.includes("Your tracker, including application notes and referrals, is private to your account."));
  assert.ok(html.includes('href="/privacy"'));assert.ok(!html.includes("fonts.googleapis.com"));assert.ok(!html.includes("fonts.gstatic.com"));assert.ok(response.headers.get("content-security-policy")?.includes("font-src 'self'"));assert.ok(!html.includes("example.com/jobs/paypal"));
});

test("only the exact resume POST has the 2 MiB budget; neighboring routes retain their caps",async()=>{const env={NAUKRI247_API_ORIGIN:"https://api.test"};let calls=0;const upstream:typeof fetch=async()=>{calls++;return Response.json({});};const req=(path:string,size:number,method="POST")=>new Request("https://naukri247.tech"+path,{method,body:new Uint8Array(size)});assert.equal((await forwardAccount(req("/api/profile/resume",2097152),env,upstream)).status,200);assert.equal((await forwardAccount(req("/api/profile/resume?saveVersion=1",2097153),env,upstream)).status,413);assert.equal((await forwardAccount(req("/api/auth/password",8193),env,upstream)).status,413);assert.equal((await forwardAccount(req("/api/profile",262145,"PUT"),env,upstream)).status,413);assert.equal((await forwardAccount(req("/api/profile/resume/",20000),env,upstream)).status,404);assert.equal(calls,1);});

import { cleanLinks, formatDay, formatPeriod, profileCompletion, PROFILE_MAIN, PROFILE_SCRIPT, PROFILE_VIEW_MAIN, resumeReader, resumeReviewSummary, safeHttpUrl, suggestLinkLabel, withDefaultLinks } from "./profile.ts";

test("resume review with no empty sections asks for review without mentioning Empty", () => {
  const sections = {summary:"Found", education:"Check this", experience:"Check this", projects:"Check this", skills:"Found", achievements:"Check this", certifications:"Check this", publications:"Check this"};
  assert.equal(resumeReviewSummary(sections), "We filled all 8 sections. Check each one before saving.");
});

test("resume review names the empty section count, including singular", () => {
  const sections = {summary:"Found", education:"Check this", experience:"Check this", projects:"Check this", skills:"Found", achievements:"Empty", certifications:"Empty", publications:"Empty"};
  assert.equal(resumeReviewSummary(sections), "We filled 5 of 8 sections. 3 sections are marked Empty and need your help.");
  sections.achievements="Check this"; sections.certifications="Check this";
  assert.equal(resumeReviewSummary(sections), "We filled 7 of 8 sections. 1 section is marked Empty and needs your help.");
});

test("resume review summary is computed from section states; no states or all Empty means no clear sections", () => {
  const none = "We read the file but couldn't find clear sections. We've filled what we could — please check the empty parts.";
  assert.equal(resumeReviewSummary({}), none);
  assert.equal(resumeReviewSummary(undefined), none);
  assert.equal(resumeReviewSummary({summary:"Empty",education:"Empty"}), none);
  assert.equal(resumeReviewSummary({summary:"Found",education:"Empty"}), "We filled 1 of 2 sections. 1 section is marked Empty and needs your help.");
});

test("live completion mirrors the API rule (25% each: basics, background, 5 skills, preferences)", () => {
  assert.deepEqual(profileCompletion({}), {checks:{basics:false,background:false,skills:false,preferences:false},percent:0});
  const p = {basics:{name:"A",headline:"B",city:"C"},education:[{institute:"I",degree:"D"}],skills:[1,2,3,4,5].map(i=>({name:"S"+i})),preferences:{roles:["backend"],jobTypes:["full_time"],workModes:["remote"],locations:[" "],remoteIndia:false}};
  assert.deepEqual(profileCompletion(p).checks, {basics:true,background:true,skills:true,preferences:false});
  p.preferences.locations = ["Delhi NCR"]; assert.equal(profileCompletion(p).percent, 100);
  assert.equal(profileCompletion({basics:{name:"A",headline:" ",city:"C"}}).checks.basics, false);
  assert.equal(profileCompletion({experience:[{company:"C",role:"R",type:""}]}).checks.background, false);
  assert.equal(profileCompletion({projects:[{title:"T",oneLiner:"O"}]}).checks.background, true);
});

test("profile links: http(s) only, API-compatible hosts, label suggestions, defaults and cleaning", () => {
  for (const ok of ["https://github.com/student", "http://example.test/a?b=c#d", "https://www.linkedin.com/in/x/", "https://127.0.0.1:8080/x", " https://kaggle.com/u "]) assert.equal(safeHttpUrl(ok), ok.trim(), ok);
  for (const bad of ["javascript:alert(1)", "ftp://example.test", "github.com/x", "https://", "https://user:pw@example.test", "https://exa mple.test", "https://my_site.test", "https://example.test/a|b", "data:text/html,x", "https://example.123", 42, null, "https://" + "a".repeat(2050)]) assert.equal(safeHttpUrl(bad), null, String(bad));
  const cases: [string, string][] = [["https://www.linkedin.com/in/x","LinkedIn"],["github.com/x","GitHub"],["https://gist.github.com/x","GitHub"],["https://leetcode.com/u/x","LeetCode"],["https://codeforces.com/profile/x","Codeforces"],["https://www.naukri.com/code360/profile/x","Code360"],["https://www.naukri.com/jobs","",],["https://www.codingninjas.com/x","Code360"],["https://kaggle.com/x","Kaggle"],["https://www.hackerrank.com/x","HackerRank"],["https://codechef.com/users/x","CodeChef"],["https://stackoverflow.com/users/1","Stack Overflow"],["https://x.medium.com/","Medium"],["https://behance.net/x","Behance"],["https://dribbble.com/x","Dribbble"],["https://example.test","",],["https://notgithub.com/x",""],["","",]];
  for (const [url, label] of cases) assert.equal(suggestLinkLabel(url), label, url);
  assert.deepEqual(withDefaultLinks(undefined), [{label:"LinkedIn",url:""},{label:"GitHub",url:""},{label:"Portfolio",url:""}]);
  assert.deepEqual(withDefaultLinks([{label:"github",url:"https://github.com/x"}]), [{label:"github",url:"https://github.com/x"},{label:"LinkedIn",url:""},{label:"Portfolio",url:""}]);
  assert.equal(withDefaultLinks(Array.from({length:9},(_,i)=>({label:"L"+i,url:"https://e.test/"+i}))).length, 10);
  assert.deepEqual(cleanLinks([{label:"LinkedIn",url:""},{label:" GitHub ",url:" https://github.com/x "},{label:"",url:"https://www.example.test/p"},{label:"Blank",url:"   "}]), [{label:"GitHub",url:"https://github.com/x"},{label:"example.test",url:"https://www.example.test/p"}]);
  assert.equal(cleanLinks(Array.from({length:12},(_,i)=>({label:"L",url:"https://e.test/"+i}))).length, 10);
});

test("dates read like a resume", () => {
  assert.equal(formatPeriod("2023-08", "2027-06", false, true), "Aug 2023 – Jun 2027 (expected)");
  assert.equal(formatPeriod("2024-01", "", true), "Jan 2024 – Present");
  assert.equal(formatPeriod("2024-01", ""), "Jan 2024");
  assert.equal(formatPeriod("", "2025-12"), "Dec 2025");
  assert.equal(formatPeriod(undefined, undefined), "");
  assert.equal(formatDay("2027-07-01"), "1 Jul 2027");
  assert.equal(formatDay(""), "");
});

test("serialised helpers are self-contained and the page script parses", () => {
  const fns = { resumeReviewSummary, profileCompletion, safeHttpUrl, suggestLinkLabel, cleanLinks, withDefaultLinks, formatPeriod, formatDay };
  for (const [name, fn] of Object.entries(fns)) {
    const copy = new Function("return (" + fn.toString() + ")")() as (...args: unknown[]) => unknown;
    for (const args of [[], [{}], ["https://github.com/x"], [[{label:"",url:"https://e.test"}]], ["2024-01", "2025-02", false, true]])
      assert.deepEqual(copy(...args), (fn as (...args: unknown[]) => unknown)(...args), name);
  }
  assert.doesNotThrow(() => new Function(PROFILE_SCRIPT));
  assert.ok(!PROFILE_SCRIPT.includes("</script"));
});

test("profile copy says resume and drops filler; the frame paints before data", () => {
  assert.doesNotMatch(PROFILE_SCRIPT + PROFILE_MAIN, /résumé|Résumé/);
  for (const filler of ["Based on the last saved profile", "Completion is advisory", "Save a little at a time", "never blocks browsing jobs", "No AI is used", "Personalized matching is coming separately", "Your story, in your words", "Add what matters to you", "Opening your profile securely"])
    assert.ok(!(PROFILE_SCRIPT + PROFILE_MAIN).includes(filler), filler);
  assert.ok(!PROFILE_SCRIPT.includes('startsWith("We filled ")'));
  for (const frame of ['class="profile-rail"', 'aria-label="Profile sections"', 'class="profile-main"', 'class="profile-preview"', "Build your profile", "Loading your profile…", "Basics &amp; summary", "Work preferences", "Upload resume"])
    assert.ok(PROFILE_MAIN.includes(frame), frame);
  assert.ok(PROFILE_VIEW_MAIN.includes("Your profile") && PROFILE_VIEW_MAIN.includes("Loading your profile…"));
  assert.equal(PROFILE_VIEW_MAIN.includes("Upload resume"), false);
  assert.equal(PROFILE_VIEW_MAIN.includes("Build your profile"), false);
});

test("shared resume reader enforces the boundary, sends the file with CSRF and stops waiting on errors",async t=>{
  const {read,resumeError}=resumeReader();
  let starts=0,stops=0;
  const file=new File([new Uint8Array(2097152)],"sample.pdf");
  const waiting=()=>{starts++;};
  const large=await read(new File([file,"x"],"large.pdf"),"token",waiting);
  assert.match(large.error!,/over 2 MB/);
  assert.equal(starts,0);
  const previous=globalThis.window;
  t.after(()=>{if(previous)globalThis.window=previous;else Reflect.deleteProperty(globalThis,"window");});
  Object.assign(globalThis,{window:{naukri247Wait:()=>()=>{stops++;}}});
  const request=t.mock.method(globalThis,"fetch",async()=>Response.json({profile:{basics:{name:"Example"}}}));
  assert.equal((await read(file,"token",waiting)).data?.profile.basics.name,"Example");
  const [url,options]=request.mock.calls[0]!.arguments;
  assert.equal(url,"/api/profile/resume");
  assert.equal(options.method,"POST");
  assert.equal(options.headers["X-CSRF-Token"],"token");
  assert.equal(options.body,file);
  request.mock.mockImplementation(async()=>Response.json({code:"resume_busy"},{status:503}));
  assert.match((await read(file,"token",waiting)).error!,/other resumes/);
  request.mock.mockImplementation(async()=>{throw new Error("offline");});
  assert.equal((await read(file,"token",waiting)).error,resumeError("",503));
  assert.equal(starts,3);
  assert.equal(stops,starts);
});
