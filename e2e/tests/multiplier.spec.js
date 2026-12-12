import { test, expect } from "@playwright/test";
import { api, c, createClub, login, newPage } from "../helpers.js";

const run = Date.now().toString(36);
const club = `Multiplier Club ${run}`;
const admin = `multiplier-${run}`;
const ids = {};

test.describe.configure({ mode: "serial" });

test.describe("multiplier", () => {
  test.beforeAll(async ({ browser }) => {
    const page = await newPage(browser);
    ids.tenant = await createClub(page, club, admin);
    const base = `/api/tenants/${ids.tenant}`;
    ids.event = (await api(page, "POST", `${base}/events`, { name: "Closing shoot 2027", startsOn: "2027-09-11", modules: ["attempts", "multiplier"] })).id;
    ids.programme = (await api(page, "POST", `${base}/events/${ids.event}/programmes`, {
      name: "Luck", showOnRankings: true, series: [{ shots: 1, maxPoints: 100 }], prices: [{ ageCategory: "elite", price: 5 }], awards: [],
    })).id;
    await api(page, "POST", `${base}/shooters`, { licenseNumber: "700101", firstname: "Mia", lastname: "Multi", birthday: "1985-05-05" });
    await page.close();
  });

  test("a programme multiplies the total by the shooter's factor", async ({ page }) => {
    await login(page, admin);
    await page.goto(`/t/${ids.tenant}/events/${ids.event}/config/programmes/${ids.programme}`);
    const sheet = page.locator("form").first();
    await sheet.getByLabel("Multiply the total").click();
    await sheet.getByLabel("Highest factor").fill("6");
    await c(sheet, "button", "Save").click();
    await expect(c(page, "[data-sonner-toast]", 'Programme "Luck" saved')).toBeVisible();
    const p = await api(page, "GET", `/api/tenants/${ids.tenant}/programmes/${ids.programme}`);
    expect(p).toMatchObject({ multiplier: { min: 1, max: 6 }, maxPoints: 600 });

    await page.goto(`/t/${ids.tenant}/events/${ids.event}/entry`);
    const search = page.getByPlaceholder("License number or name");
    await search.fill("700101");
    await expect(c(page, "[aria-label='Shooters found'] button", "Multi Mia")).toBeVisible();
    await search.press("Enter");
    const card = page.locator("section[aria-label='Luck']");
    await card.getByLabel("Series 1", { exact: true }).fill("47");
    await c(card, "button", "Save").click();
    await expect(c(card, "[role=alert]", "between 1 and 6")).toBeVisible();
    await card.getByLabel("Multiplier", { exact: true }).fill("6");
    await expect(card).toContainText("Total 282 / 600");
    await c(card, "button", "Save").click();
    await expect(c(page, "[data-sonner-toast]", "Multi Mia: 282 points saved")).toBeVisible();

    await page.goto(`/t/${ids.tenant}/events/${ids.event}/rankings`);
    const line = c(page, "section[aria-label='Ranking Luck'] tr", "Multi Mia");
    await expect(line).toContainText("282");
    await expect(line).toContainText("6");
  });
});
