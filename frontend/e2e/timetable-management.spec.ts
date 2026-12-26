import { expect, test } from "@playwright/test";

test("timetable period form validates every required field inline without browser validation", async ({ page }) => {
  const year = {
    id: 7, name: "2026–2027", starts_on: "2026-04-01", ends_on: "2027-03-31",
    status: "active", is_current: true,
  };
  const version = { id: 501, school_id: 10, academic_year_id: 7, name: "Manual Test", scope_type: "school_default", section_id: null, day_scope_type: "all_week", weekday_mask: 63, priority: 0, status: "draft", start_date: "2026-12-01", end_date: "2027-03-31", auto_publish: false, school_start_at: "08:30", school_end_at: "14:00", is_currently_published: false, school_local_today: "2026-12-25" };
  const timingSet = { id: 601, school_id: 10, academic_year_id: 7, timetable_version_id: 501, name: "Regular timings", sort_order: 1 };
  const weekdays = Array.from({ length: 7 }, (_, index) => ({ iso_weekday: index + 1, day_state: index < 6 ? "working" : "non_working", timing_set_id: index < 6 ? 601 : null }));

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
      await route.fulfill({ json: {
        access_token: "e2e-timetable-token",
        token_type: "Bearer",
        principal: { principal_id: 112, principal_type: "staff", status: "active", school_id: 10 },
      } });
      return;
    }
    if (path === "/auth/me") {
      await route.fulfill({ json: {
        principal_id: 112, principal_type: "staff", school_id: 10,
        username: "e2e-timetable-admin", permissions: ["timetable.read", "timetable.manage", "classes.read"],
      } });
      return;
    }
    if (path === "/school/sections") { await route.fulfill({ json: { sections: [{ id: 301, class_name: "Class 6", name: "A", is_active: true }] } }); return; }
    if (path === "/school/timetable/current-year") {
      await route.fulfill({ json: { academic_year: year } });
      return;
    }
    if (path === "/school/timetable/periods") {
      await route.fulfill({ json: { periods: [] } });
      return;
    }
    if (path === "/school/timetable/versions" && method === "GET") { await route.fulfill({ json: { versions: [version] } }); return; }
    if (path === "/school/timetable/timing-sets" && method === "GET") { await route.fulfill({ json: { timing_sets: [timingSet] } }); return; }
    if (path === "/school/timetable/version-weekdays" && method === "GET") { await route.fulfill({ json: { weekdays } }); return; }
    if (path === "/school/timetable/version-periods" && method === "GET") { await route.fulfill({ json: { periods: [] } }); return; }
    if (path === "/school/timetable/version-entries" && method === "GET") { await route.fulfill({ json: { entries: [] } }); return; }
    if (path === "/school/timetable/version-readiness" && method === "GET") { await route.fulfill({ json: { readiness: { is_ready: false, working_day_count: 6, invalid_timing_set_count: 0, missing_period_count: 6, blockers: ["Add periods to each working day."] } } }); return; }
    if (path === "/school/timetable/versions/501/publication-schedules" && method === "GET") { await route.fulfill({ json: { schedules: [] } }); return; }
    if (path === "/school/timetable/operational-week" && method === "GET") {
      await route.fulfill({ json: { timetable: { week_start: "2026-12-14", periods: [], entries: [], has_published_timetable: false } } });
      return;
    }
    if (path === "/school/timetable/entries") {
      await route.fulfill({ json: { entries: [] } });
      return;
    }
    await route.fulfill({ status: 404, json: { message: `No timetable fixture for ${method} ${path}.` } });
  });

  await page.goto("/");
  await page.getByLabel("Username").fill("e2e-timetable-admin");
  await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button", { name: /Continue/ }).click();
  await page.evaluate(() => { window.history.pushState({}, "", "/timetable"); window.dispatchEvent(new PopStateEvent("popstate")); });
  await expect(page.getByRole("heading", { level: 1, name: "Timetable" })).toBeVisible();

  await expect(page.getByRole("button", { name: "Add Period", exact: true })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Add Class", exact: true })).toHaveCount(0);
  await page.getByRole("button", { name: "Versions", exact: true }).click();
  const addPeriodButton = page.getByRole("button", { name: "Add period", exact: true });
  await expect(addPeriodButton).toBeVisible();
  await addPeriodButton.click();
  const periodDialog = page.getByRole("dialog", { name: /Add period/ });
  const form = page.locator(".timetable-version-period-new");
  await expect(periodDialog).toBeVisible();
  await expect(form).toBeVisible();
  for (const width of [320, 360, 390, 768, 1024]) {
    await page.setViewportSize({ width, height: 900 });
    await expect.poll(() => page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
    await expect.poll(() => periodDialog.evaluate(element => element.scrollWidth <= element.clientWidth + 1)).toBe(true);
    await expect.poll(() => form.evaluate(element => element.scrollWidth <= element.clientWidth + 1)).toBe(true);
  }
  await page.setViewportSize({ width: 1280, height: 900 });
  await form.getByLabel("Number *").fill("");
  await form.getByLabel("Period name *").fill("");
  await periodDialog.getByRole("button", { name: "Add period", exact: true }).click();
  const fields = [
    { label: "Number *", error: "Enter a positive whole period number.", id: "version-period-number-error" },
    { label: "Period name *", error: "Enter a period name between 1 and 80 characters.", id: "version-period-name-error" },
    { label: "Starts", error: "Choose a start time.", id: "version-period-start-error" },
    { label: "Ends", error: "Choose an end time.", id: "version-period-end-error" },
  ];
  for (const field of fields) {
    const input = form.getByLabel(field.label);
    await expect(input).toHaveAttribute("aria-invalid", "true");
    await expect(input).toHaveAttribute("aria-describedby", field.id);
    await expect(page.locator("#" + field.id + '[role="alert"]')).toHaveText(field.error);
  }
});


