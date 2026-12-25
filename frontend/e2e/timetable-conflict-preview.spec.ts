import { expect, test } from "@playwright/test";

test("weekly timetable displays the published operational schedule and filters sections without legacy writes", async ({ page }) => {
  let operationalRequests = 0;
  let legacyEntryRequests = 0;
  await page.route("**/api/**", async route => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.replace(/^\/api/, "");
    if (path === "/auth/refresh") return route.fulfill({ status: 401, json: { message: "No active session" } });
    if (path === "/auth/login" && request.method() === "POST") return route.fulfill({ json: {
      access_token: "e2e-published-week-token", token_type: "Bearer",
      principal: { principal_id: 112, principal_type: "staff", status: "active", school_id: 10 },
    } });
    if (path === "/auth/me") return route.fulfill({ json: {
      principal_id: 112, principal_type: "staff", school_id: 10,
      school_timezone: "Asia/Kolkata", school_timezone_configured: true,
      username: "e2e-published-week-admin",
      permissions: ["timetable.read", "timetable.manage", "academic_years.read", "classes.read"],
    } });
    if (path === "/school/academic-years") return route.fulfill({ json: { academic_years: [
      { id: 7, name: "2026–2027", starts_on: "2026-04-01", ends_on: "2027-03-31", status: "active", is_current: true },
    ] } });
    if (path === "/school/sections") return route.fulfill({ json: { sections: [
      { id: 20, school_id: 10, academic_year_id: 7, class_id: 6, class_name: "Class 6", name: "A", is_active: true },
      { id: 21, school_id: 10, academic_year_id: 7, class_id: 6, class_name: "Class 6", name: "B", is_active: true },
    ] } });
    if (path === "/school/timetable/operational-week") {
      operationalRequests += 1;
      return route.fulfill({ json: { timetable: {
        week_start: "2026-12-14", has_published_timetable: true,
        periods: [
          { id: 1, period_id: 1, period_number: 1, name: "Period 1", starts_at: "09:00", ends_at: "09:40", is_break: false, day_of_week: 1 },
          { id: 1, period_id: 1, period_number: 1, name: "Period 1", starts_at: "09:00", ends_at: "09:40", is_break: false, day_of_week: 2 },
        ],
        entries: [
          { id: 901, section_id: 20, class_name: "Class 6", section_name: "A", subject_name: "Mathematics", teacher_username: "teacher.one", period_id: 1, period_number: 1, day_of_week: 1, room: "Room 1" },
          { id: 902, section_id: 21, class_name: "Class 6", section_name: "B", subject_name: "History", teacher_username: "teacher.two", period_id: 1, period_number: 1, day_of_week: 1, room: "Room 2" },
        ],
      } } });
    }
    if (path === "/school/timetable/entries") { legacyEntryRequests += 1; return route.fulfill({ status: 404, json: { message: "Legacy entries endpoint must not be used." } }); }
    return route.fulfill({ status: 404, json: { message: `Unexpected weekly timetable request: ${request.method()} ${path}` } });
  });

  await page.goto("/");
  await page.getByLabel("Username").fill("e2e-published-week-admin");
  await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button", { name: /Continue/ }).click();
  await page.evaluate(() => { window.history.pushState({}, "", "/timetable"); window.dispatchEvent(new PopStateEvent("popstate")); });
  await expect(page.getByRole("heading", { level: 1, name: "Timetable" })).toBeVisible();
  const publishedGrid = page.getByRole("region", { name: "Published weekly timetable" });
  await expect(publishedGrid).toBeVisible();
  await expect(publishedGrid.getByText("Mathematics", { exact: true })).toBeVisible();
  await expect(publishedGrid.getByText("History", { exact: true })).toBeVisible();
  await expect(page.getByRole("button", { name: "Add Period", exact: true })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Add Class", exact: true })).toHaveCount(0);

  await page.locator(".timetable-filters").getByRole("button", { name: "Class / section" }).click();
  await page.getByRole("option", { name: "Class 6 · Section A" }).click();
  await expect(publishedGrid.getByText("Mathematics", { exact: true })).toBeVisible();
  await expect(publishedGrid.getByText("History", { exact: true })).toHaveCount(0);
  expect(operationalRequests).toBeGreaterThan(0);
  expect(legacyEntryRequests).toBe(0);
});

