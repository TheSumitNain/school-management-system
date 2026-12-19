import { expect, test } from "@playwright/test";

test("timetable period form validates every required field inline without browser validation", async ({ page }) => {
  const year = {
    id: 7, name: "2026–2027", starts_on: "2026-04-01", ends_on: "2027-03-31",
    status: "active", is_current: true,
  };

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
    if (path === "/school/timetable/current-year") {
      await route.fulfill({ json: { academic_year: year } });
      return;
    }
    if (path === "/school/timetable/periods") {
      await route.fulfill({ json: { periods: [] } });
      return;
    }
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

  await expect(page.getByRole("button", { name: "Add", exact: true })).toBeVisible();
  await expect(page.getByRole("button", { name: "Add period" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Add class", exact: true })).toHaveCount(0);
  await page.getByRole("button", { name: "Add", exact: true }).click();
  const addChooser = page.getByRole("dialog", { name: "Add to timetable" });
  const disabledAddClass = addChooser.getByRole("button", { name: "Add class" });
  await expect(disabledAddClass).toBeDisabled();
  await expect(disabledAddClass).toHaveCSS("opacity", "1");
  await expect(disabledAddClass).toHaveCSS("cursor", "not-allowed");
  await addChooser.getByRole("button", { name: "Add period" }).click();
  const form = page.locator("form.timetable-form");
  const periodDialog = page.getByRole("dialog", { name: "Add timetable period" });
  for (const width of [320, 360, 390, 768, 1024]) {
    await page.setViewportSize({ width, height: 900 });
    await expect.poll(() => page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
    await expect.poll(() => periodDialog.evaluate(element => element.scrollWidth <= element.clientWidth + 1)).toBe(true);
    await expect.poll(() => form.evaluate(element => element.scrollWidth <= element.clientWidth + 1)).toBe(true);
  }
  await page.setViewportSize({ width: 1280, height: 900 });
  await expect(form).toHaveAttribute("novalidate", "");
  const helper = page.getByText("Enter 1 for the first period, 2 for the second, and so on.");
  await expect(helper).toHaveCSS("font-size", "10px");
  await expect(page.getByLabel("Period name *")).toHaveCSS("font-size", "12px");
  await expect(page.getByLabel("Period name *").locator("xpath=ancestor::label")).toHaveCSS("font-size", "11px");

  await page.getByLabel(/Period number/).fill("");
  await page.getByRole("button", { name: "Save period" }).click();

  const fields = [
    { label: "Period number", error: "Enter a positive whole period number.", describedBy: "timetable-period-number-error" },
    { label: "Period name", error: "Enter a period name.", describedBy: "timetable-period-name-error" },
    { label: "Starts at", error: "Choose a start time.", describedBy: "timetable-period-start-error" },
    { label: "Ends at", error: "Choose an end time.", describedBy: "timetable-period-end-error" },
  ];

  for (const field of fields) {
    const input = page.getByLabel(new RegExp(field.label));
    await expect(input).toHaveAttribute("aria-invalid", "true");
    await expect(input).toHaveAttribute("aria-describedby", field.describedBy);
    await expect(page.locator(`#${field.describedBy}[role="alert"]`)).toHaveText(field.error);
  }
  await expect(page.locator("#timetable-period-number-error")).toBeVisible();
  await expect(page.locator("#timetable-period-name-error")).toBeVisible();
  await expect(page.locator("#timetable-period-start-error")).toBeVisible();
  await expect(page.locator("#timetable-period-end-error")).toBeVisible();
  await expect(page.locator("#timetable-period-number-error")).toHaveCSS("font-size", "11px");
  const helperColor = await helper.evaluate(element => getComputedStyle(element).color);
  const errorColor = await page.locator("#timetable-period-number-error").evaluate(element => getComputedStyle(element).color);
  expect(helperColor).not.toBe(errorColor);
});


test("published operational timetable renders date-effective periods and navigates weeks", async ({ page }) => {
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
      await route.fulfill({ json: { timetable: { week_start: weekStart, periods: [period, openPeriod], entries: [entry], has_published_timetable: true } } });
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
  await expect(page.getByText("09:00–09:40")).toBeVisible();
  await expect(page.getByText("No scheduled class", { exact: true })).toBeVisible();
  await expect(page.getByRole("button", { name: "Next week" })).toBeVisible();
  await page.getByRole("button", { name: "Next week" }).click();
  await expect(page.getByText("Biology", { exact: true })).toBeVisible();
  await expect(page.getByText("10:00–10:40")).toBeVisible();
  await page.getByRole("button", { name: "Previous week" }).click();
  await expect(page.getByText("Mathematics", { exact: true })).toBeVisible();
  const operationalWeek = page.locator(".timetable-operational-week");
  for (const width of [320, 360, 390, 768, 1024, 1270, 1440]) {
    await page.setViewportSize({ width, height: 900 });
    await expect.poll(() => page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
    await expect.poll(() => operationalWeek.evaluate(element => element.scrollWidth <= element.clientWidth + 1)).toBe(true);
  }
});

test("recurring timetable assignment picker hides ended teacher assignments", async ({ page }) => {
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
    if (path === "/school/timetable/periods") return route.fulfill({ json: { periods: [] } });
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
  await page.getByRole("button", { name: "Add", exact: true }).click();
  await page.getByRole("button", { name: "Add class" }).click();
  await page.getByRole("button", { name: "Class / section" }).click();
  await page.getByRole("option", { name: "Class 12 · Section Science" }).click();
  await page.getByRole("button", { name: "Teacher and subject assignment" }).click();
  await expect(page.getByRole("option", { name: "Chemistry · test.ananya27" })).toHaveCount(1);
});