test("published operational timetable renders date-effective periods responsively", async ({ page }) => {
  await page.route("**/api/**", async route => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.startsWith("/api") ? url.pathname.slice(4) : url.pathname;
    const method = request.method();
    if (path === "/auth/refresh") {
      await route.fulfill({ status: 401, json: { message: "No active session" } });
      return;
    }
    if (path === "/auth/login" && method === "POST") {
      await route.fulfill({ json: { access_token: "e2e-timetable-token", token_type: "Bearer", principal: { principal_id: 112, principal_type: "staff", status: "active", school_id: 10 } } });
      return;
    }
    if (path === "/auth/me") {
      await route.fulfill({ json: { principal_id: 112, principal_type: "staff", school_id: 10, username: "e2e-timetable-admin", permissions: ["timetable.read", "timetable.manage", "classes.read"] } });
      return;
    }
    if (path === "/school/timetable/current-year") {
      await route.fulfill({ json: { academic_year: { id: 7, name: "2026–2027", starts_on: "2026-04-01", ends_on: "2027-03-31", status: "active", is_current: true } } });
      return;
    }
    if (path === "/school/sections") {
      await route.fulfill({ json: { sections: [{ id: 301, class_name: "Class 6", name: "A", is_active: true }] } });
      return;
    }
    if (path === "/school/timetable/periods") {
      await route.fulfill({ json: { periods: [] } });
      return;
    }
    if (path === "/school/timetable/entries") {
      await route.fulfill({ json: { entries: [] } });
      return;
    }
    if (path === "/school/timetable/operational-week" && method === "GET") {
      const nextWeek = url.searchParams.get("week_of") === "2026-12-21";
      const weekStart = nextWeek ? "2026-12-21" : "2026-12-14";
      const subject = nextWeek ? "Biology" : "Mathematics";
      const periodID = nextWeek ? 21 : 11;
      const day = nextWeek ? 2 : 1;
      const entry = {
        id: periodID + 100, school_id: 10, academic_year_id: 7, section_id: 301, section_name: "A", class_name: "Class 6",
        subject_id: 9, subject_name: subject, teacher_principal_id: 41, teacher_username: "teacher.one",
        teacher_subject_assignment_id: 12, period_id: periodID, period_number: 1, period_name: "Period 1",
        starts_at: nextWeek ? "10:00" : "09:00", ends_at: nextWeek ? "10:40" : "09:40",
        day_of_week: day, effective_date: weekStart,
      };
      const period = {
        id: periodID, school_id: 10, academic_year_id: 7, period_number: 1, name: "Period 1",
        starts_at: entry.starts_at, ends_at: entry.ends_at, is_break: false, day_of_week: day, effective_date: weekStart,
      };
      const openPeriod = {
        id: periodID + 1, school_id: 10, academic_year_id: 7, period_number: 2, name: "Period 2",
        starts_at: "11:00", ends_at: "11:40", is_break: false, day_of_week: day, effective_date: weekStart,
      };
      await route.fulfill({ json: { timetable: { week_start: weekStart, periods: [period, openPeriod], entries: [entry], has_published_timetable: true, timetable: { publication_id: 701, timetable_version_id: 501, name: "Term 1", effective_from: "2026-12-01", start_date: "2026-12-01", end_date: "2027-03-31", school_start_at: "08:30", school_end_at: "14:00" } } } });
      return;
    }
    await route.fulfill({ status: 404, json: { message: `No timetable fixture for ${method} ${path}.` } });
  });

  await page.goto("/");
  await page.getByLabel("Username").fill("e2e-timetable-admin");
  await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button", { name: /Continue/ }).click();
  await page.evaluate(() => { window.history.pushState({}, "", "/timetable"); window.dispatchEvent(new PopStateEvent("popstate")); });
  await expect(page.getByRole("heading", { level: 1, name: "Timetable" })).toBeVisible();
  await page.getByRole("button", { name: "Class / section" }).click();
  await page.getByRole("option", { name: "Class 6 · Section A" }).click();
  await expect(page.getByText("Mathematics", { exact: true })).toBeVisible();
  await expect(page.getByText(/09:00 AM\s*[–-]\s*09:40 AM/)).toBeVisible();
  await expect(page.getByRole("region", { name: "Current timetable details" })).toBeVisible();
  await expect(page.getByText("Term 1", { exact: true })).toBeVisible();
  await expect(page.getByText("Published", { exact: true })).toBeVisible();
  await expect(page.getByText("School Start", { exact: true })).toBeVisible();
  await expect(page.locator(".timetable-version-grid-empty").filter({ hasText: "—" }).first()).toBeVisible();
  for (const day of ["Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"]) {
    await expect(page.getByRole("columnheader", { name: day })).toBeVisible();
  }
  await expect(page.getByRole("columnheader", { name: "Sunday" })).toHaveCount(0);
  const operationalWeek = page.locator(".timetable-operational-week");
  for (const width of [320, 360, 390, 768, 1024, 1270, 1440]) {
    await page.setViewportSize({ width, height: 900 });
    await expect.poll(() => page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
    await expect.poll(() => operationalWeek.evaluate(element => element.scrollWidth <= element.clientWidth + 1)).toBe(true);
  }
});

