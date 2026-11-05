import { expect, test } from "./ci-test.ts";

test("privacy is public during API outages and linked from the footer", async ({page}, info)=>{
  const errors:string[]=[];page.on("pageerror",e=>errors.push(e.message));
  await page.goto("/privacy");await expect(page.getByRole("heading",{name:"Privacy notice",exact:true})).toBeVisible();
  for(const text of ["Hong Kong","Resend","Google","do not sell","privacy@naukri247.tech","7 days"])
    await expect(page.locator("article")).toContainText(text);
  await expect(page.locator('footer a[href="/privacy"]')).toBeVisible();
  expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBe(true);
  const path=info.outputPath(`privacy-${info.project.name}.png`);await page.screenshot({path,fullPage:true});await info.attach("privacy",{path,contentType:"image/png"});
  expect(errors).toEqual([]);
});

test("signup states acceptance and links the notice",async({page})=>{
  test.skip(process.env.NAUKRI247_ACCOUNT_CI!=="1","Needs isolated signup API");
  await page.goto("/signup");await expect(page.getByText("Creating an account means you accept our",{exact:false})).toBeVisible();
  await page.locator('.account-page a[href="/privacy"]').click();await expect(page).toHaveURL(/\/privacy$/);
});
