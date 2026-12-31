import { expect, test } from "./ci-test.ts";
const DISCLAIMER="naukri24x7 is not affiliated with the companies listed. Company names belong to their owners. All applications happen on the employers' own sites.";

test("privacy is public during API outages and linked from the footer", async ({page}, info)=>{
  const errors:string[]=[];page.on("pageerror",e=>errors.push(e.message));
  const remote:string[]=[];page.on("request",request=>{if(!["127.0.0.1","localhost"].includes(new URL(request.url()).hostname))remote.push(request.url());});
  await page.goto("/privacy");await expect(page.getByRole("heading",{name:"Privacy notice",exact:true})).toBeVisible();
  for(const text of ["Hong Kong","Resend","Google","do not sell","privacy@naukri247.tech","7 days","encrypted nightly backups","up to about 8 weeks (14 daily + 8 weekly copies)","kept in Cloudflare R2 in Asia-Pacific","A bucket rule deletes anything older than 70 days.","Removed records can remain in these encrypted backups until they age out."])
    await expect(page.locator("article")).toContainText(text);
  await expect(page.locator("article > :not(.legal-additions)").filter({hasText:/résumé/i})).toHaveCount(0);
  await expect(page.locator(".legal-additions")).toContainText("Reading a résumé into a draft");
  await expect(page.locator("article")).toContainText("We read PDF and DOCX resumes in memory on the API server");
  await expect(page.locator("article")).toContainText("Azure Database for PostgreSQL in East Asia (Hong Kong)");
  await expect(page.locator('article a[href="/accounts"]')).toHaveText("Account settings");
  await expect(page.locator("article")).toContainText("Private resume copies are removed from Cloudflare R2 within 24 hours.");
  await expect(page.locator("article")).toContainText("Unsaved search edits stay in the open For you view.");
  await expect(page.locator("article")).toContainText("If our hosting region changes, we will update this notice first.");
  await expect(page.locator("article")).not.toContainText("India region");
  await expect(page.locator("article")).not.toContainText("Separate R2 backups");
  await expect(page.locator("article")).not.toContainText("kept on the API server");
  await expect(page.locator("article")).toContainText("a private copy in Cloudflare R2 in Asia-Pacific only when private storage is configured");
  await expect(page.locator("article")).toContainText("Updated 2027-01-01");
  await expect(page.locator("article")).toContainText("How we double-check Strong matches");
  await expect(page.locator("article")).toContainText("It runs on computers of Modal, a US cloud company, in a data centre in the European Union. The facts go there under a random key,");
  await expect(page.locator(".legal-additions li").first()).toHaveText("The check of Strong matches now runs at Modal, a cloud company, in a data centre in the European Union, instead of on our shared server in India. The facts it gets are the same as before.");
  await expect(page.locator("article")).toContainText("Modal gets only the facts named in “How we double-check Strong matches”, under a random key, and nothing else from your account.");
  await expect(page.locator("article")).not.toContainText("never goes to our shared crawl server");
  await expect(page.locator("article")).toContainText("The site owner can view your saved profile, including your contact details, to run this pilot: answering support requests, checking safety and abuse, and checking job matches. Staff can't see it, every view is logged, and we never sell or share it.");
  await expect(page.locator("article")).not.toContainText("Your profile is private to your account in this pilot.");
  await expect(page.locator("article")).toContainText("Your tracker, including application notes and referrals, is private to your account.");
  await expect(page.locator('footer a[href="/privacy"]')).toBeVisible();
  await expect(page.locator("footer .footer-note")).toHaveText(DISCLAIMER);
  expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBe(true);
  for (const theme of ["dark", "light"]) {
    if (await page.locator("html").getAttribute("data-theme") !== theme)
      await page.getByRole("button", {name:/theme/i}).click();
    await page.evaluate(()=>document.fonts.ready);
    expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBe(true);
    await expect(page.locator("footer .footer-note")).toBeVisible();
    const path=info.outputPath(`privacy-${theme}-${info.project.name}.png`);await page.screenshot({path,fullPage:true});await info.attach("privacy-"+theme,{path,contentType:"image/png"});
  }
  await page.evaluate(()=>document.fonts.ready);
  expect(await page.evaluate(()=>document.fonts.check('16px "DM Sans"'))).toBe(true);
  for(const name of ["bricolage-grotesque","dm-sans","dm-mono-400","dm-mono-500","instrument-serif-italic"]){
    const response=await page.request.get("/fonts/"+name+".woff2");expect(response.status()).toBe(200);expect((await response.body()).subarray(0,4).toString()).toBe("wOF2");
  }
  await page.goto("/");await expect(page.locator("footer .footer-note")).toHaveText(DISCLAIMER);await expect(page.locator('footer a[href="/privacy"]')).toHaveCount(1);
  expect(remote).toEqual([]);expect(errors).toEqual([]);
});

test("signup states acceptance and links the notice",async({page})=>{
  test.skip(process.env.NAUKRI247_ACCOUNT_CI!=="1","Needs isolated signup API");
  await page.goto("/signup");await expect(page.locator('header a[href="/signup"]')).toHaveAttribute("aria-current","page");await expect(page.getByText("Creating an account means you accept our",{exact:false})).toBeVisible();
  await page.locator('.privacy-consent a[href="/privacy"]').click();await expect(page).toHaveURL(/\/privacy$/);
});