test("timetable read-only permission exposes the schedule without mutation controls", async ({ page }) => {
  let sectionRequests = 0;
  let assignmentRequests = 0;
  await page.route("**/api/**", async route => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.replace(/^\/api/, "");
    if (path === "/school/timetable/operational-week" && request.method() === "GET") {
      return route.fulfill({ json: { timetable: { week_start: "2026-12-14", periods: [], entries: [], has_published_timetable: false } } });
    }
    if (path === "/auth/refresh") return route.fulfill({ status: 401, json: { message: "No active session" } });
    if (path === "/auth/login" && request.method() === "POST") return route.fulfill({ json: {
      access_token: "e2e-timetable-readonly-token", token_type: "Bearer",
      principal: { principal_id: 113, principal_type: "staff", status: "active", school_id: 10 },
    } });
    if (path === "/auth/me") return route.fulfill({ json: {
      principal_id: 113, principal_type: "staff", school_id: 10, school_timezone: "Asia/Kolkata", school_timezone_configured: true, username: "e2e-timetable-reader",
      permissions: ["timetable.read", "academic_years.read"],
    } });
    if (path === "/school/academic-years") return route.fulfill({ json: { academic_years: [
      { id: 7, name: "2026–2027", starts_on: "2026-04-01", ends_on: "2027-03-31", status: "active", is_current: true },
    ] } });
    if (path === "/school/timetable/current-year") return route.fulfill({ json: { academic_year: {
      id: 7, name: "2026–2027", starts_on: "2026-04-01", ends_on: "2027-03-31", status: "active", is_current: true,
    } } });
    if (path === "/school/timetable/operational-week") return route.fulfill({ json: { timetable: {
      week_start: "2026-12-14", has_published_timetable: true,
      periods: [{ id: 1, period_number: 1, name: "Period 1", starts_at: "09:00", ends_at: "09:40", is_break: false, day_of_week: 1 }],
      entries: [{ id: 910, section_id: 20, section_name: "A", class_name: "Class 6", subject_name: "Mathematics", teacher_username: "teacher.one", period_id: 1, period_number: 1, day_of_week: 1, room: "Room 1" }],
    } } });
    if (path === "/school/timetable/my-substitution-covers") return route.fulfill({ json: { substitutions: [], pagination: { page: 1, page_size: 50, total: 0 } } });
    if (path === "/school/sections") { sectionRequests += 1; return route.fulfill({ status: 403, json: { message: "Forbidden" } }); }
    if (path === "/school/teacher-assignments") { assignmentRequests += 1; return route.fulfill({ status: 403, json: { message: "Forbidden" } }); }
    return route.fulfill({ status: 404, json: { message: `Unexpected read-only request: ${request.method()} ${path}` } });
  });

  await page.goto("/");
  await page.getByLabel("Username").fill("e2e-timetable-reader");
  await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button", { name: /Continue/ }).click();
  await page.evaluate(() => { window.history.pushState({}, "", "/timetable"); window.dispatchEvent(new PopStateEvent("popstate")); });
  await expect(page.getByRole("heading", { level: 1, name: "Timetable" })).toBeVisible();
  const publishedGrid = page.getByRole("region", { name: "Published weekly timetable" });
  await expect(publishedGrid).toBeVisible();
  await expect(publishedGrid.getByText("Mathematics", { exact: true })).toBeVisible();
  await expect(page.getByRole("button", { name: "Refresh" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Add Period", exact: true })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Add Class", exact: true })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Edit Mathematics for Monday" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: /Remove Mathematics from Monday/ })).toHaveCount(0);
  expect(sectionRequests).toBe(0);
  expect(assignmentRequests).toBe(0);
});

test("timetable load error can be retried without leaving stale partial data", async ({ page }) => {
  let operationalRequests = 0;
  await page.route("**/api/**", async route => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.replace(/^\/api/, "");
    if (path === "/school/timetable/operational-week" && request.method() === "GET") {
      return route.fulfill({ json: { timetable: { week_start: "2026-12-14", periods: [], entries: [], has_published_timetable: false } } });
    }
    if (path === "/auth/refresh") return route.fulfill({ status: 401, json: { message: "No active session" } });
    if (path === "/auth/login" && request.method() === "POST") return route.fulfill({ json: {
      access_token: "e2e-timetable-retry-token", token_type: "Bearer",
      principal: { principal_id: 114, principal_type: "staff", status: "active", school_id: 10 },
    } });
    if (path === "/auth/me") return route.fulfill({ json: {
      principal_id: 114, principal_type: "staff", school_id: 10, school_timezone: "Asia/Kolkata", school_timezone_configured: true, username: "e2e-timetable-retry",
      permissions: ["timetable.read", "academic_years.read"],
    } });
    if (path === "/school/academic-years") return route.fulfill({ json: { academic_years: [
      { id: 7, name: "2026–2027", starts_on: "2026-04-01", ends_on: "2027-03-31", status: "active", is_current: true },
    ] } });
    if (path === "/school/timetable/operational-week") {
      operationalRequests += 1;
      if (operationalRequests === 1) return route.fulfill({ status: 503, json: { message: "Timetable service temporarily unavailable." } });
      return route.fulfill({ json: { timetable: {
        week_start: "2026-12-14", has_published_timetable: true,
        periods: [{ id: 1, period_number: 1, name: "Period 1", starts_at: "09:00", ends_at: "09:40", is_break: false, day_of_week: 1 }],
        entries: [{ id: 911, section_id: 20, section_name: "A", class_name: "Class 6", subject_name: "Mathematics", teacher_username: "teacher.one", period_id: 1, period_number: 1, day_of_week: 1, room: "Room 1" }],
      } } });
    }
    if (path === "/school/timetable/my-substitution-covers") {
      return route.fulfill({ json: { substitutions: [], pagination: { page: 1, page_size: 50, total: 0 } } });
    }
    return route.fulfill({ status: 404, json: { message: `Unexpected retry request: ${request.method()} ${path}` } });
  });

  await page.goto("/");
  await page.getByLabel("Username").fill("e2e-timetable-retry");
  await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button", { name: /Continue/ }).click();
  await page.evaluate(() => { window.history.pushState({}, "", "/timetable"); window.dispatchEvent(new PopStateEvent("popstate")); });
  await expect(page.getByRole("heading", { level: 1, name: "Timetable" })).toBeVisible();
  const loadError = page.locator(".timetable-state.error");
  await expect(loadError).toContainText("Could not load timetable");
  await expect(loadError).toContainText("Timetable service temporarily unavailable.");
  await expect(page.getByText("Mathematics", { exact: true })).toHaveCount(0);
  await loadError.getByRole("button", { name: "Try again" }).click();
  await expect(page.getByText("Mathematics", { exact: true })).toBeVisible();
  await expect(page.locator(".timetable-state.error")).toHaveCount(0);
  expect(operationalRequests).toBe(2);
});

