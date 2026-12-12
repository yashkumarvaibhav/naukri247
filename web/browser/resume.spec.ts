import { test, expect } from "./ci-test.ts";
import { isolatedSession } from "./auth-fixture.ts";
import type { Page,Route,TestInfo } from "@playwright/test";
import path from "node:path";
import { resumeReviewSummary } from "../src/profile.ts";

const fixture=(file:string)=>path.resolve("fixtures/resumes",file);
async function capture(page:Page,info:TestInfo,name:string,fullPage=true){await page.evaluate(()=>{scrollTo({top:0,left:0,behavior:"instant"});return document.fonts.ready;});expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1)).toBe(true);const target=info.outputPath(`resume-${name}-${info.project.name}.png`);await page.screenshot({path:target,fullPage});await info.attach(name,{path:target,contentType:"image/png"});}
async function upload(page:Page,file="synthetic.pdf"){await page.getByLabel("Upload resume",{exact:true}).setInputFiles(fixture(file));}
// Uploads and returns the API's per-section states, so summaries are checked against whatever the parser returned.
async function uploadRead(page:Page,file:string):Promise<Record<string,string>>{let data:{sections:Record<string,string>}|undefined;const handler=async(route:Route)=>{if(route.request().method()!=="POST"){await route.fallback();return;}const res=await route.fetch();data=await res.json() as {sections:Record<string,string>};await route.fulfill({response:res});};await page.route("**/api/profile/resume",handler);await upload(page,file);await expect.poll(()=>data!==undefined).toBe(true);await page.unroute("**/api/profile/resume",handler);expect(Object.keys(data!.sections).length).toBe(8);return data!.sections;}
const NO_SECTIONS="We read the file but couldn't find clear sections. We've filled what we could — please check the empty parts.";
async function save(page:Page){await page.getByRole("button",{name:"Looks good — save profile",exact:true}).click();await expect(page.locator("#profile-save-state")).toContainText("Saved ✓");}

test.beforeEach(async({page,request},info)=>{test.skip(process.env.NAUKRI247_ACCOUNT_CI!=="1","Needs isolated API and generated synthetic files");await isolatedSession(page,request,"resume-"+info.project.name);await page.goto("/profile?edit=1");await expect(page.getByLabel("Full name",{exact:true})).toBeVisible();});

test("PDF upload review edit save reload and optional private copy delete",async({page},info)=>{
  const errors:string[]=[];page.on("pageerror",e=>errors.push(e.message));
  await expect(page.getByLabel("Keep a private copy of my resume")).toHaveCount(0);await upload(page);
  await expect(page.getByRole("heading",{name:"Review your resume draft",exact:true})).toBeVisible();await expect(page.getByText("We filled all 8 sections. Check each one before saving.",{exact:true})).toBeVisible();
  await expect(page.getByLabel("Full name",{exact:true})).toHaveValue("Synthetic Candidate");expect((await (await page.request.get("/api/profile")).json()).version).toBe(0);
  const card=(title:string)=>page.locator(".resume-card").filter({has:page.getByRole("heading",{name:title,exact:true})});
  await expect(card("Contact & links").locator(".entry-title strong")).toHaveText("Synthetic Candidate");await expect(card("Contact & links")).not.toContainText("Synthetic Candidate ·");
  await expect(card("Education").locator(".entry-title strong")).toHaveText("Example Institute");await expect(card("Education").locator(".entry-sub")).toHaveText("BTech · Computing");await expect(card("Education")).toContainText("Jan 2020 – Dec 2023");
  await expect(card("Experience").locator(".entry-title strong")).toHaveText("Example Company");await expect(card("Experience").locator(".entry-bullets li")).toHaveCount(1);
  await expect(card("Projects").locator(".entry-title strong")).toHaveText("Fixture engine");await expect(card("Projects").locator(".chips .chip").filter({hasText:/^Java$/})).toHaveCount(1);
  await expect(card("Skills").locator(".entry-skills .chip")).toHaveCount(4);await expect(card("Achievements").locator(".entry-title strong")).toHaveText("Example award");
  await expect(card("Work preferences")).toContainText("Nothing found.");
  await expect(page.getByLabel("Keep a private copy of my resume")).not.toBeChecked();await page.getByLabel("Headline",{exact:true}).fill("Reviewed synthetic headline");await capture(page,info,"review");
  await page.getByLabel("Keep a private copy of my resume").check();await save(page);await expect(page.getByText("Profile saved and private resume copy kept.",{exact:true})).toBeVisible();await expect(page.getByRole("button",{name:"Delete copy",exact:true})).toHaveCount(1);await capture(page,info,"saved-copy");
  await page.reload();await expect(page.getByLabel("Headline",{exact:true})).toHaveValue("Reviewed synthetic headline");await expect(page.getByRole("button",{name:"Delete copy",exact:true})).toBeVisible();await page.getByRole("button",{name:"Delete copy",exact:true}).click();await expect(page.getByText("Private resume copy deleted. Your saved profile is unchanged.",{exact:true})).toBeVisible();await expect(page.getByRole("button",{name:"Delete copy",exact:true})).toHaveCount(0);expect(errors).toEqual([]);
});

