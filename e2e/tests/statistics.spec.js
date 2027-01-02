import { test, expect } from "@playwright/test";
import { api, c, createClub, login, newPage } from "../helpers.js";

const run = Date.now().toString(36);
const club = `Stats Club ${run}`;
const admin = `stats-${run}`;
const ids = {};

async function shoot(page, name, points) {
  const base = `/api/tenants/${ids.tenant}`;
  const sh = await api(page, "POST", `${base}/shooters`, { firstname: name, lastname: "Shooter", birthday: "1990-01-01", clubNames: ["Home"] });
  const reg = await api(page, "POST", `${base}/events/${ids.event}/registrations`, {
    shooterId: sh.id, clubId: sh.clubs[0].id, programmes: [{ programmeId: ids.main }],
  });
  if (points) await api(page, "PUT", `${base}/entries/${reg.entries[0].id}/results`, { series: points.map((p) => ({ points: p })) });
}

async function download(page, item, kind) {
  const href = await c(page.locator("[aria-label=Exports]"), "li", item).locator("a", { hasText: kind }).getAttribute("href");
  return page.request.get(href);
}

test.describe.configure({ mode: "serial" });

test.describe("statistics and exports", () => {
  test.beforeAll(async ({ browser }) => {
    const page = await newPage(browser);
    ids.tenant = await createClub(page, club, admin);
    const base = `/api/tenants/${ids.tenant}`;
    const range = await api(page, "POST", `${base}/ranges`, { name: "10m", laneCount: 4 });
    ids.event = (await api(page, "POST", `${base}/events`, { rangeIds: [range.id], name: "Indoor 2026", startsOn: "2026-11-20" })).id;
    const main = await api(page, "POST", `${base}/events/${ids.event}/programmes`, {
      name: "Main", countsForClubCompetition: true, showOnRankings: true,
      series: [{ shots: 10, maxPoints: 100 }, { shots: 10, maxPoints: 100 }],
      prices: [{ ageCategory: "elite", price: 20 }],
      awards: [],
    });
    ids.main = main.id;
    for (const [i, p] of [95, 94, 93, 92, 91].entries()) await shoot(page, `S${i}`, [p, p]);
    await page.close();
  });

  test("shows statistics, the club competition and exports", async ({ page }) => {
    await login(page, admin);
    await page.goto(`/t/${ids.tenant}/events/${ids.event}/statistics`);
    const figures = page.locator("[aria-label='Key figures']");
    await expect(figures).toContainText("100%");
    await expect(figures).toContainText("CHF 100.00");
    const byClub = page.locator("[aria-label='Shooters by club']");
    await expect(byClub).toContainText("5 shooters from 1 club");
    await expect(byClub.locator("tbody tr")).toHaveText(/Home\s*5/);
    const first = page.locator("[aria-label='Club competition'] tbody tr").first();
    await expect(first).toContainText("1");
    await expect(first).toContainText("Home");
    await expect(first).toContainText("186.000");

    const finance = await download(page, "Financial report", "CSV");
    expect(finance.headers()["content-type"]).toContain("text/csv");
    expect(await finance.text()).toContain("Revenue;CHF 100.00");
    expect((await download(page, "Club competition", "PDF")).headers()["content-type"]).toBe("application/pdf");
    expect(await (await download(page, "Ranking Main", "CSV")).text()).toContain("1;Shooter;S0;1990;Elite;Home;95;95;190;0");

    const zip = await page.request.get(await page.getByRole("link", { name: "Download everything" }).getAttribute("href"));
    expect(zip.headers()["content-type"]).toBe("application/zip");
    expect((await zip.body()).subarray(0, 2).toString()).toBe("PK");

    await shoot(page, "Late", null);
    await expect(figures).toContainText("83.3%");
    await expect(figures).toContainText("CHF 120.00");
  });

  test("draws the charts", async ({ page }) => {
    await login(page, admin);
    await page.goto(`/t/${ids.tenant}/events/${ids.event}/statistics`);
    await expect(page.getByRole("img", { name: "Registrations by time of day" })).toBeVisible();
    await expect(page.getByRole("img", { name: "Distribution of the results" })).toBeVisible();
    await expect(page.getByText("Average 186.0")).toBeVisible();
    await expect(page.getByRole("img", { name: "Shooters per day" })).toHaveCount(0);
  });

  test("shows a new registration live in today's curve on the dashboard", async ({ page }) => {
    await login(page, admin);
    await page.goto(`/t/${ids.tenant}/events/${ids.event}`);
    const today = page.locator("[aria-label='Registrations today']").first();
    const chart = today.getByRole("img");
    await expect(chart).toBeVisible();
    /** Registrations of the current hour, read from the tooltip at the end of the curve. */
    const last = async () => {
      const box = await chart.boundingBox();
      await chart.hover({ position: { x: box.width - 2, y: box.height / 2 } });
      return parseInt(await today.getByText(/\d+ registrations?$/).innerText());
    };
    const before = await last();
    await shoot(page, "Live", null);
    await expect.poll(last).toBe(before + 1);
  });

  test("ends today's curve at the current hour just after midnight", async ({ page }) => {
    await page.clock.setFixedTime(new Date("2026-11-20T00:30:00+01:00"));
    await page.route("**/stats", async (route) => {
      const response = await route.fetch();
      const hours = Array(24).fill(0);
      hours[0] = 3;
      await route.fulfill({ response, json: { ...(await response.json()), hours } });
    });
    await login(page, admin);
    await page.goto(`/t/${ids.tenant}/events/${ids.event}`);
    const today = page.locator("[aria-label='Registrations today']").first();
    const chart = today.getByRole("img");
    await expect(chart).toBeVisible();
    const box = await chart.boundingBox();
    await chart.hover({ position: { x: box.width - 2, y: box.height / 2 } });
    await expect(today.getByText("3 registrations")).toBeVisible();
  });

  test("pays prize money per rank of the club competition", async ({ page }) => {
    await login(page, admin);
    await page.goto(`/t/${ids.tenant}/events/${ids.event}/config/modules`);
    const prizes = page.getByLabel("Prize money per rank");
    await prizes.fill("40 / 30 / 20");
    await prizes.press("Enter");
    await expect(c(page, "[data-sonner-toast]", "Event saved")).toBeVisible();
    const ev = await api(page, "GET", `/api/tenants/${ids.tenant}/events/${ids.event}`);
    expect(ev.settings.clubCompetitionPrizes).toEqual([40, 30, 20]);

    await page.goto(`/t/${ids.tenant}/events/${ids.event}/statistics`);
    await expect(page.locator("[aria-label='Club competition'] thead")).toContainText("Prize money");
    await expect(page.locator("[aria-label='Club competition'] tbody tr").first()).toContainText("CHF 40.00");
  });
});
