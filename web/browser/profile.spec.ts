import { expect, test, onlyLoopback } from "./ci-test.ts";
import { isolatedSession } from "./auth-fixture.ts";
import type { Page, TestInfo } from "@playwright/test";
const DISCLAIMER="naukri24x7 is not affiliated with the companies listed. Company names belong to their owners. All applications happen on the employers' own sites.";
test.skip(process.env.NAUKRI247_ACCOUNT_CI!=="1","Requires isolated connected API");
async function capture(page:Page,info:TestInfo,label:string):Promise<void>{await page.evaluate(()=>document.fonts.ready);await page.evaluate(()=>scrollTo(0,0));expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBe(true);const path=info.outputPath(`profile-${label}-${info.project.name}.png`);await page.screenshot({path,fullPage:true});await info.attach(label,{path,contentType:"image/png"});}
async function section(page:Page,name:string):Promise<void>{await page.getByRole("navigation",{name:"Profile sections"}).getByRole("button",{name,exact:true}).click();}
async function save(page:Page):Promise<void>{await page.getByRole("button",{name:"Save profile",exact:true}).click();await expect(page.locator("#profile-save-state")).toContainText("Saved ✓");}
async function known(page:Page,name:string,selected:string):Promise<void>{await page.getByLabel("Find a skill",{exact:true}).fill(name);await page.getByRole("button",{name:new RegExp("^"+selected+" · ")}).click();}