test("timetable retry recovers when the initial academic-year request fails", async ({ page }) => {
  let yearRequests = 0;
  let operationalRequests = 0;
  await page.route("**/api/**", async route => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.replace(/^\/api/, "");
    if (path === "/school/timetable/operational-week" && request.method() === "GET") {
      return route.fulfill({ json: { timetable: { week_start: "2026-12-14", periods: [], entries: [], has_published_timetable: false } } });
    }
    if (path === "/auth/refresh") return route.fulfill({ status: 401, json: { message: "No active session" } });
    if (path === "/auth/login" && request.method() === "POST") return route.fulfill({ json: {
      access_token: "e2e-timetable-year-retry-token", token_type: "Bearer",
      principal: { principal_id: 115, principal_type: "staff", status: "active", school_id: 10 },
    } });
    if (path === "/auth/me") return route.fulfill({ json: {
      principal_id: 115, principal_type: "staff", school_id: 10, school_timezone: "Asia/Kolkata", school_timezone_configured: true, username: "e2e-timetable-year-retry",
      permissions: ["timetable.read", "academic_years.read"],
    } });
    if (path === "/school/timetable/current-year") {
      yearRequests += 1;
      // React.StrictMode mounts effects twice in the development E2E build.
      // Fail both initial discovery attempts so the live attempt exposes the error state;
      // the explicit user retry is the third request and succeeds.
      if (yearRequests <= 2) return route.fulfill({ status: 503, json: { message: "Academic years are temporarily unavailable." } });
      return route.fulfill({ json: { academic_year: {
        id: 7, name: "2026–2027", starts_on: "2026-04-01", ends_on: "2027-03-31", status: "active", is_current: true,
      } } });
    }
    if (path === "/school/timetable/operational-week") { operationalRequests += 1; return route.fulfill({ json: { timetable: {
      week_start: "2026-12-14", has_published_timetable: true,
      periods: [{ id: 1, period_number: 1, name: "Period 1", starts_at: "09:00", ends_at: "09:40", is_break: false, day_of_week: 1 }],
      entries: [{ id: 912, section_id: 20, section_name: "A", class_name: "Class 6", subject_name: "Mathematics", teacher_username: "teacher.one", period_id: 1, period_number: 1, day_of_week: 1, room: "Room 1" }],
    } } }); }
    if (path === "/school/timetable/my-substitution-covers") {
      return route.fulfill({ json: { substitutions: [], pagination: { page: 1, page_size: 50, total: 0 } } });
    }
    return route.fulfill({ status: 404, json: { message: `Unexpected academic-year retry request: ${request.method()} ${path}` } });
  });

  await page.goto("/timetable");
  await page.getByLabel("Username").fill("e2e-timetable-year-retry");
  await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button", { name: /Continue/ }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Timetable" })).toBeVisible();
  await expect.poll(() => yearRequests).toBe(2);
  const loadError = page.locator(".timetable-state.error");
  await expect(loadError).toContainText("Could not load timetable");
  await expect(loadError).toContainText("Academic years are temporarily unavailable.");
  await loadError.getByRole("button", { name: "Try again" }).click();
  await expect(page.getByText("Mathematics", { exact: true })).toBeVisible();
  await expect(page.locator(".timetable-state.error")).toHaveCount(0);
  expect(yearRequests).toBe(3);
  expect(operationalRequests).toBeGreaterThan(0);
});

