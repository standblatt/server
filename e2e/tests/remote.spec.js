import { test, expect } from "@playwright/test";
import { api, c, createClub, login, newPage } from "../helpers.js";

const run = Date.now().toString(36);
const club = `Remote Club ${run}`;
const admin = `remote-${run}`;
const ids = {};

test.describe.configure({ mode: "serial" });

test.describe("remote shooters", () => {
  test.beforeAll(async ({ browser }) => {
    const page = await newPage(browser);
    ids.tenant = await createClub(page, club, admin);
    const base = `/api/tenants/${ids.tenant}`;
    const range = (await api(page, "POST", `${base}/ranges`, { name: "Range", laneCount: 4 })).id;
    ids.event = (await api(page, "POST", `${base}/events`, { name: "Winter match 2027", startsOn: "2027-01-10", rangeIds: [range], modules: ["lanes", "kiosk"] })).id;
    await api(page, "POST", `${base}/events/${ids.event}/programmes`, {
      name: "Match", showOnRankings: true, series: [{ shots: 10, maxPoints: 100 }], prices: [{ ageCategory: "elite", price: 5 }], awards: [],
    });
    for (const [licenseNumber, firstname, lastname] of [["700201", "Rita", "Remote"], ["700202", "Rolf", "Away"], ["700203", "Lena", "Local"]])
      ids[firstname] = (await api(page, "POST", `${base}/shooters`, { licenseNumber, firstname, lastname, birthday: "1985-05-05" })).id;
    await page.close();
  });

  test("a remote registration takes no lane and waits in its own list", async ({ page }) => {
    await login(page, admin);
    const event = `/t/${ids.tenant}/events/${ids.event}`;
    await page.goto(`${event}?register=${ids.Rita}`);
    const dialog = page.getByRole("dialog");
    await expect(dialog.getByText("Match")).toBeVisible();
    await expect(dialog.getByLabel("Shoots elsewhere (remote)")).toHaveCount(0);

    await page.goto(`${event}/config/modules`);
    await page.getByRole("switch", { name: "Remote shooters" }).click();
    await expect(page.getByRole("switch", { name: "Remote shooters" })).toBeChecked();
    await expect.poll(async () => (await api(page, "GET", `/api/tenants/${ids.tenant}/events/${ids.event}`)).modules).toContain("remote");

    await page.goto(`${event}?register=${ids.Rita}`);
    await expect(dialog.getByRole("group", { name: "Range" })).toBeVisible();
    await dialog.getByLabel("Shoots elsewhere (remote)").click();
    await expect(dialog.getByRole("group", { name: "Range" })).toHaveCount(0);
    await c(dialog, "label", "Match").click();
    await dialog.locator("button[type=submit]").click();
    await expect(c(page, "[data-sonner-toast]", "Rita Remote registered")).toBeVisible();

    const list = page.locator("section[aria-label='Remote']");
    await expect(c(list, "tr", "Rita")).toBeVisible();
    await expect(page.getByText("Nobody is waiting.")).toBeVisible();
    await c(list, "tr", "Rita").click();
    const card = page.locator("section[aria-label='Match']");
    await card.getByLabel("Series 1", { exact: true }).fill("95");
    await c(card, "button", "Save").click();
    await page.goto(event);
    await expect(list.getByText("No remote results to come.")).toBeVisible();
    await expect(c(page, "tr", "Rita")).toContainText("remote");
  });

  test("results entered as remote are marked in the rankings and on the kiosk", async ({ page }) => {
    await login(page, admin);
    const event = `/t/${ids.tenant}/events/${ids.event}`;
    await page.goto(`${event}/entry`);
    const search = page.getByPlaceholder("License number or name");
    const remote = page.getByLabel("Shot elsewhere (remote)");
    /** Enters one series for the shooter with the licence number. */
    const enter = async (license, name, points) => {
      await search.fill(license);
      await expect(c(page, "[aria-label='Shooters found'] button", name)).toBeVisible();
      await search.press("Enter");
      const card = page.locator("section[aria-label='Match']");
      await card.getByLabel("Series 1", { exact: true }).fill(points);
      await c(card, "button", "Save").click();
      await expect(c(page, "[data-sonner-toast]", `${name}: ${points} points saved`)).toBeVisible();
    };
    await remote.click();
    await enter("700202", "Away Rolf", "91");
    await expect(remote).toBeChecked();
    await remote.click();
    await enter("700203", "Local Lena", "93");

    const { secret } = await api(page, "POST", `/api/tenants/${ids.tenant}/events/${ids.event}/kiosk-tokens`, { name: "Hall" });
    for (const url of [`${event}/rankings`, `/kiosk/${secret}`]) {
      await page.goto(url);
      const table = page.locator("section[aria-label='Ranking Match']").first();
      await expect(table.getByText("Remote = shot elsewhere")).toBeVisible();
      await expect(c(table, "tr", "Rolf")).toContainText("remote");
      await expect(c(table, "tr", "Rita")).toContainText("remote");
      await expect(c(table, "tr", "Lena")).not.toContainText("remote");
    }
  });
});
