import { test, expect } from "@playwright/test";
import { api, c, createClub, login, newPage } from "../helpers.js";

const run = Date.now().toString(36);
const club = `Reservation Club ${run}`;
const admin = `resv-${run}`;
const ids = {};
/** The UTC date some days from now. */
const dayIn = (n) => new Date(Date.now() + n * 86400000).toISOString().slice(0, 10);
const today = dayIn(0);

test.describe.configure({ mode: "serial" });

test.describe("lane reservations", () => {
  test.beforeAll(async ({ browser }) => {
    const page = await newPage(browser);
    ids.tenant = await createClub(page, club, admin);
    const base = `/api/tenants/${ids.tenant}`;
    const range = await api(page, "POST", `${base}/ranges`, { name: "10m", laneCount: 6 });
    ids.range = range.id;
    const ev = await api(page, "POST", `${base}/events`, { rangeIds: [range.id], name: "Today", startsOn: today, schedule: { days: [{ date: today }, { date: dayIn(1) }] } });
    ids.event = ev.id;
    await api(page, "POST", `${base}/events/${ev.id}/programmes`, {
      name: "Main", series: [{ shots: 10, maxPoints: 100 }], prices: [{ ageCategory: "elite", price: 10 }], awards: [],
    });
    ids.anna = (await api(page, "POST", `${base}/shooters`, { firstname: "Anna", lastname: "Adult", birthday: "1990-01-01" })).id;
    await page.close();
  });

  test("creates reservations and shows reserved lanes", async ({ page }) => {
    await login(page, admin);
    await page.goto(`/t/${ids.tenant}/events/${ids.event}/reservations`);
    await c(page, "button", "New reservation").click();
    await c(page, "label", "Description").locator("input").fill("Junior training");
    await c(page, "label", "Lanes").locator("input").fill("2-3");
    await c(page, "button", "Save").click();
    const junior = page.locator("[aria-label='Reservation Junior training']");
    await expect(junior).toContainText("active");
    await expect(junior).toContainText("lanes 2, 3");

    await c(page, "button", "New reservation").click();
    await c(page, "label", "Description").locator("input").fill("Club evening");
    await c(page, "label", "Lanes").locator("input").fill("3, 4");
    await c(page, "button", "Save").click();
    await expect(c(page, "[role=alert]", 'Overlaps with "Junior training" (lanes 2, 3)')).toBeVisible();
    await c(page, "[role=dialog] button", "Close").click();

    await c(page, "a", "Dashboard").click();
    await expect(page.locator("[aria-label='Lane 2: reserved']")).toContainText("Junior training");
    await expect(page.locator("[aria-label='Lane 4: free']")).toBeVisible();

    await api(page, "POST", `/api/tenants/${ids.tenant}/ranges/${ids.range}/reservations`, {
      lanes: "5", startsAt: new Date().toISOString(), endsAt: new Date(Date.now() + 3600000).toISOString(), leadMinutes: 0, description: "Visitors",
    });
    await expect(page.locator("[aria-label='Lane 5: reserved']")).toContainText("Visitors");
  });

  test("releases lanes before the end", async ({ page }) => {
    await login(page, admin);
    await page.goto(`/t/${ids.tenant}/events/${ids.event}/reservations`);
    const visitors = page.locator("[aria-label='Reservation Visitors']");
    await visitors.getByLabel("Actions for Visitors").click();
    await page.getByRole("menuitem", { name: "Release lanes" }).click();
    await expect(visitors).toContainText(/released at \d\d:\d\d/);
    await expect(visitors).toContainText("lanes 5");
    await c(page, "a", "Dashboard").click();
    await expect(page.locator("[aria-label='Lane 5: free']")).toBeVisible();
  });

  test("asks before registering on a reserved lane", async ({ page }) => {
    await login(page, admin);
    await page.goto(`/t/${ids.tenant}/events/${ids.event}?register=${ids.anna}`);
    await c(page, "button", /^2$/).click();
    const ask = page.locator("[role=alertdialog]");
    await expect(ask).toContainText('Reserved for "Junior training"');
    await c(ask, "button", "Cancel").click();
    await expect(page.getByText("No lane: the shooter waits.").first()).toBeVisible();
  });

  test("shows only reservations of the event's days and is read-only once closed", async ({ page }) => {
    await login(page, admin);
    const base = `/api/tenants/${ids.tenant}`;
    const next = await api(page, "POST", `${base}/events`, { rangeIds: [ids.range], name: "Next year", startsOn: dayIn(300) });
    await api(page, "POST", `${base}/ranges/${ids.range}/reservations`, {
      lanes: "1", startsAt: `${dayIn(300)}T10:00:00Z`, endsAt: `${dayIn(300)}T11:00:00Z`, description: "Guests next year",
    });
    const junior = page.locator("[aria-label='Reservation Junior training']");
    const guests = page.locator("[aria-label='Reservation Guests next year']");

    await page.goto(`/t/${ids.tenant}/events/${next.id}/reservations`);
    await expect(guests).toBeVisible();
    await expect(junior).toHaveCount(0);
    await c(page, "button", "New reservation").click();
    await expect(c(page, "label", "From").locator("input")).toHaveValue(`${dayIn(300)}T08:00`);

    await api(page, "PUT", `${base}/events/${ids.event}/archived`, { archived: true });
    await page.goto(`/t/${ids.tenant}/events/${ids.event}/reservations`);
    await expect(junior).toBeVisible();
    await expect(guests).toHaveCount(0);
    await expect(c(page, "button", "New reservation")).toHaveCount(0);
    await expect(junior.getByRole("button")).toHaveCount(0);
  });
});
