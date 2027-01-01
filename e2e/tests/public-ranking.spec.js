import { test, expect } from "@playwright/test";
import { api, c, createClub, login, newPage } from "../helpers.js";

const run = Date.now().toString(36);
const admin = `qr-${run}`;
const ids = {};

test.describe.configure({ mode: "serial" });

test.describe("ranking by QR code", () => {
  test.beforeAll(async ({ browser }) => {
    const page = await newPage(browser);
    ids.tenant = await createClub(page, `QR Club ${run}`, admin);
    const base = `/api/tenants/${ids.tenant}`;
    const range = await api(page, "POST", `${base}/ranges`, { name: "10m", laneCount: 4 });
    ids.event = (await api(page, "POST", `${base}/events`, { rangeIds: [range.id], name: "Autumn cup", startsOn: "2026-11-20", modules: ["lanes"] })).id;
    const main = await api(page, "POST", `${base}/events/${ids.event}/programmes`, {
      name: "Main", showOnRankings: false, awards: [], series: [{ shots: 10, maxPoints: 100 }], prices: [{ ageCategory: "elite", price: 10 }],
    });
    for (const [firstname, lastname, points] of [["Anna", "Alpha", 95], ["Bruno", "Beta", 90]]) {
      const sh = await api(page, "POST", `${base}/shooters`, { firstname, lastname, birthday: "1990-01-01", licenseNumber: lastname === "Beta" ? "123456" : "" });
      const reg = await api(page, "POST", `${base}/events/${ids.event}/registrations`, { shooterId: sh.id, programmes: [{ programmeId: main.id }] });
      await api(page, "PUT", `${base}/entries/${reg.entries[0].id}/results`, { series: [{ points }] });
      ids.reg = reg.id;
    }
    await page.close();
  });

  test("leads from the result sheet to the shooter's rank", async ({ page, browser }) => {
    await login(page, admin);
    const config = `/t/${ids.tenant}/events/${ids.event}/config`;
    await page.goto(`${config}/modules`);
    await page.getByRole("switch", { name: "Ranking by QR code" }).click();
    await expect(c(page, "a", "Ranking by QR code")).toBeVisible();

    const pdf = await page.request.get(`/api/tenants/${ids.tenant}/registrations/${ids.reg}/documents/result_sheet`);
    ids.path = /\/URI \(https?:\/\/[^/]+(\/r\/[\w-]+)\)/.exec((await pdf.body()).toString("latin1"))[1];

    const phone = await browser.newPage({ viewport: { width: 390, height: 844 } });
    await phone.goto(new URL(ids.path, page.url()).href);
    await expect(c(phone, "h1", "Autumn cup")).toBeVisible();
    await expect(phone.locator("[role=status]")).toHaveText("Provisional ranking");
    const own = phone.getByRole("region", { name: "Your rank", exact: true });
    await expect(own.locator("li")).toContainText("of 2 shooters");
    await expect(own).toContainText("Bruno Beta");
    await expect(own).toContainText("Elite");
    await expect(phone.locator("body")).not.toContainText("123456");
    await expect(phone.locator("tr[aria-current=true]")).toHaveCount(1);
    await expect(phone.locator("tr[aria-current=true]")).toContainText("Beta");
    await expect(phone.locator("body")).not.toContainText("1990");
    expect(await phone.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
    await phone.close();
  });

  test("shows the final ranking and the club's own one after closing", async ({ page }) => {
    await login(page, admin);
    await api(page, "PUT", `/api/tenants/${ids.tenant}/events/${ids.event}/archived`, { archived: true });
    await page.goto(`/t/${ids.tenant}/events/${ids.event}/config/public_ranking`);
    await page.getByLabel("Address of the official ranking").fill("https://club.example.org/ranking.pdf");
    await c(page, "button", "Save").click();
    await expect(c(page, "[data-sonner-toast]", "Saved.")).toBeVisible();

    await page.context().clearCookies();
    await page.goto(ids.path);
    await expect(page.locator("[role=status]")).toHaveText("Final ranking");
    await expect(c(page, "a", "Official ranking on the club's website")).toHaveAttribute("href", "https://club.example.org/ranking.pdf");
  });

  test("leaves out a programme switched off on its page", async ({ page }) => {
    await login(page, admin);
    await api(page, "PUT", `/api/tenants/${ids.tenant}/events/${ids.event}/archived`, { archived: false });
    await page.goto(`/t/${ids.tenant}/events/${ids.event}/config/programmes`);
    await page.locator("table a").first().click();
    await page.getByRole("switch", { name: "Show in the ranking by QR code" }).click();
    await c(page, "button", "Save").click();
    await expect(c(page, "[data-sonner-toast]", "saved")).toBeVisible();
    await page.goto(ids.path);
    await expect(page.locator("main")).toContainText("No results yet.");
  });

  test("explains a link that is not available", async ({ page }) => {
    await page.goto("/r/unknown");
    await expect(page.locator("[role=alert]")).toContainText("This ranking is not available");
  });
});
