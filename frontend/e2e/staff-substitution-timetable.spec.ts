import { expect, test } from "@playwright/test";

test("teacher timetable shows only the authenticated teacher's dated substitute covers", async ({ page }) => {
  const coverRequests: string[] = [];
  const permissions = ["timetable.read"];
  await page.route("**/api/**", async route => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.replace(/^\/api/, "");
    const method = request.method();
    if (path === "/auth/refresh") { await route.fulfill({ status: 401, json: { message: "No active session" } }); return; }
    if (path === "/auth/login" && method === "POST") {
      await route.fulfill({ json: { access_token: "teacher-cover-token", token_type: "Bearer", principal: { principal_id: 77, principal_type: "staff", status: "active", school_id: 10 } } }); return;
    }
    if (path === "/auth/me") {
      await route.fulfill({ json: { principal_id: 77, principal_type: "staff", school_id: 10, username: "cover-teacher", school_timezone: "Asia/Kolkata", school_timezone_configured: true, permissions } }); return;
    }
    if (path === "/school/timetable/current-year" && method === "GET") {
      await route.fulfill({ json: { academic_year: { id: 2026, name: "2026–27", starts_on: "2026-04-01", ends_on: "2027-03-31", status: "active", is_current: true } } }); return;
    }
    if (path === "/school/timetable/periods" && method === "GET") {
      await route.fulfill({ json: { periods: [{ id: 3, period_number: 1, name: "Period 1", starts_at: "09:00", ends_at: "09:45", is_break: false }] } }); return;
    }
    if (path === "/school/timetable/entries" && method === "GET") {
      await route.fulfill({ json: { entries: [{ id: 11, section_id: 4, section_name: "A", class_name: "Class 7", subject_id: 2, subject_name: "Mathematics", teacher_principal_id: 77, teacher_username: "cover-teacher", teacher_subject_assignment_id: 8, period_id: 3, period_number: 1, period_name: "Period 1", starts_at: "09:00", ends_at: "09:45", day_of_week: 1, has_substitution_history: false }] } }); return;
    }
    if (path === "/school/timetable/my-substitution-covers" && method === "GET") {
      coverRequests.push(url.search);
      const requestedPage = Number(url.searchParams.get("page") ?? 1);
      const base = {
        timetable_entry_id: 21, cover_date: "2026-12-14",
        original_teacher_principal_id: 88, original_teacher_name: "Original Teacher",
        substitute_teacher_principal_id: 77, substitute_teacher_name: "Cover Teacher",
        reason: "Original teacher on approved leave", status: "active",
        section_name: "B", class_name: "Class 8", subject_name: "Science",
        period_number: 3, period_name: "Period 3", starts_at: "10:30", ends_at: "11:15",
        created_by_principal_id: 12, created_at: "2026-12-10T08:00:00Z",
      };
      const substitutions = requestedPage === 1
        ? Array.from({ length: 50 }, (_, index) => ({ ...base, id: 501 + index }))
        : [{ ...base, id: 999, class_name: "Class 9", section_name: "C", subject_name: "English" }];
      await route.fulfill({ json: { substitutions, pagination: { page: requestedPage, page_size: 50, total: 51 } } }); return;
    }
    await route.fulfill({ status: 404, json: { message: `No fixture for ${method} ${path}` } });
  });
  await page.goto("/");
  await page.getByLabel("Username").fill("cover-teacher");
  await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button", { name: /Continue/ }).click();
  await page.getByRole("navigation", { name: "Main navigation" }).getByRole("button", { name: "Timetable", exact: true }).click();
  const panel = page.getByRole("region", { name: "My substitute cover assignments" });
  await expect(panel).toBeVisible();
  await expect(panel).toContainText("2026-12-14");
  await expect(panel).toContainText("Class 8 · B · Science");
  await expect(panel).toContainText("Covering for Original Teacher");
  await expect(panel).toContainText("Original teacher on approved leave");
  await expect(panel).toContainText("Showing 1–50 of 51");
  await panel.getByRole("button", { name: "Next" }).click();
  await expect(panel).toContainText("Showing 51–51 of 51");
  await expect(panel).toContainText("Class 9 · C · English");
  expect(coverRequests.some(query => query.includes("page=2"))).toBe(true);
  expect(coverRequests.length).toBeGreaterThan(0);
  for (const query of coverRequests) {
    expect(query).toContain("academic_year_id=2026");
    expect(query).not.toContain("teacher_principal_id");
  }
  for (const width of [320, 360, 390, 768, 1024, 1270, 1440]) {
    await page.setViewportSize({ width, height: 900 });
    await expect.poll(() => page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
    const fits = await panel.evaluate(element => element.scrollWidth <= element.clientWidth + 1);
    expect(fits, `Teacher cover panel should fit at ${width}px`).toBe(true);
  }
  for (const viewport of [{ width: 844, height: 390, label: "landscape phone" }, { width: 1024, height: 768, label: "landscape tablet" }]) {
    await page.setViewportSize({ width: viewport.width, height: viewport.height });
    await expect.poll(() => page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
    expect(await panel.evaluate(element => element.scrollWidth <= element.clientWidth + 1), `Teacher cover panel should fit in ${viewport.label} orientation`).toBe(true);
  }
});
