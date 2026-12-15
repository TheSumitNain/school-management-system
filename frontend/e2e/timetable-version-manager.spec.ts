import { expect, test } from "@playwright/test";

test("School Admin creates and reviews a draft timetable version", async ({ page }) => {
  let createdPayload: Record<string, unknown> | null = null;
  const permissions = ["academic_years.read", "classes.read", "teacher_assignments.read", "timetable.read", "timetable.manage"];

  await page.route("**/api/**", async route => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.replace(/^\/api/, "");
    const method = request.method();

    if (path === "/auth/refresh") {
      await route.fulfill({ status: 401, json: { message: "No active session" } });
      return;
    }
    if (path === "/auth/login" && method === "POST") {
      await route.fulfill({ json: { access_token: "timetable-version-token", token_type: "Bearer", principal: { principal_id: 41, principal_type: "staff", status: "active", school_id: 10 } } });
      return;
    }
    if (path === "/auth/me") {
      await route.fulfill({ json: { principal_id: 41, principal_type: "staff", school_id: 10, username: "school-admin", school_timezone: "Asia/Kolkata", school_timezone_configured: true, permissions } });
      return;
    }
    if (path === "/school/academic-years" && method === "GET") {
      await route.fulfill({ json: { academic_years: [{ id: 2026, name: "2026–27", starts_on: "2026-04-01", ends_on: "2027-03-31", status: "active", is_current: true }] } });
      return;
    }
    if (path === "/school/timetable/periods" && method === "GET") {
      await route.fulfill({ json: { periods: [] } });
      return;
    }
    if (path === "/school/timetable/entries" && method === "GET") {
      await route.fulfill({ json: { entries: [] } });
      return;
    }
    if (path === "/school/sections" && method === "GET") {
      await route.fulfill({ json: { sections: [{ id: 12, class_id: 4, class_name: "Class 8", name: "A", is_active: true }] } });
      return;
    }
    if (path === "/school/teacher-assignments" && method === "GET") {
      await route.fulfill({ json: { assignments: [] } });
      return;
    }
    if (path === "/school/timetable/versions" && method === "GET") {
      await route.fulfill({ json: { versions: [] } });
      return;
    }
    if (path === "/school/timetable/versions" && method === "POST") {
      createdPayload = request.postDataJSON() as Record<string, unknown>;
      await route.fulfill({ status: 201, json: { version: {
        id: 701, school_id: 10, academic_year_id: 2026, scope_type: "school_default",
        section_id: null, day_scope_type: "all_week", weekday_mask: 127, priority: 0,
        name: "Regular", revision_number: 1, status: "draft", legacy_compatibility: false,
        created_at: "2026-12-15T06:00:00Z", updated_at: "2026-12-15T06:00:00Z",
      } } });
      return;
    }
    await route.fulfill({ status: 404, json: { message: `No fixture for ${method} ${path}` } });
  });

  await page.goto("/");
  await page.getByLabel("Username").fill("school-admin");
  await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button", { name: /Continue/ }).click();
  await page.getByRole("navigation", { name: "Main navigation" }).getByRole("button", { name: "Timetable", exact: true }).click();

  await page.getByRole("button", { name: "Versions", exact: true }).click();
  const dialog = page.getByRole("dialog", { name: "Timetable versions" });
  await expect(dialog).toBeVisible();
  await expect(dialog).toContainText("No timetable versions have been created");
  await dialog.getByLabel("Version name *").fill("Regular");
  await dialog.getByRole("button", { name: "Create draft version" }).click();

  await expect(dialog).toContainText("Regular · Rev 1");
  await expect(dialog).toContainText("School default");
  await expect(dialog).toContainText("All week · Priority 0 · draft");
  expect(createdPayload).toMatchObject({
    academic_year_id: 2026,
    scope_type: "school_default",
    section_id: null,
    day_scope_type: "all_week",
    weekday_mask: 127,
    priority: 0,
    name: "Regular",
  });

  for (const width of [320, 360, 390, 768, 1024, 1270, 1440]) {
    await page.setViewportSize({ width, height: 900 });
    await expect.poll(() => page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
    expect(await dialog.evaluate(element => element.scrollWidth <= element.clientWidth + 1), `Version manager should fit at ${width}px`).toBe(true);
  }
});