test("recurring timetable assignment picker hides ended teacher assignments", async ({ page }) => {
  const version = { id: 501, school_id: 10, academic_year_id: 7, name: "Manual Test", scope_type: "school_default", section_id: null, day_scope_type: "all_week", weekday_mask: 63, priority: 0, status: "draft", start_date: "2026-12-01", end_date: "2027-03-31", auto_publish: false, school_start_at: "08:30", school_end_at: "14:00", is_currently_published: false, school_local_today: "2026-12-25" };
  const timingSet = { id: 601, school_id: 10, academic_year_id: 7, timetable_version_id: 501, name: "Regular timings", sort_order: 1 };
  const weekdays = Array.from({ length: 7 }, (_, index) => ({ iso_weekday: index + 1, day_state: index < 6 ? "working" : "non_working", timing_set_id: index < 6 ? 601 : null }));
  await page.route("**/api/**", async route => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.replace(/^\/api/, "");
    const method = request.method();
    if (path === "/auth/refresh") return route.fulfill({ status: 401, json: { message: "No active session" } });
    if (path === "/auth/login" && method === "POST") return route.fulfill({ json: { access_token: "e2e-timetable-token", token_type: "Bearer", principal: { principal_id: 112, principal_type: "staff", status: "active", school_id: 10 } } });
    if (path === "/auth/me") return route.fulfill({ json: { principal_id: 112, principal_type: "staff", school_id: 10, username: "e2e-timetable-admin", permissions: ["timetable.read", "timetable.manage", "classes.read", "teacher_assignments.read"] } });
    if (path === "/school/timetable/current-year") return route.fulfill({ json: { academic_year: { id: 7, name: "2026–2027", starts_on: "2026-04-01", ends_on: "2027-03-31", status: "active", is_current: true } } });
    if (path === "/school/sections") return route.fulfill({ json: { sections: [{ id: 301, class_name: "Class 12", name: "Science", is_active: true }] } });
    if (path === "/school/teacher-assignments") return route.fulfill({ json: { assignments: [
      { id: 6, academic_year_id: 7, section_id: 301, section_name: "Science", class_name: "Class 12", subject_id: 9, subject_name: "Chemistry", teacher_principal_id: 41, teacher_username: "test.ananya27", effective_from: "2026-12-07", effective_to: "2026-12-07", revoked_at: null },
      { id: 151, academic_year_id: 7, section_id: 301, section_name: "Science", class_name: "Class 12", subject_id: 9, subject_name: "Chemistry", teacher_principal_id: 41, teacher_username: "test.ananya27", effective_from: "2026-12-08", effective_to: null, revoked_at: null },
    ] } });
    if (path === "/school/timetable/periods") return route.fulfill({ json: { periods: [{ id: 31, school_id: 10, academic_year_id: 7, period_number: 1, name: "Period 1", starts_at: "09:00", ends_at: "09:40", is_break: false }] } });
    if (path === "/school/timetable/versions" && method === "GET") return route.fulfill({ json: { versions: [version] } });
    if (path === "/school/timetable/timing-sets" && method === "GET") return route.fulfill({ json: { timing_sets: [timingSet] } });
    if (path === "/school/timetable/version-weekdays" && method === "GET") return route.fulfill({ json: { weekdays } });
    if (path === "/school/timetable/version-periods" && method === "GET") return route.fulfill({ json: { periods: [{ id: 31, school_id: 10, academic_year_id: 7, timetable_version_id: 501, timing_set_id: 601, period_number: 1, name: "Period 1", starts_at: "09:00", ends_at: "09:40", is_break: false }] } });
    if (path === "/school/timetable/version-entries" && method === "GET") return route.fulfill({ json: { entries: [] } });
    if (path === "/school/timetable/version-readiness" && method === "GET") return route.fulfill({ json: { readiness: { is_ready: false, working_day_count: 6, invalid_timing_set_count: 0, missing_period_count: 5, blockers: ["Add class allocations."] } } });
    if (path === "/school/timetable/versions/501/publication-schedules" && method === "GET") return route.fulfill({ json: { schedules: [] } });
    if (path === "/school/timetable/entries") return route.fulfill({ json: { entries: [] } });
    if (path === "/school/timetable/operational-week") return route.fulfill({ json: { timetable: { week_start: "2026-12-14", periods: [], entries: [], has_published_timetable: false } } });
    return route.fulfill({ status: 404, json: { message: `No timetable fixture for ${method} ${path}.` } });
  });

  await page.goto("/");
  await page.getByLabel("Username").fill("e2e-timetable-admin");
  await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button", { name: /Continue/ }).click();
  await page.evaluate(() => { window.history.pushState({}, "", "/timetable"); window.dispatchEvent(new PopStateEvent("popstate")); });
  await expect(page.getByRole("heading", { level: 1, name: "Timetable" })).toBeVisible();
  await page.getByRole("button", { name: "Versions", exact: true }).click();
  const addClassButton = page.getByRole("button", { name: "Add class", exact: true }).first();
  await expect(addClassButton).toBeVisible();
  await addClassButton.click();
  await page.getByRole("button", { name: "Version entry teacher and subject" }).click();
  await expect(page.getByRole("option", { name: "Chemistry · test.ananya27" })).toHaveCount(1);
});

