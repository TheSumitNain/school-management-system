import { expect, test } from "@playwright/test";

test("Staff Management tabs remain usable without page overflow on mobile, tablet, desktop and landscape", async ({ page }) => {
  const permissions = [
    "users.read",
    "staff.attendance.read",
    "staff.leave.read",
    "staff.holidays.read",
    "staff.holidays.manage",
    "staff.substitutions.read",
    "staff.substitutions.manage",
    "timetable.read",
  ];

  await page.route("**/api/**", async route => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.replace(/^\/api/, "");

    if (path === "/auth/refresh") {
      await route.fulfill({ status: 401, json: { message: "No active session" } });
      return;
    }
    if (path === "/auth/login" && request.method() === "POST") {
      await route.fulfill({ json: {
        access_token: "staff-responsive-token",
        token_type: "Bearer",
        principal: { principal_id: 701, principal_type: "staff", status: "active", school_id: 10 },
      } });
      return;
    }
    if (path === "/auth/me") {
      await route.fulfill({ json: {
        principal_id: 701,
        principal_type: "staff",
        school_id: 10,
        school_timezone: "Asia/Kolkata",
        school_timezone_configured: true,
        username: "staff-responsive-admin",
        permissions,
      } });
      return;
    }
    if (path === "/school/staff" && request.method() === "GET") {
      await route.fulfill({ json: { staff: [] } });
      return;
    }
    if (path === "/school/staff-substitutions/uncovered" && request.method() === "GET") {
      const pageNumber = Number(url.searchParams.get("page") ?? 1);
      const pageSize = Number(url.searchParams.get("page_size") ?? 50);
      await route.fulfill({ json: { uncovered_periods: [], pagination: { page: pageNumber, page_size: pageSize, total: 0 } } });
      return;
    }
    if (path === "/school/staff-substitutions" && request.method() === "GET") {
      const pageNumber = Number(url.searchParams.get("page") ?? 1);
      const pageSize = Number(url.searchParams.get("page_size") ?? 50);
      await route.fulfill({ json: { substitutions: [], pagination: { page: pageNumber, page_size: pageSize, total: 0 } } });
      return;
    }
    if (path === "/school/timetable/current-year" && request.method() === "GET") {
      await route.fulfill({ json: { academic_year: { id: 2026, name: "2026–27", starts_on: "2026-04-01", ends_on: "2027-03-31", status: "active", is_current: true } } });
      return;
    }
    if (path === "/school/timetable/entries" && request.method() === "GET") {
      await route.fulfill({ json: { entries: [] } });
      return;
    }
    if (path === "/school/timetable/substitution-lesson-options" && request.method() === "GET") {
      const pageNumber = Number(url.searchParams.get("page") ?? 1);
      const pageSize = Number(url.searchParams.get("page_size") ?? 50);
      await route.fulfill({ json: { entries: [], pagination: { page: pageNumber, page_size: pageSize, total: 0 } } });
      return;
    }
    if (path === "/school/staff-attendance" && request.method() === "GET") {
      await route.fulfill({ json: { date: url.searchParams.get("date"), data: [] } });
      return;
    }
    if (path === "/school/staff-leave/requests" && request.method() === "GET") {
      const url = new URL(request.url());
      const page = Number(url.searchParams.get("page") ?? 1);
      const pageSize = Number(url.searchParams.get("page_size") ?? 50);
      await route.fulfill({ json: { data: [], pagination: { page, page_size: pageSize, total: 0 } } });
      return;
    }
    if (path === "/school/staff-leave/types" && request.method() === "GET") {
      await route.fulfill({ json: { data: [] } });
      return;
    }
    if (path === "/school/holidays/academic-years" && request.method() === "GET") {
      await route.fulfill({ json: { data: [{
        id: 2026,
        name: "2026-2027",
        starts_on: "2026-04-01",
        ends_on: "2027-03-31",
        status: "active",
        is_current: true,
      }] } });
      return;
    }
    if (path === "/school/holidays" && request.method() === "GET") {
      await route.fulfill({ json: { data: [{
        id: 901,
        academic_year_id: 2026,
        holiday_date: "2026-12-25",
        start_date: "2026-12-25",
        end_date: "2026-12-25",
        name: "Annual School Foundation and Community Celebration Day",
        category: "school_closure_special",
        description: "A school-wide celebration with families and community partners.",
        is_active: true,
      }] } });
      return;
    }

    await route.fulfill({ status: 404, json: { message: `No fixture for Staff responsive test: ${request.method()} ${path}` } });
  });

  await page.goto("/");
  await page.getByLabel("Username").fill("staff-responsive-admin");
  await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button", { name: /Continue/ }).click();

  await page.setViewportSize({ width: 390, height: 900 });
  const firstMobileMenu = page.getByRole("button", { name: "Open navigation" });
  await firstMobileMenu.click();
  await expect(firstMobileMenu).toHaveAttribute("aria-expanded", "true");
  await page.getByRole("navigation", { name: "Main navigation" }).getByRole("button", { name: "Staff", exact: true }).click();
  await expect(firstMobileMenu).toHaveAttribute("aria-expanded", "false");
  await expect(page.locator(".staff-workspace-tabs")).toBeVisible();

  for (const width of [320, 360, 390, 768, 1024, 1270, 1440]) {
    await page.setViewportSize({ width, height: 900 });
    await expect(page.getByRole("heading", { name: "Staff Management" })).toBeVisible();
    await expect(page.locator(".staff-workspace-tabs")).toBeVisible();
    await expect.poll(
      () => page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
      { message: `Staff Management should not cause page-level horizontal overflow at ${width}px` },
    ).toBe(true);
  }

  await page.getByRole("button", { name: "Attendance", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Staff attendance" })).toBeVisible();
  await page.getByRole("button", { name: "Switch to monthly summary", exact: true }).click();
  const dailyRegisterToggle = page.getByRole("button", { name: "Switch to daily register", exact: true });
  await expect(dailyRegisterToggle).toHaveText("Daily register");
  await dailyRegisterToggle.click();

  await page.getByRole("button", { name: "Staff Directory", exact: true }).click();
  await expect(page.getByRole("heading", { name: "All staff" })).toBeVisible();
  await expect(page.getByRole("textbox", { name: "Search staff by name, code, designation, mobile or username" })).toBeVisible();

  await page.getByRole("button", { name: "Substitutions", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Substitute Teacher Coverage" })).toBeVisible();
  await expect(page.getByRole("searchbox", { name: "Search staff for substitution filter" })).toBeVisible();
  for (const width of [320, 360, 390, 768, 1024, 1270, 1440]) {
    await page.setViewportSize({ width, height: 900 });
    await expect.poll(
      () => page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
      { message: `Staff Substitution should not cause page-level horizontal overflow at ${width}px` },
    ).toBe(true);
    const workspace = page.locator(".staff-substitution-workspace");
    await expect(workspace).toBeVisible();
    const workspaceFits = await workspace.evaluate(element => element.scrollWidth <= element.clientWidth + 1);
    expect(workspaceFits, `Staff Substitution content should fit within its workspace at ${width}px`).toBe(true);
    for (const panel of await page.locator(".staff-substitution-panel").all()) {
      const panelFits = await panel.evaluate(element => element.scrollWidth <= element.clientWidth + 1);
      expect(panelFits, `Substitution history panels should fit at ${width}px`).toBe(true);
    }
  }
  await page.getByRole("button", { name: "Leave", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Leave applications" })).toBeVisible();
  await page.getByRole("button", { name: "Holidays", exact: true }).click();
  const holidayRow = page.locator(".staff-leave-holiday-row");
  await expect(holidayRow).toContainText("Annual School Foundation and Community Celebration Day");
  for (const width of [320, 360, 390, 768, 1024, 1440]) {
    await page.setViewportSize({ width, height: 900 });
    await expect.poll(
      () => page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
      { message: `Holiday calendar should not cause page-level horizontal overflow at ${width}px` },
    ).toBe(true);
    const rowFits = await holidayRow.evaluate(element => element.scrollWidth <= element.clientWidth + 1);
    expect(rowFits, `Holiday row actions and long text should wrap within ${width}px`).toBe(true);
  }

  await page.setViewportSize({ width: 844, height: 390 });
  for (const section of [
    { tab: "Overview", heading: "People at a glance" },
    { tab: "Staff Directory", heading: "All staff" },
    { tab: "Attendance", heading: "Staff attendance" },
    { tab: "Leave", heading: "Leave applications" },
    { tab: "Holidays", heading: "Holiday calendar" },
    { tab: "Substitutions", heading: "Substitute Teacher Coverage" },
  ]) {
    await page.getByRole("button", { name: section.tab, exact: true }).click();
    await expect(page.getByRole("heading", { name: section.heading, exact: true })).toBeVisible();
    await expect.poll(
      () => page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
      { message: `Staff Management ${section.tab} should not overflow in landscape` },
    ).toBe(true);
    if (section.tab === "Substitutions") {
      const workspace = page.locator(".staff-substitution-workspace");
      await expect(workspace).toBeVisible();
      expect(await workspace.evaluate(element => element.scrollWidth <= element.clientWidth + 1), "Staff Substitution workspace should fit in landscape").toBe(true);
      for (const panel of await page.locator(".staff-substitution-panel").all()) {
        expect(await panel.evaluate(element => element.scrollWidth <= element.clientWidth + 1), "Staff Substitution history panels should fit in landscape").toBe(true);
      }
    }
  }
  await page.setViewportSize({ width: 1024, height: 768 });
  await expect.poll(() => page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
  const tabletWorkspace = page.locator(".staff-substitution-workspace");
  expect(await tabletWorkspace.evaluate(element => element.scrollWidth <= element.clientWidth + 1), "Staff Substitution workspace should fit on a landscape tablet").toBe(true);
  for (const panel of await page.locator(".staff-substitution-panel").all()) {
    expect(await panel.evaluate(element => element.scrollWidth <= element.clientWidth + 1), "Staff Substitution history panels should fit on a landscape tablet").toBe(true);
  }
});
