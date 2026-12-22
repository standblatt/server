import { test, expect } from "@playwright/test";
import { api, createClub, login, newPage } from "../helpers.js";

const run = Date.now().toString(36);
const clubA = `Isolation A ${run}`;
const clubB = `Isolation B ${run}`;
const adminA = `iso-a-${run}`;
const adminB = `iso-b-${run}`;

let tenantA, tenantB, shooterA, shooterB;

/** Fetches with the page's cookies and returns only the status, so negative cases can assert 404 without throwing. */
async function status(page, method, url, data) {
  const res = await page.request.fetch(url, { method, data });
  return res.status();
}

/** Creates a club with an admin and one shooter with personal data, returning the tenant and shooter IDs. */
async function clubWithShooter(browser, club, admin, shooter) {
  const page = await newPage(browser);
  const tenantId = await createClub(page, club, admin);
  const s = await api(page, "POST", `/api/tenants/${tenantId}/shooters`, shooter);
  await page.close();
  return { tenantId, shooterId: s.id };
}

test.describe.configure({ mode: "serial" });

test.describe("tenant isolation", () => {
  test.beforeAll(async ({ browser }) => {
    ({ tenantId: tenantA, shooterId: shooterA } = await clubWithShooter(browser, clubA, adminA, {
      licenseNumber: "990001", firstname: "Aldo", lastname: "Testinger-A", birthday: "1990-05-01",
    }));
    ({ tenantId: tenantB, shooterId: shooterB } = await clubWithShooter(browser, clubB, adminB, {
      licenseNumber: "990002", firstname: "Bea", lastname: "Testinger-B", birthday: "1985-11-12",
    }));
  });

  test("a member reads a shooter of their own club", async ({ page }) => {
    await login(page, adminA);
    const s = await api(page, "GET", `/api/tenants/${tenantA}/shooters/${shooterA}`);
    expect(s.lastname).toBe("Testinger-A");
  });

  test("a member cannot read another club's data", async ({ page }) => {
    await login(page, adminA);
    expect(await status(page, "GET", `/api/tenants/${tenantB}/shooters/${shooterB}`)).toBe(404);
    expect(await status(page, "GET", `/api/tenants/${tenantB}/shooters`)).toBe(404);
    expect(await status(page, "GET", `/api/tenants/${tenantB}/events`)).toBe(404);
  });

  test("a foreign shooter id under the own tenant path is not found", async ({ page }) => {
    await login(page, adminA);
    expect(await status(page, "GET", `/api/tenants/${tenantA}/shooters/${shooterB}`)).toBe(404);
  });

  test("a member cannot write to another club", async ({ page }) => {
    await login(page, adminA);
    const edit = { licenseNumber: "990002", firstname: "Hax", lastname: "Ed" };
    expect(await status(page, "POST", `/api/tenants/${tenantB}/shooters`, { firstname: "Mal", lastname: "Icious" })).toBe(404);
    expect(await status(page, "PUT", `/api/tenants/${tenantB}/shooters/${shooterB}`, edit)).toBe(404);
    expect(await status(page, "DELETE", `/api/tenants/${tenantB}/shooters/${shooterB}`)).toBe(404);
    const s = await api(page, "GET", `/api/tenants/${tenantA}/shooters/${shooterA}`);
    expect(s.lastname).toBe("Testinger-A");
  });

  test("isolation holds in the other direction too", async ({ page }) => {
    await login(page, adminB);
    expect(await status(page, "GET", `/api/tenants/${tenantA}/shooters/${shooterA}`)).toBe(404);
  });
});
