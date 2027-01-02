import { test, expect } from "@playwright/test";
import { api, baseURL, c, createClub, login, mailpit, newPage } from "../helpers.js";

const run = Date.now().toString(36);
const club = `Booking Host ${run}`;
const admin = `book-${run}`;
const guest = `SV Gast ${run}`;
const email = `gast-${run}@example.org`;
const ids = {};
const day = new Date(Date.now() + 30 * 86400000).toISOString().slice(0, 10);

test.describe.configure({ mode: "serial" });

/** The manage link of the newest booking mail to an address. */
async function manageLink(page, to) {
  let id;
  await expect
    .poll(async () => {
      const res = await page.request.get(`${mailpit}/api/v1/search?query=${encodeURIComponent(`to:${to}`)}`);
      id = (await res.json()).messages.find((m) => m.Subject.includes("lane request"))?.ID;
      return id;
    })
    .toBeTruthy();
  const msg = await (await page.request.get(`${mailpit}/api/v1/message/${id}`)).json();
  return msg.Text.match(/\/b\/manage\/(bk_[A-Za-z0-9_-]+)/)[0];
}

test.describe("online booking", () => {
  test.beforeAll(async ({ browser }) => {
    const page = await newPage(browser);
    ids.tenant = await createClub(page, club, admin);
    const base = `/api/tenants/${ids.tenant}`;
    const range = await api(page, "POST", `${base}/ranges`, { name: "10m", laneCount: 6 });
    ids.event = (await api(page, "POST", `${base}/events`, { rangeIds: [range.id], name: "Lupi Cup", startsOn: day, locale: "en" })).id;
    await page.close();
  });

  test("admin switches online booking on", async ({ page }) => {
    await login(page, admin);
    await page.goto(`/t/${ids.tenant}/events/${ids.event}/config/reservations`);
    await c(page, "button", "Switch on").click();
    const link = page.getByLabel("Booking link");
    await expect(link).toHaveValue(/\/b\/[A-Za-z0-9_-]+$/);
    ids.link = new URL(await link.inputValue()).pathname;
    await expect(c(page, "section", "Slots")).toContainText("18 slots");
  });

  test("before the opening day the link only says from when", async ({ page, browser }) => {
    const opens = new Date(Date.now() + 10 * 86400000).toISOString().slice(0, 10);
    await login(page, admin);
    await page.goto(`/t/${ids.tenant}/events/${ids.event}/config/reservations`);
    await page.locator("summary", { hasText: "Adjust" }).click();
    await page.getByLabel("Booking opens").fill(opens);
    await page.locator("details").getByRole("button", { name: "Save" }).click();
    await expect(c(page, "[data-sonner-toast]", "Booking settings saved")).toBeVisible();
    await expect(page.getByText(/^Opens on /)).toBeVisible();

    const club = await browser.newPage({ baseURL });
    await club.goto(ids.link);
    await expect(club.getByText(/^Online booking opens on .+\.$/)).toBeVisible();
    await expect(c(club, "button", "Send request")).toHaveCount(0);

    await page.locator("summary", { hasText: "Adjust" }).click();
    await page.getByLabel("Booking opens").fill("");
    await page.locator("details").getByRole("button", { name: "Save" }).click();
    await expect(page.getByText(/^Open until /)).toBeVisible();
    await club.reload();
    await expect(c(club, "button", "Send request")).toBeVisible();
    await club.close();
  });

  test("a club asks for lanes and announces a shooter", async ({ browser }) => {
    const page = await browser.newPage({ baseURL });
    await page.goto(ids.link);
    await expect(c(page, "h1", "Lupi Cup")).toBeVisible();
    for (const time of ["08:00", "08:30"]) for (const lane of [3, 4]) await page.getByLabel(`Lane ${lane} on 10m at ${time}`, { exact: true }).click();
    await expect(page.getByLabel("Lane 3 on 10m at 08:00", { exact: true })).toHaveAttribute("aria-pressed", "true");
    await c(page, "label", "Club").locator("input").fill(guest);
    await c(page, "label", "Contact person").locator("input").fill("Gina Gast");
    await c(page, "label", "Email").locator("input").fill(email);
    await c(page, "button", "Add shooter").click();
    await page.getByLabel("Last name of shooter 1").fill("Gast");
    await page.getByLabel("First name of shooter 1").fill("Gino");
    await page.getByLabel("Birthday of shooter 1").fill("1985-04-03");
    await c(page, "button", "Send request").click();
    await expect(c(page, "[role=status]", "Request received")).toBeVisible();
    await page.close();
  });

  test("another club sees the lanes as asked for", async ({ browser }) => {
    const page = await browser.newPage({ baseURL });
    await page.goto(ids.link);
    await expect(page.getByLabel("Lane 3 on 10m at 08:00", { exact: true })).toHaveClass(/bg-yellow-400/);
    await expect(page.getByLabel("Lane 5 on 10m at 08:00", { exact: true })).toHaveClass(/bg-green-500/);
    await page.close();
  });

  test("admin confirms the request", async ({ page }) => {
    await login(page, admin);
    await page.goto(`/t/${ids.tenant}/events/${ids.event}/reservations`);
    await expect(page.getByLabel("1 open request")).toBeVisible();
    const request = page.locator(`[aria-label='Request of ${guest}']`);
    await expect(request).toContainText("requested");
    await expect(request).toContainText("wanted 3, 4");
    await expect(request).toContainText("08:00–09:00");
    await c(request, "button", guest).click();
    const sheet = page.getByRole("dialog");
    await expect(sheet).toContainText("waiting for confirmation");
    await expect(sheet).toContainText("Received");
    await expect(c(sheet, "section", "1 shooter announced")).toContainText("new");
    await page.keyboard.press("Escape");
    await expect(sheet).toBeHidden();
    await api(page, "POST", `/api/tenants/${ids.tenant}/clubs`, { name: `${guest} 1920` });
    await c(request, "button", "Confirm").click();
    const dialog = page.getByRole("dialog");
    await dialog.getByLabel("Club").selectOption({ label: `${guest} 1920` });
    await c(dialog, "button", "Confirm").click();
    await expect(request).toBeHidden();
    const reservation = page.locator(`[aria-label='Reservation ${guest} 1920']`);
    await expect(reservation).toContainText("lanes 3, 4");
    await expect(reservation).toContainText("online booking");
    await expect(reservation).toContainText("08:00–09:00");
    await c(reservation, "button", "2 slots").click();
    await expect(page.locator("[aria-label='Slot 08:30–09:00']")).toBeVisible();
    await c(reservation, "button", `${guest} 1920`).click();
    await expect(sheet).toContainText("confirmed");
    await expect(sheet).toContainText(`Club in the master data: ${guest} 1920`);
    await expect(sheet).toContainText("lanes 3, 4");
    await c(sheet, "button", "Edit").click();
    await sheet.getByLabel("Licence of shooter 1").fill("123456");
    await c(sheet, "button", "Save").click();
    await expect(c(page, "[data-sonner-toast]", "Shooters saved")).toBeVisible();
    await expect(c(sheet, "button", "Take over 1 shooter")).toBeVisible();
    await page.keyboard.press("Escape");
    await page.goto(`/t/${ids.tenant}/shooters`);
    await page.getByPlaceholder("License number or name").fill("Gino Gast");
    await expect(c(page, "tr", "Gast")).toContainText(`${guest} 1920`);
  });

  test("the desk sees the lanes reserved for the shooter's club", async ({ page }) => {
    const base = `/api/tenants/${ids.tenant}`;
    await login(page, admin);
    await api(page, "POST", `${base}/events/${ids.event}/programmes`, {
      name: "Match", showOnRankings: true, series: [{ shots: 10, maxPoints: 100 }], prices: [{ ageCategory: "elite", price: 5 }], awards: [],
    });
    await api(page, "POST", `${base}/shooters`, { licenseNumber: "700301", firstname: "Otto", lastname: "Other", birthday: "1985-05-05" });
    // The booked slot is weeks away: pretend it is running now and holds its lanes.
    const now = Date.now();
    let clubId;
    await page.route(`**${base}/events/${ids.event}/booking-requests`, async (route) => {
      const res = await route.fetch();
      const list = await res.json();
      clubId = list[0].clubId;
      list[0].items.length = 1;
      for (const it of list[0].items) Object.assign(it, { start: new Date(now - 600000).toISOString(), end: new Date(now + 600000).toISOString() });
      await route.fulfill({ response: res, json: list });
    });
    await page.route(`**${base}/events/${ids.event}/lanes`, async (route) => {
      const res = await route.fetch();
      const ranges = await res.json();
      await expect.poll(() => clubId).toBeTruthy();
      for (const l of ranges[0].lanes.slice(2, 4)) Object.assign(l, { state: "reserved", reservation: guest, reservedClubId: clubId, reservedUntil: new Date(now + 600000).toISOString() });
      await route.fulfill({ response: res, json: ranges });
    });
    await page.goto(`/t/${ids.tenant}/events/${ids.event}`);
    const search = page.getByLabel("Search shooter");
    await search.fill("Gast Gino");
    const hit = c(page, "li", "Gast Gino");
    await expect(hit.getByTestId("booking-hint")).toContainText("Reserved: lanes 3, 4, ");
    await c(hit, "button", `Register for ${guest} 1920`).click();
    const dialog = page.getByRole("dialog");
    await expect(dialog.getByTestId("booking-hint")).toContainText(`Reserved for ${guest}: lanes 3, 4, `);
    const lane = dialog.getByRole("button", { name: "3", exact: true });
    await lane.click();
    await expect(lane).toHaveAttribute("aria-pressed", "true");
    await expect(page.getByRole("alertdialog")).toHaveCount(0);

    await page.goto(`/t/${ids.tenant}/events/${ids.event}`);
    await search.fill("Other Otto");
    const other = c(page, "li", "Other Otto");
    await expect(other).toBeVisible();
    await expect(other.getByTestId("booking-hint")).toHaveCount(0);
    await c(other, "button", "Register").click();
    await lane.click();
    await expect(page.getByRole("alertdialog")).toContainText("Lane 3 is reserved");
  });

  test("the club adds a shooter and cancels through its manage link", async ({ browser }) => {
    const page = await browser.newPage({ baseURL });
    await page.goto(await manageLink(page, email));
    await expect(c(page, "section", "Your request")).toContainText("confirmed");
    await expect(page.getByLabel("Lane 4 on 10m at 08:00", { exact: true })).toHaveAttribute("aria-pressed", "true");
    await c(page, "button", "Add shooter").click();
    await page.getByLabel("Last name of shooter 2").fill("Gast");
    await page.getByLabel("First name of shooter 2").fill("Gina");
    await page.getByLabel("Licence of shooter 2").fill("654321");
    await c(page, "button", "Save changes").click();
    await expect(c(page, "[data-sonner-toast]", "Request saved")).toBeVisible();
    await expect(c(page, "section", "Your request")).toContainText("confirmed");
    await c(page, "button", "Cancel request").click();
    await c(page, "[role=alertdialog] button", "Cancel request").click();
    await expect(c(page, "section", "Your request")).toContainText("cancelled");
    await page.close();
  });
});