test("first nudge to real student profile, every section, explicit save, reload and repeated edits",async({page,request},info)=>{
  const errors:string[]=[];page.on("pageerror",e=>errors.push(e.message));
  await isolatedSession(page,request,"editor-"+info.project.name,false);await page.goto("/accounts/welcome");
  await expect(page.getByRole("heading",{name:"Complete your profile for personalized job matching"})).toBeVisible();await expect(page.getByRole("button",{name:"Upload résumé",exact:true})).toBeVisible();await page.getByRole("button",{name:"Start from scratch",exact:true}).click();await expect(page).toHaveURL(/\/profile\?edit=1$/);
  await expect(page.getByLabel("Full name",{exact:true})).toHaveValue("Browse Fixture");await expect(page.getByLabel("Profile contact email")).toHaveValue("editor-"+info.project.name+"@example.test");await capture(page,info,"01-unsaved-basics");
  expect((await(await page.request.get("/api/profile")).json()).version).toBe(0);
  await page.getByLabel("Full name",{exact:true}).fill("Student Example");await page.getByLabel("Headline",{exact:true}).fill("Embedded systems student");await page.getByLabel("Current city").fill("Delhi NCR");await page.getByLabel("Summary",{exact:true}).fill("Synthetic student profile. <script>text only</script>");
  await page.getByLabel("Portfolio URL",{exact:true}).fill("https://example.test/student");
  await section(page,"Education");await page.getByRole("button",{name:"+ Add education",exact:true}).click();await page.getByLabel("Institute",{exact:true}).fill("Synthetic Institute");await page.getByLabel("Degree",{exact:true}).fill("BTech");await page.getByLabel("Branch",{exact:true}).fill("ECE");await page.getByLabel("Start month",{exact:true}).fill("2023-08");await page.getByLabel("End / graduation month").fill("2027-06");await page.getByLabel("Expected graduation",{exact:true}).check();await page.getByLabel("CGPA or percentage").fill("8.5/10");await page.getByLabel("Coursework (one per line)").fill("Circuits\nOperating systems");await capture(page,info,"02-education");
  await section(page,"Experience");await capture(page,info,"03-empty-experience");await page.getByRole("button",{name:"+ Add experience",exact:true}).click();await page.getByLabel("Company",{exact:true}).fill("Synthetic Labs");await page.getByLabel("Role",{exact:true}).fill("Firmware intern");await page.getByLabel("Experience type").selectOption("internship");await page.getByLabel("Start month",{exact:true}).fill("2026-05");await page.getByLabel("End month",{exact:true}).fill("2026-07");await page.getByLabel("Experience bullets (one per line)").fill("Built a sensor simulator\nWrote integration checks");await known(page,"golang","Go");await capture(page,info,"04-internship");
  await section(page,"Projects");await page.getByRole("button",{name:"+ Add project",exact:true}).click();await page.getByLabel("Project title").fill("Sensor Sandbox");await page.getByLabel("One-line description").fill("Simulates connected sensors");await page.getByLabel("Your role",{exact:true}).fill("Developer");await page.getByLabel("Team size (1 for solo)").fill("1");await page.getByLabel("Project bullets (one per line)").fill("Designed device emulator\nTested on synthetic messages");await known(page,"verilog","Verilog");await capture(page,info,"05-project");
  await section(page,"Skills");for(const [alias,name]of [["JS","JavaScript"],["python","Python"],["k8s","Kubernetes"],["Postgres","PostgreSQL"],["verilog","Verilog"]])await known(page,alias!,name!);
  await page.getByLabel("Find a skill",{exact:true}).fill("Synthetic simulator");await page.getByRole("button",{name:"Add as custom: Synthetic simulator",exact:true}).click();await expect(page.getByText("Synthetic simulator · Custom",{exact:true})).toBeVisible();await page.getByRole("button",{name:"Move Python up in Languages",exact:true}).click();await expect(page.locator(".profile-skill").first().locator("legend")).toHaveText("Python · Catalog");await capture(page,info,"06-skills-catalog-custom");
  for(const [title,add,label,value]of [["Achievements","+ Add achievement","Achievement","Synthetic award"],["Certifications","+ Add certification","Certification","Synthetic certificate"],["Publications","+ Add publication","Publication title","Synthetic paper"]]){await section(page,title!);await page.getByRole("button",{name:add!,exact:true}).click();await page.getByLabel(label!,{exact:true}).fill(value!);await page.getByLabel("Description",{exact:true}).fill("Created for CI evidence only");await capture(page,info,title!.toLowerCase());}
  await section(page,"Availability");await page.getByLabel("Notice period (days)").fill("30");await page.getByLabel("Earliest joining date").fill("2027-07-01");await page.getByLabel("Graduation date",{exact:true}).fill("2027-06-01");await capture(page,info,"07-availability");
  await section(page,"Work preferences");await page.getByLabel("Embedded / firmware · Both fields",{exact:true}).check();await page.getByLabel("Design verification · Chips & Electronics",{exact:true}).check();await page.getByLabel("Full-time",{exact:true}).check();await page.getByLabel("Remote",{exact:true}).check();await page.getByLabel("Include remote roles open to India",{exact:true}).check();await page.getByLabel("Preferred locations (one per line)").fill("Delhi NCR\nBengaluru");await page.getByLabel("Open to relocate",{exact:true}).check();await capture(page,info,"08-preferences-all-roles");
  expect((await(await page.request.get("/api/profile")).json()).version).toBe(0);await save(page);await expect(page.getByText("100% profile complete",{exact:true})).toBeVisible();await capture(page,info,"09-saved-student");
  await page.reload();await expect(page.getByLabel("Full name",{exact:true})).toHaveValue("Student Example");await expect(page.getByLabel("Summary",{exact:true})).toHaveValue("Synthetic student profile. <script>text only</script>");await capture(page,info,"10-reloaded");
  await section(page,"Projects");await page.getByRole("button",{name:"+ Add project",exact:true}).click();await page.getByLabel("Project title",{exact:true}).nth(1).fill("Second project");await page.getByRole("button",{name:"Move Project 2 up",exact:true}).click();await expect(page.getByLabel("Project title",{exact:true}).first()).toHaveValue("Second project");await save(page);await page.reload();await section(page,"Projects");await expect(page.getByLabel("Project title",{exact:true}).first()).toHaveValue("Second project");await page.locator(".profile-entry").first().getByRole("button",{name:"Remove",exact:true}).click();await save(page);
  await section(page,"Basics & summary");await page.getByLabel("Full name",{exact:true}).fill("");await page.getByLabel("Profile contact email").fill("");await save(page);await page.reload();await expect(page.getByLabel("Full name",{exact:true})).toHaveValue("");await expect(page.getByLabel("Profile contact email")).toHaveValue("");expect((await(await page.request.get("/api/auth/me")).json()).fullName).toBe("Browse Fixture");
  expect(await page.evaluate(()=>({local:Object.keys(localStorage),session:Object.keys(sessionStorage)}))).toEqual({local:[],session:[]});await page.getByRole("link",{name:"Browse jobs",exact:true}).last().click();await expect(page).toHaveURL(/\/jobs$/);expect(errors).toEqual([]);
});