test("DOCX import preserves saved sections until explicit per-section merge",async({page},info)=>{
  await page.getByLabel("Full name",{exact:true}).fill("My saved name");await page.getByLabel("Summary",{exact:true}).fill("My saved summary");await page.getByRole("button",{name:"Save profile",exact:true}).click();await expect(page.locator("#profile-save-state")).toContainText("Saved ✓");
  await upload(page,"synthetic.docx");await expect(page.getByRole("heading",{name:"Review your resume draft",exact:true})).toBeVisible();await expect(page.getByLabel("Full name",{exact:true})).toHaveValue("My saved name");await expect(page.getByLabel("Summary",{exact:true})).toHaveValue("My saved summary");
  await page.getByLabel("Education import choice",{exact:true}).selectOption("add");await page.getByLabel("Summary import choice",{exact:true}).selectOption("use");await expect(page.getByLabel("Summary",{exact:true})).toHaveValue("Synthetic résumé for CI only.");await capture(page,info,"merge");await save(page);await page.reload();await expect(page.getByLabel("Full name",{exact:true})).toHaveValue("My saved name");await expect(page.getByLabel("Summary",{exact:true})).toHaveValue("Synthetic résumé for CI only.");await page.getByRole("button",{name:"Education",exact:true}).click();await expect(page.getByLabel("Institute",{exact:true})).toHaveValue("Example Institute");expect((await (await page.request.get("/api/profile/resume")).json()).copies).toEqual([]);
});

const cases=[
 ["wrong.pdf","We can read PDF or Word (.docx) files. Please upload one of those, or fill your profile by hand."],
 ["huge.pdf","That file is over 2 MB. Try exporting a smaller PDF, or fill your profile by hand."],
 ["password.pdf","This PDF is password-protected, so we can't read it. Upload an unlocked copy or fill your profile by hand."],
 ["scanned.pdf","This looks like a scanned image — there's no text we can read. Upload a PDF exported from Word/Docs/LaTeX, or fill your profile by hand."],
 ["broken.pdf","We read the file but couldn't find clear sections. We've filled what we could — please check the empty parts."],
 ["many-pages.pdf","This file needs more resources than we can safely use. Try a shorter PDF, or fill your profile by hand."],
 ["zip-bomb.docx","This file needs more resources than we can safely use. Try a shorter PDF, or fill your profile by hand."],
];
test("specific file errors retain the draft and manual way forward",async({page},info)=>{await page.getByLabel("Headline",{exact:true}).fill("Draft retained");for(const [file,message]of cases){await upload(page,file);await expect(page.getByRole("alert")).toHaveText(message!);await expect(page.getByLabel("Headline",{exact:true})).toHaveValue("Draft retained");await capture(page,info,"error-"+file);}await page.getByRole("button",{name:"Start from scratch",exact:true}).click();await expect(page.getByLabel("Headline",{exact:true})).toHaveValue("Draft retained");expect((await (await page.request.get("/api/profile")).json()).version).toBe(0);});