test("experienced profile large save, conflict review, failed save/load and account switching scrub",async({page,request,context},info)=>{
  await isolatedSession(page,request,"experienced-"+info.project.name);await page.goto("/profile?edit=1");await expect(page.getByLabel("Full name",{exact:true})).toBeVisible();
  const boot=await(await page.request.get("/api/auth/me")).json();const headers={Origin:"http://127.0.0.1:4173","X-CSRF-Token":boot.csrf as string};
  const synthetic={basics:{name:"Experienced Example",headline:"Systems engineer",city:"Bengaluru"},summary:"Synthetic experience summary ".repeat(150),experience:[{company:"Example Systems",role:"Engineer",type:"full_time",start:"2020-01",end:"2022-12",bullets:Array.from({length:20},()=>"Synthetic detailed work bullet ".repeat(25))},{company:"Example Devices",role:"Senior engineer",type:"full_time",start:"2022-01",ongoing:true}],experienceOverride:7.5};
  expect(JSON.stringify(synthetic).length).toBeGreaterThan(8192);expect((await page.request.put("/api/profile",{headers,data:{version:0,profile:synthetic}})).status()).toBe(200);
  await page.reload();await expect(page.getByLabel("Full name",{exact:true})).toHaveValue("Experienced Example");await section(page,"Experience");await expect(page.getByLabel("Override full-time years (optional)")).toHaveValue("7.5");await capture(page,info,"11-experienced");
  await page.getByLabel("Start month",{exact:true}).first().fill("2099-01");await page.getByRole("button",{name:"Save profile",exact:true}).click();await expect(page.getByText(/Check .* and try saving again/)).toBeVisible();await expect(page.getByLabel("Start month",{exact:true}).first()).toHaveValue("2099-01");await capture(page,info,"17-validation-retains-draft");await page.getByLabel("Start month",{exact:true}).first().fill("2020-01");
  const second=await context.newPage();await second.goto("/profile?edit=1");await expect(second.getByLabel("Full name",{exact:true})).toBeVisible();await second.getByLabel("Headline",{exact:true}).fill("Newer saved headline");await save(second);
  await page.getByLabel("Role",{exact:true}).first().fill("Draft role retained");await page.getByRole("button",{name:"Save profile",exact:true}).click();await expect(page.getByText(/A newer profile was saved/)).toBeVisible();await expect(page.getByLabel("Role",{exact:true}).first()).toHaveValue("Draft role retained");await capture(page,info,"12-conflict-draft");await page.getByRole("button",{name:"Review saved version",exact:true}).click();await expect(page.getByRole("dialog",{name:"Latest saved profile",exact:true})).toBeVisible();await expect(page.getByRole("heading",{name:"Latest saved profile",exact:true})).toBeInViewport();await capture(page,info,"13-review-saved");await page.getByRole("button",{name:"Replace draft with saved version",exact:true}).click();await expect(page.getByLabel("Role",{exact:true}).first()).toHaveValue("Engineer");await second.close();
  await page.route("**/api/profile",route=>route.request().method()==="PUT"?route.fulfill({status:503,contentType:"application/json",body:'{"code":"unavailable"}'}):route.continue());await page.getByLabel("Role",{exact:true}).first().fill("Offline draft");await page.getByRole("button",{name:"Save profile",exact:true}).click();await expect(page.getByText(/We couldn't save right now/)).toBeVisible();await expect(page.getByLabel("Role",{exact:true}).first()).toHaveValue("Offline draft");await expect(page.locator("#profile-save-state")).toHaveText("Unsaved changes");await capture(page,info,"14-save-unavailable");await page.unroute("**/api/profile");await save(page);
  await page.route("**/api/profile",route=>route.request().method()==="PUT"?route.fulfill({status:413,body:""}):route.continue());await page.getByRole("button",{name:"Save profile",exact:true}).click();await expect(page.getByText(/This profile is too large/)).toBeVisible();await capture(page,info,"19-body-limit-retains-draft");await page.unroute("**/api/profile");
  await page.route("**/api/profile",route=>route.fulfill({status:503,contentType:"application/json",body:'{"code":"unavailable"}'}));await page.reload();await expect(page.getByRole("heading",{name:"Your profile is taking a break"})).toBeVisible();await expect(page.getByLabel("Full name",{exact:true})).toHaveCount(0);await capture(page,info,"15-load-unavailable");await page.unroute("**/api/profile");await page.getByRole("button",{name:"Try again",exact:true}).click();await expect(page.getByLabel("Full name",{exact:true})).toHaveValue("Experienced Example");
  await page.getByLabel("Headline",{exact:true}).fill("Unsaved before sign-out");
  const logout=await context.newPage();await logout.goto("/accounts");await expect(logout.getByRole("heading",{name:"Account settings"})).toBeVisible();await logout.getByRole("button",{name:"Sign out this session",exact:true}).click();await expect(page.getByRole("heading",{name:"Sign in to open your profile"})).toBeVisible();await expect(page.getByLabel("Full name",{exact:true})).toHaveCount(0);await capture(page,info,"16-revoked-scrubbed");await logout.close();
});


test("unsaved draft warns on links and unload, saves cleanly and still scrubs on pagehide",async({page,request},info)=>{
  await isolatedSession(page,request,"leave-"+info.project.name);await page.goto("/profile?edit=1");
  await expect(page.getByLabel("Headline",{exact:true})).toBeVisible();
  await expect(page.getByText(/periods have unknown duration/)).toHaveCount(0);
  await page.getByLabel("Headline",{exact:true}).fill("Unsaved headline");
  const cancelled=page.waitForEvent("dialog");const click=page.getByRole("link",{name:"Browse jobs",exact:true}).last().click();
  const warning=await cancelled;expect(warning.type()).toBe("confirm");await warning.dismiss();await click;
  await expect(page).toHaveURL(/\/profile\?edit=1$/);await expect(page.getByLabel("Headline",{exact:true})).toHaveValue("Unsaved headline");
  const unload=page.waitForEvent("dialog");await page.close({runBeforeUnload:true});const unloadWarning=await unload;
  expect(unloadWarning.type()).toBe("beforeunload");await unloadWarning.dismiss();expect(page.isClosed()).toBe(false);
  await expect(page.getByLabel("Headline",{exact:true})).toHaveValue("Unsaved headline");
  await save(page);await page.reload();await expect(page.getByLabel("Headline",{exact:true})).toHaveValue("Unsaved headline");
  await page.getByLabel("Headline",{exact:true}).fill("Discarded only on confirmation");
  await page.locator(".account-menu summary").click();const accepted=page.waitForEvent("dialog");const leave=page.locator('.nav a[href="/accounts"]').click();
  const acceptWarning=await accepted;expect(acceptWarning.type()).toBe("confirm");await acceptWarning.accept();await leave;
  await expect(page).toHaveURL(/\/accounts/);await page.goto("/profile?edit=1");
  await expect(page.getByLabel("Headline",{exact:true})).toHaveValue("Unsaved headline");
  await page.getByLabel("Headline",{exact:true}).fill("Scrub this draft");
  await page.evaluate(()=>dispatchEvent(new Event("pagehide")));
  await expect(page.locator("#profile-editor")).toBeEmpty();
  await page.reload();await expect(page.getByLabel("Headline",{exact:true})).toHaveValue("Unsaved headline");
});

test("frame paints first and the four profile calls run in one parallel wave",async({page,request},info)=>{
  await isolatedSession(page,request,"wave-"+info.project.name);
  const wanted=["/api/auth/me","/api/profile","/api/profile/catalog","/api/profile/resume"],started:Record<string,number>={},finished:Record<string,number>={};
  // 800 ms of added latency per call: four sequential calls would need at least 3.2 s.
  await page.route(url=>wanted.includes(url.pathname),async route=>{if(route.request().method()!=="GET")return route.continue();const path=new URL(route.request().url()).pathname;started[path]??=Date.now();const response=await route.fetch();await new Promise(resolve=>setTimeout(resolve,800));finished[path]??=Date.now();await route.fulfill({response});});
  await page.goto("/profile?edit=1",{waitUntil:"domcontentloaded"});
  await expect(page.locator("#profile-save-state")).toHaveText("Loading your profile…");
  await expect(page.getByRole("heading",{name:"Build your profile",exact:true})).toBeVisible();await expect(page.getByRole("navigation",{name:"Profile sections"})).toBeVisible();await expect(page.locator(".profile-rail .profile-resume")).toBeVisible();
  if(info.project.name==="desktop-1280")await expect(page.locator(".profile-preview")).toBeVisible();
  const loading=info.outputPath(`profile-00-loading-frame-${info.project.name}.png`);await page.screenshot({path:loading});await info.attach("00-loading-frame",{path:loading,contentType:"image/png"});
  await expect(page.getByLabel("Full name",{exact:true})).toBeVisible();
  expect(Object.keys(started).sort()).toEqual([...wanted].sort());
  const firstStart=Math.min(...Object.values(started)),lastStart=Math.max(...Object.values(started)),firstEnd=Math.min(...Object.values(finished)),lastEnd=Math.max(...Object.values(finished));
  expect(lastStart).toBeLessThan(firstEnd);expect(lastEnd-firstStart).toBeLessThan(2400);
  await page.unrouteAll({behavior:"ignoreErrors"});
});

test("window focus and visibility never hide the editor or drop the upload click; session checks are silent and throttled",async({page,request},info)=>{
  await isolatedSession(page,request,"focus-"+info.project.name);await page.clock.install();
  await page.goto("/profile?edit=1");await expect(page.getByLabel("Headline",{exact:true})).toBeVisible();
  let checks=0;page.on("request",r=>{if(new URL(r.url()).pathname==="/api/auth/me")checks++;});
  await page.getByLabel("Headline",{exact:true}).fill("Draft kept through focus changes");
  const editor=page.locator("#profile-editor"),upload=page.getByRole("button",{name:"Upload resume",exact:true});
  const flip=()=>page.evaluate(()=>{dispatchEvent(new Event("blur"));document.dispatchEvent(new Event("visibilitychange"));dispatchEvent(new Event("focus"));});
  const shown=()=>editor.evaluate(e=>!(e as HTMLElement).hidden&&getComputedStyle(e).display!=="none"&&e.querySelector(".profile-shell")!==null);
  for(let i=0;i<5;i++){await flip();expect(await shown()).toBe(true);}
  expect(checks).toBe(0);
  for(let i=0;i<2;i++){const chooser=page.waitForEvent("filechooser");await flip();await upload.click();await chooser;}
  // Past the 60 s throttle: one silent check, held in flight while the user keeps working.
  await page.clock.fastForward(61_000);
  let release!:()=>void;const held=new Promise<void>(resolve=>{release=()=>resolve();});
  await page.route("**/api/auth/me",async route=>{const response=await route.fetch();await held;await route.fulfill({response});});
  const answered=page.waitForResponse(response=>new URL(response.url()).pathname==="/api/auth/me");
  await flip();await flip();expect(await shown()).toBe(true);
  const chooser=page.waitForEvent("filechooser");await upload.click();await chooser;
  await expect(page.getByLabel("Headline",{exact:true})).toHaveValue("Draft kept through focus changes");
  release();await answered;expect(checks).toBe(1);expect(await shown()).toBe(true);await page.unroute("**/api/auth/me");
  // Unreachable server: a quiet notice; nothing hidden, nothing scrubbed.
  await page.clock.fastForward(61_000);
  await page.route("**/api/auth/me",route=>route.fulfill({status:503,contentType:"application/json",body:'{"code":"unavailable"}'}));await flip();
  await expect(page.getByText("We can't reach our servers right now. Your draft is still here.",{exact:true})).toBeVisible();
  await expect(page.getByLabel("Headline",{exact:true})).toHaveValue("Draft kept through focus changes");expect(await shown()).toBe(true);await capture(page,info,"18-session-check-unreachable");
  await page.unroute("**/api/auth/me");await page.getByRole("button",{name:"Check again",exact:true}).click();await expect(page.locator("#profile-connection")).toHaveCount(0);
  // A different session (account switched elsewhere) scrubs the page.
  await page.clock.fastForward(61_000);
  await page.route("**/api/auth/me",async route=>{const response=await route.fetch();await route.fulfill({response,json:{...await response.json(),sessionId:"another-session"}});});await flip();
  await expect(page.getByRole("heading",{name:"Sign in to open your profile"})).toBeVisible();await expect(page.getByLabel("Headline",{exact:true})).toHaveCount(0);await capture(page,info,"20-session-changed-scrubbed");
  await page.unroute("**/api/auth/me");
});

test("rail, editor and live structured preview at 360, 1024 and 1280 in both themes, with the footer disclaimer",async({page,request},info)=>{
  const errors:string[]=[];page.on("pageerror",e=>errors.push(e.message));
  await isolatedSession(page,request,"layout-"+info.project.name);await page.goto("/profile?edit=1");await expect(page.getByLabel("Full name",{exact:true})).toBeVisible();
  const boot=await(await page.request.get("/api/auth/me")).json();const skill=(name:string,group="languages")=>({name,custom:false,group,level:"",years:null});
  const profile={basics:{name:"Layout Example",headline:"Firmware and backend student",city:"Delhi NCR",contactEmail:"layout@example.test",phone:"+91 90000 00000",links:[{label:"GitHub",url:"https://github.com/layout-example"},{label:"LeetCode",url:"https://leetcode.com/u/layout-example"}]},summary:"Synthetic profile for layout checks.",
    education:[{institute:"Synthetic Institute of Technology",degree:"BTech",branch:"Electronics and Communication",start:"2023-08",end:"2027-06",expectedGraduation:true,grade:"8.7/10",coursework:["Digital design","Operating systems"]}],
    experience:[{company:"Example Devices",role:"Firmware intern",type:"internship",start:"2026-05",end:"2026-07",location:"Bengaluru",workMode:"hybrid",skills:[skill("Python")],bullets:["Built a sensor simulator","Wrote integration checks"]}],
    projects:[{title:"Sensor Sandbox",oneLiner:"Simulates connected sensors for testing.",role:"Developer",teamSize:1,start:"2025-01",end:"2025-04",links:[{label:"Code",url:"https://github.com/layout-example/sandbox"}],skills:[skill("Go")],bullets:["Designed the device emulator"]}],
    skills:[skill("Python"),skill("Go"),skill("JavaScript"),skill("PostgreSQL","databases"),skill("Kubernetes","cloud_devops")],
    achievements:[{title:"Synthetic hackathon winner",issuer:"Example Club",date:"2025-03-01",description:"Created for CI evidence only"}],
    preferences:{jobTypes:["internship"],workModes:["remote","hybrid"],locations:["Delhi NCR"],remoteIndia:true}};
  expect((await page.request.put("/api/profile",{headers:{Origin:"http://127.0.0.1:4173","X-CSRF-Token":boot.csrf as string},data:{version:0,profile}})).status()).toBe(200);
  await page.reload();await expect(page.getByLabel("Full name",{exact:true})).toHaveValue("Layout Example");
  const mobile=info.project.name==="mobile-360",preview=page.locator(".profile-preview"),main=page.locator(".profile-main");
  const showPreview=async()=>{if(mobile){await page.getByRole("button",{name:"Preview",exact:true}).click();await expect(main).toBeHidden();}await expect(preview).toBeVisible();};
  const showEditor=async()=>{if(mobile){await page.getByRole("button",{name:"Edit",exact:true}).click();await expect(preview).toBeHidden();}await expect(main).toBeVisible();};
  if(mobile)await expect(preview).toBeHidden();
  await showPreview();
  await expect(preview.locator(".preview-name")).toHaveText("Layout Example");await expect(preview).toContainText("Delhi NCR · layout@example.test · +91 90000 00000");
  await expect(preview.getByText("Synthetic Institute of Technology",{exact:true})).toHaveJSProperty("tagName","STRONG");
  for(const text of ["BTech · Electronics and Communication","Aug 2023 – Jun 2027 (expected) · Grade 8.7/10","Coursework: Digital design, Operating systems","Firmware intern · Internship","May 2026 – Jul 2026 · Bengaluru · Hybrid","Developer · Solo · Jan 2025 – Apr 2025","Example Club · 1 Mar 2025","Delhi NCR · remote roles open to India"])await expect(preview).toContainText(text);
  for(const [name,href]of [["GitHub","https://github.com/layout-example"],["LeetCode","https://leetcode.com/u/layout-example"],["Code","https://github.com/layout-example/sandbox"]] as [string,string][]){const link=preview.getByRole("link",{name,exact:true});await expect(link).toHaveAttribute("href",href);await expect(link).toHaveAttribute("target","_blank");await expect(link).toHaveAttribute("rel","noopener noreferrer");}
  await expect(preview.locator(".entry-bullets li")).toHaveCount(3);await expect(preview.locator(".entry-skills .chip")).toHaveCount(5);
  for(const empty of ["Add certifications","Add publications","Add availability"])await expect(preview.getByRole("button",{name:empty,exact:true})).toBeVisible();
  await capture(page,info,"23-preview-structured");
  // Live: the preview follows the unsaved draft.
  await showEditor();await page.getByLabel("Full name",{exact:true}).fill("Live Preview Name");
  await section(page,"Certifications");await page.getByRole("button",{name:"+ Add certification",exact:true}).click();await page.getByLabel("Certification",{exact:true}).fill("Synthetic certificate");await page.getByLabel("Issuer",{exact:true}).fill("Example Board");
  await showPreview();await expect(preview.locator(".preview-name")).toHaveText("Live Preview Name");await expect(preview.getByText("Synthetic certificate",{exact:true})).toHaveJSProperty("tagName","STRONG");await expect(preview.getByRole("button",{name:"Add certifications",exact:true})).toHaveCount(0);
  await expect(page.getByText("75% profile complete",{exact:true})).toBeAttached();
  await preview.getByRole("button",{name:"Add publications",exact:true}).click();await expect(page.getByRole("heading",{name:"Publications",exact:true})).toBeVisible();await expect(main).toBeVisible();
  await page.getByRole("button",{name:"Save profile",exact:true}).click();await expect(page.locator("#profile-save-state")).toContainText("Saved ✓");
  for(const theme of ["dark","light"]){
    if(await page.locator("html").getAttribute("data-theme")!==theme)await page.getByRole("button",{name:/theme/i}).click();
    await expect(page.locator("html")).toHaveAttribute("data-theme",theme);await expect(page.locator("#profile-save-state")).toContainText("Saved ✓");await expect(page.locator(".profile-main .profile-section")).toBeVisible();
    for(const width of mobile?[360]:[1280,1024]){
      await page.setViewportSize({width,height:900});await page.evaluate(()=>document.fonts.ready);
      const box=async(selector:string)=>(await page.locator(selector).boundingBox())!;
      const shell=await box(".profile-shell"),rail=await box(".profile-rail"),editor=await box(".profile-main"),inner=await page.evaluate(()=>document.documentElement.clientWidth);
      expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBe(true);
      if(width>=1024){const side=await box(".profile-preview");expect(rail.x+rail.width).toBeLessThanOrEqual(editor.x);expect(editor.x+editor.width).toBeLessThanOrEqual(side.x);expect(shell.width).toBeGreaterThanOrEqual(inner-50);await expect(page.locator(".profile-viewbar")).toBeHidden();
        for(const sticky of [".profile-rail",".profile-preview"])expect(await page.locator(sticky).evaluate(e=>getComputedStyle(e).position)).toBe("sticky");}
      else{expect(editor.y).toBeGreaterThanOrEqual(rail.y+rail.height);await expect(preview).toBeHidden();}
      await capture(page,info,`24-layout-${width}-${theme}`);
      if(width<1024){await showPreview();await capture(page,info,`24-layout-${width}-${theme}-preview`);await showEditor();}
    }
  }
  if(!mobile)await page.setViewportSize({width:1280,height:900});
  for(const path of ["/jobs","/profile"]){await page.goto(path);await expect(page.locator("footer .footer-note")).toHaveText(DISCLAIMER);await expect(page.locator('footer a[href="/privacy"]')).toBeVisible();}
  expect(errors).toEqual([]);
});

test("profile links: default rows, label picker, host suggestion, custom label, http(s) only and up to 10",async({page,request},info)=>{
  await isolatedSession(page,request,"links-"+info.project.name);await page.goto("/profile?edit=1");await expect(page.getByLabel("Full name",{exact:true})).toBeVisible();
  for(const [i,label]of ["LinkedIn","GitHub","Portfolio"].entries()){await expect(page.getByLabel(label+" URL",{exact:true})).toHaveValue("");await expect(page.getByLabel("Label for link "+(i+1),{exact:true})).toHaveValue(label);}
  await page.getByLabel("GitHub URL",{exact:true}).fill("https://github.com/links-example");
  const add=page.getByRole("button",{name:"+ Add link",exact:true}),url=(i:number)=>page.locator(`#profile-link-${i}-url`);
  await add.click();await expect(url(3)).toBeFocused();await expect(page.getByLabel("Link URL",{exact:true})).toHaveCount(1);
  await url(3).fill("https://leetcode.com/u/links-example");await expect(page.getByLabel("Label for link 4",{exact:true})).toHaveValue("LeetCode");await expect(page.getByLabel("LeetCode URL",{exact:true})).toHaveValue("https://leetcode.com/u/links-example");
  await add.click();await page.getByLabel("Label for link 5",{exact:true}).selectOption("Other");await page.getByLabel("Custom label for link 5",{exact:true}).fill("Blog");await page.getByLabel("Blog URL",{exact:true}).fill("https://blog.example.test/links");
  await add.click();await url(5).fill("javascript:alert(1)");await url(5).press("Tab");
  await expect(page.getByText("Use a full link that starts with https://",{exact:true})).toBeVisible();await expect(url(5)).toHaveAttribute("aria-invalid","true");
  await page.getByRole("button",{name:"Save profile",exact:true}).click();
  await expect(page.getByText("Check your profile links: each one needs a full link that starts with https://. Your draft is still here.",{exact:true})).toBeVisible();
  expect((await(await page.request.get("/api/profile")).json()).version).toBe(0);
  await url(5).fill("codeforces.com/profile/links-example");await url(5).press("Tab");
  await expect(url(5)).toHaveValue("https://codeforces.com/profile/links-example");await expect(page.getByLabel("Label for link 6",{exact:true})).toHaveValue("Codeforces");await expect(page.getByText("Use a full link that starts with https://",{exact:true})).toHaveCount(0);
  await capture(page,info,"21-links-editor");
  if(info.project.name==="mobile-360")await page.getByRole("button",{name:"Preview",exact:true}).click();
  const preview=page.locator(".profile-preview");
  for(const [name,href]of [["GitHub","https://github.com/links-example"],["LeetCode","https://leetcode.com/u/links-example"],["Blog","https://blog.example.test/links"],["Codeforces","https://codeforces.com/profile/links-example"]] as [string,string][]){const link=preview.getByRole("link",{name,exact:true});await expect(link).toHaveAttribute("href",href);await expect(link).toHaveAttribute("target","_blank");await expect(link).toHaveAttribute("rel","noopener noreferrer");}
  for(const empty of ["LinkedIn","Portfolio"])await expect(preview.getByRole("link",{name:empty})).toHaveCount(0);
  await capture(page,info,"22-links-preview");
  if(info.project.name==="mobile-360")await page.getByRole("button",{name:"Edit",exact:true}).click();
  await save(page);
  expect((await(await page.request.get("/api/profile")).json()).profile.basics.links).toEqual([{label:"GitHub",url:"https://github.com/links-example"},{label:"LeetCode",url:"https://leetcode.com/u/links-example"},{label:"Blog",url:"https://blog.example.test/links"},{label:"Codeforces",url:"https://codeforces.com/profile/links-example"}]);
  await page.reload();await expect(page.getByLabel("GitHub URL",{exact:true})).toHaveValue("https://github.com/links-example");
  for(const label of ["LinkedIn","Portfolio"])await expect(page.getByLabel(label+" URL",{exact:true})).toHaveValue("");
  await page.getByRole("button",{name:"Remove Blog link",exact:true}).click();await expect(page.getByLabel("Blog URL",{exact:true})).toHaveCount(0);
  for(let i=0;i<5;i++)await add.click();
  await expect(page.locator(".profile-link")).toHaveCount(10);await expect(add).toBeDisabled();await expect(page.getByText("Up to 10 links.",{exact:true})).toBeVisible();
});

test("welcome file picker cancels, retries and opens an unsaved review with the original file",async({page,request},info)=>{
  await isolatedSession(page,request,"welcome-"+info.project.name,false);
  let reads=0,acks=0;
  page.on("request",req=>{
    if(req.method()!=="POST")return;
    if(req.url().endsWith("/api/profile/resume"))reads++;
    if(req.url().endsWith("/api/account/profile-prompt"))acks++;
  });
  await page.goto("/accounts/welcome");
  const upload=page.getByRole("button",{name:"Upload résumé",exact:true});
  const pending=async()=> (await (await page.request.get("/api/auth/me")).json()).profilePrompt;
  async function choose(key?:string){
    const chooser=page.waitForEvent("filechooser");
    if(key)await upload.press(key);else await upload.click();
    return chooser;
  }
  await expect(upload).toBeVisible();
  const phone=info.project.name==="mobile-360";
  await page.setViewportSize(phone?{width:360,height:640}:{width:1280,height:900});
  await page.evaluate(()=>document.fonts.ready);
  const theme=page.locator(".header button[name=theme]");
  const viewportShot=(state:string)=>page.screenshot({animations:"disabled",path:info.outputPath(`profile-welcome-${state}-${info.project.name}.png`),fullPage:false});
  async function normalShot(state:string){
    await page.evaluate(()=>{(document.activeElement as HTMLElement)?.blur();window.scrollTo({top:0,behavior:"instant"});});
    await expect(page.locator(".account-intro .wordmark")).toBeInViewport({ratio:1});
    await viewportShot(state);
  }
  if(phone){
    for(const mode of ["light","dark"]){
      if(await page.locator("html").getAttribute("data-theme")!==mode)await theme.click();
      await expect(page.locator("html")).toHaveAttribute("data-theme",mode);
      await page.mouse.move(0,0);
      for(const width of [320,390,360]){
        await page.setViewportSize({width,height:640});
        const boxes=await Promise.all([page.locator(".account-intro .wordmark"),page.locator(".account-menu summary"),theme].map(async (item,index)=>{
          await expect(item).toBeVisible();
          if(index>0){
            await expect(item).toHaveCSS("background-color",/^rgb\(\d+, \d+, \d+\)$/);
            await expect(item).toHaveCSS("opacity","1");
          }
          return item.evaluate(el=>{const {left,right,top,bottom}=el.getBoundingClientRect();return {left,right,top,bottom};});
        }));
        for(const [i,a] of boxes.entries()){
          expect(a.left).toBeGreaterThanOrEqual(0);
          expect(a.right).toBeLessThanOrEqual(width);
          for(const b of boxes.slice(i+1))
            expect(a.right<=b.left||b.right<=a.left||a.bottom<=b.top||b.bottom<=a.top,JSON.stringify({width,mode,a,b})).toBe(true);
        }
      }
      await normalShot("normal-"+mode);
    }
  }else await normalShot("normal");
  const notice=page.locator(".profile-choice + .welcome-notice[role=status]");
  const initial=page.url();
  await (await choose()).setFiles([]);
  await expect(upload).toBeEnabled();
  expect(page.url()).toBe(initial);
  expect(await pending()).toBe(true);
  await expect(page.locator(".account-message")).toHaveCount(0);
  await (await choose("Enter")).setFiles({name:"large.pdf",mimeType:"application/pdf",buffer:Buffer.alloc(2097153)});
  await expect(page.locator(".account-message")).toContainText("over 2 MB");
  await expect(notice).toBeInViewport({ratio:1});
  expect(reads).toBe(0);
  const sample="fixtures/resumes/synthetic.pdf";
  await page.route("**/api/profile/resume",route=>route.fulfill({status:503,json:{code:"resume_busy"}}),{times:1});
  await (await choose("Space")).setFiles(sample);
  await expect(page.locator(".account-message")).toContainText("reading other resumes");
  await expect(page.getByRole("button",{name:"Start from scratch"})).toBeEnabled();
  await expect(page.getByRole("button",{name:"Skip for now"})).toBeEnabled();
  expect(page.url()).toBe(initial);
  expect(acks).toBe(0);
  expect(await pending()).toBe(true);
  await expect(notice).toBeInViewport({ratio:1});
  await viewportShot("error");
  let release!:()=>void;
  const gate=new Promise<void>(resolve=>{release=resolve;});
  await page.route("**/api/profile/resume",async route=>{await gate;await route.continue();},{times:1});
  await (await choose()).setFiles(sample);
  try{
    await expect(page.locator(".brand-wait:visible").getByRole("status")).toHaveText("READING YOUR RESUME");
    await expect(notice).toHaveText("Reading your resume…");
    await expect(notice).not.toHaveClass(/account-message/);
    expect(acks).toBe(0);
    await capture(page,info,"welcome-reading");
  }finally{release();}
  await expect(page).toHaveURL(/\/profile\?edit=1$/);
  await expect(page.getByRole("heading",{name:"Review your resume draft"})).toBeVisible();
  await expect(page.getByLabel("Full name",{exact:true})).toHaveValue("Synthetic Candidate");
  expect(acks).toBe(1);
  expect(await pending()).toBe(false);
  expect((await (await page.request.get("/api/profile")).json()).version).toBe(0);
  await capture(page,info,"welcome-review");
  await page.getByLabel("Keep a private copy of my resume").check();
  await page.getByRole("button",{name:"Looks good — save profile",exact:true}).click();
  await expect(page.getByText("Profile saved and private resume copy kept.",{exact:true})).toBeVisible();
});