test("no sections and transport timeout concurrency rate-limit unavailable messages",async({page},info)=>{
  const summary=page.locator(".resume-import > [role=status]");
  // A partial resume: some sections filled, some Empty; the line is computed from the returned states.
  const partial=await uploadRead(page,"partial.pdf");const states=Object.values(partial);expect(states).toContain("Empty");expect(states.some(state=>state!=="Empty")).toBe(true);
  await expect(summary).toHaveText(resumeReviewSummary(partial));await expect(summary).toHaveText(/^We filled \d+ of 8 sections\. \d+ sections? (?:is|are) marked Empty and needs? your help\.$/);await expect(page.locator(".resume-card .chip").filter({hasText:"Empty"}).first()).toBeVisible();await capture(page,info,"partial");
  // No recognisable sections at all (deterministic): every state Empty shows the UX §6 line; the API's message text is never shown.
  const empty={summary:"Empty",education:"Empty",experience:"Empty",projects:"Empty",skills:"Empty",achievements:"Empty",certifications:"Empty",publications:"Empty"};
  const blank={basics:{name:"Synthetic Candidate"},summary:"",education:[],experience:[],projects:[],skills:[],achievements:[],certifications:[],publications:[],availability:{},preferences:{}};
  await page.route("**/api/profile/resume",route=>route.request().method()==="POST"?route.fulfill({status:200,contentType:"application/json",body:JSON.stringify({profile:blank,sections:empty,message:"API wording the page does not show"})}):route.continue());
  await upload(page,"unknown.pdf");await expect(summary).toHaveText(NO_SECTIONS);await expect(page.getByText("API wording the page does not show")).toHaveCount(0);
  for(const title of ["Education","Experience","Projects","Skills","Summary"])await expect(page.locator(".resume-card").filter({has:page.getByRole("heading",{name:title,exact:true})}).locator(".resume-card-head .chip")).toHaveText("Empty");
  await capture(page,info,"unknown-sections");await page.unroute("**/api/profile/resume");
  // The real unstructured fixture still gets a sensible review line for whatever the parser returns now.
  const unknown=await uploadRead(page,"unknown.pdf");await expect(summary).toHaveText(resumeReviewSummary(unknown));
  await expect(summary).toHaveText(/^(?:We filled all 8 sections\. Check each one before saving\.|We filled \d+ of 8 sections\. \d+ sections? (?:is|are) marked Empty and needs? your help\.|We read the file but couldn't find clear sections\. .+)$/);
  await expect(page.getByRole("alert")).toHaveCount(0);await expect(page.getByLabel("Full name",{exact:true})).toHaveValue("Synthetic Candidate");await capture(page,info,"unknown-real");
  for(const [code,status,message]of [["resume_timeout",422,"Reading this file took too long. Try a simpler PDF, or fill your profile by hand."],["resume_busy",503,"We're reading other resumes right now. Please try again in a moment."],["resume_rate_limited",429,"You've reached the resume upload limit. Please wait before trying again."],["unavailable",503,"We couldn't read the resume right now. Try again, or fill your profile by hand."]] as const){await page.route("**/api/profile/resume",route=>route.request().method()==="POST"?route.fulfill({status,contentType:"application/json",body:JSON.stringify({code})}):route.continue());await upload(page);await expect(page.getByRole("alert")).toHaveText(message);await capture(page,info,"error-"+code);await page.unroute("**/api/profile/resume");}
});

test("storage off hides consent and both headers fit and support keyboard signout",async({page,context},info)=>{
  await page.route("**/api/profile/resume",route=>route.request().method()==="GET"?route.fulfill({status:200,contentType:"application/json",body:'{"storageEnabled":false,"copies":[]}'}):route.continue());await page.reload();await upload(page);await expect(page.getByRole("heading",{name:"Review your resume draft",exact:true})).toBeVisible();await expect(page.getByLabel("Keep a private copy of my resume")).toHaveCount(0);await save(page);
  const header=page.locator("header");for(const title of ["Sign in","Sign up","What we serve","How it works","Experience"])await expect(header.getByRole("link",{name:title,exact:true})).toHaveCount(0);await expect(header.locator(".wordmark")).toHaveAttribute("href","/jobs");await page.goto("/");await expect(page).toHaveURL(/\/jobs$/);await capture(page,info,"app-header");
  const menu=page.locator(".account-menu summary");await menu.focus();await page.keyboard.press("Enter");await expect(page.getByRole("link",{name:"Account settings",exact:true})).toBeVisible();await page.keyboard.press("Escape");await expect(menu).toBeFocused();await expect(page.getByRole("button",{name:"Sign out",exact:true})).toBeHidden();await menu.click();await page.getByRole("button",{name:"Sign out",exact:true}).click();await expect(page).toHaveURL(/\/signin/);await expect(page.locator(".auth-tabs").getByRole("link",{name:"Create account",exact:true})).toBeVisible();await capture(page,info,"signed-out-header");await context.clearCookies();await page.goto("/signup");const notice=page.locator(".privacy-consent");await expect(notice).toHaveText("Creating an account means you accept our privacy notice.");expect(await notice.locator(".privacy-ending").evaluate(e=>e.getClientRects().length)).toBe(1);await capture(page,info,"privacy-line");
});


test("review heading spacing and account menu button in both themes",async({page},info)=>{
  for (const theme of ["dark", "light"]) {
    if (await page.locator("html").getAttribute("data-theme") !== theme)
      await page.getByRole("button",{name:/theme/i}).click();
    await expect(page.locator("html")).toHaveAttribute("data-theme",theme);
    await expect(page.getByLabel("Full name",{exact:true})).toBeVisible();
    await upload(page);
    const heading=page.getByRole("heading",{name:"Review your resume draft",exact:true});
    await expect(heading).toBeVisible();
    await expect(page.locator(".resume-import > [role=status]")).toHaveText("We filled all 8 sections. Check each one before saving.");
    const actions=page.getByRole("button",{name:"Start from scratch",exact:true});
    // The review sits in the editor column: beside the rail and preview on desktop, below the rail on phones.
    const review=(await page.locator(".resume-import").boundingBox())!,rail=(await page.locator(".profile-rail").boundingBox())!;
    if(info.project.name==="desktop-1280"){const preview=(await page.locator(".profile-preview").boundingBox())!;expect(review.x).toBeGreaterThanOrEqual(rail.x+rail.width);expect(review.x+review.width).toBeLessThanOrEqual(preview.x);}
    else expect(review.y).toBeGreaterThanOrEqual(rail.y+rail.height);
    await capture(page,info,"review-"+theme,false);
    const menu=page.locator(".account-menu summary");
    await expect(menu).toHaveText("Account");
    expect(await menu.evaluate(element=>{
      const style=getComputedStyle(element),rect=element.getBoundingClientRect();
      return style.listStyleType==="none"&&style.display==="inline-flex"&&parseFloat(style.borderTopWidth)>0&&rect.left>=0&&rect.right<=innerWidth;
    })).toBe(true);
    await menu.focus();await page.keyboard.press("Enter");
    await expect(page.getByRole("link",{name:"Account settings",exact:true})).toBeVisible();
    await capture(page,info,"account-menu-"+theme,false);
    await page.keyboard.press("Escape");await expect(menu).toBeFocused();
    await expect(page.getByRole("button",{name:"Sign out",exact:true})).toBeHidden();
    await actions.click();
  }
});

test("closing while a resume is still being read does not say the profile is saving", async ({ page }) => {
  let release!: () => void;
  const held = new Promise<void>((resolve) => { release = () => resolve(); });
  await page.route("**/api/profile/resume", async (route) => {
    if (route.request().method() !== "POST") return route.continue();
    await held;
    await route.fulfill({ status: 422, contentType: "application/json", body: JSON.stringify({ code: "resume_timeout" }) });
  });
  const reading = upload(page);
  await expect(page.getByText("Reading your resume…", { exact: true })).toBeVisible();
  await page.getByRole("button", { name: "Cancel", exact: true }).click();
  await expect(page.locator("#profile-message")).toHaveText("Still reading your resume. It stays here until that finishes.");
  await expect(page.getByText("Still saving your profile. It stays here until that finishes.")).toHaveCount(0);
  await expect(page.locator("#profile-save-state")).not.toHaveText("Saving…");
  release();
  await reading;
  await expect(page.getByRole("alert")).toHaveText("Reading this file took too long. Try a simpler PDF, or fill your profile by hand.");
});
