import { expect, test } from "@playwright/test";

test("Staff Substitution remains usable in phone and tablet landscape", async ({ page }) => {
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
  const localDateParts = Object.fromEntries(new Intl.DateTimeFormat("en-US", {
    timeZone: "Asia/Kolkata",
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  }).formatToParts(new Date()).map(part => [part.type, part.value]));
  const coverDate = `${localDateParts.year}-${localDateParts.month}-${localDateParts.day}`;
  const substitutionFixture = {
    id: 901,
    timetable_entry_id: 1101,
    cover_date: coverDate,
    original_teacher_principal_id: 501,
    original_teacher_name: "Ananya Sharma — Senior Secondary Mathematics Department",
    substitute_teacher_principal_id: 502,
    substitute_teacher_name: "Rahul Verma — Senior Secondary Mathematics Department",
    approved_leave_request_id: null,
    reason: "Original teacher unavailable for the full school day; cover arranged for the senior secondary mathematics programme.",
    status: "active",
    section_name: "Advanced Learning Group A",
    class_name: "Class 10 — Senior Secondary",
    subject_name: "Mathematics, Statistics and Applied Problem Solving",
    period_number: 4,
    period_name: "Extended Mathematics Period",
    starts_at: "11:15",
    ends_at: "12:00",
    room: "Senior Secondary Mathematics Laboratory — Room 204",
    created_by_principal_id: 101,
    created_at: "2026-12-12T05:30:00.000Z",
  };
  const uncoveredFixture = {
    id: 902,
    timetable_entry_id: 1102,
    cover_date: coverDate,
    class_name: "Class 10 — Senior Secondary",
    section_name: "Advanced Learning Group A",
    subject_name: "Physics and Applied Laboratory Practice",
    original_teacher_principal_id: 503,
    original_teacher_name: "Meera Kapoor — Senior Secondary Science Department",
    period_number: 5,
    period_name: "Practical Laboratory Period",
    starts_at: "12:00",
    ends_at: "12:45",
    room: "Senior Secondary Physics Laboratory — Room 305",
    reason: "No eligible substitute was available after checking the active teaching assignments, timetable conflicts and approved leave for this period.",
    status: "open",
    recorded_by_principal_id: 101,
    recorded_at: "2026-12-12T05:35:00.000Z",
    resolved_by_principal_id: null,
    resolved_at: null,
    resolved_substitution_id: null,
  };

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
      await route.fulfill({ json: { uncovered_periods: [uncoveredFixture], pagination: { page: pageNumber, page_size: pageSize, total: 1 } } });
      return;
    }
    if (path === "/school/staff-substitutions" && request.method() === "GET") {
      const pageNumber = Number(url.searchParams.get("page") ?? 1);
      const pageSize = Number(url.searchParams.get("page_size") ?? 50);
      await route.fulfill({ json: { substitutions: [substitutionFixture], pagination: { page: pageNumber, page_size: pageSize, total: 1 } } });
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
  await expect(page.getByRole("combobox", { name: "Search staff for substitution filter" })).toBeVisible();
  await expect(page.locator(".staff-substitution-record")).toHaveCount(2);
  await expect(page.getByText("Mathematics, Statistics and Applied Problem Solving")).toBeVisible();
  await expect(page.getByText("No eligible substitute was available after checking the active teaching assignments, timetable conflicts and approved leave for this period.")).toBeVisible();
  await expect(page.getByRole("button", { name: "Replace cover" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Cancel cover" })).toBeVisible();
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
    for (const record of await workspace.locator(".staff-substitution-record").all()) {
      const recordFits = await record.evaluate(element => element.scrollWidth <= element.clientWidth + 1);
      expect(recordFits, `Substitution history records should fit at ${width}px`).toBe(true);
      const main = record.locator(".staff-substitution-record-main");
      const mainFits = await main.evaluate(element => element.scrollWidth <= element.clientWidth + 1);
      expect(mainFits, `Substitution history record details should fit at ${width}px`).toBe(true);
      const actions = record.locator(".staff-substitution-record-actions");
      if (await actions.count()) {
        const actionsFit = await actions.evaluate(element => element.scrollWidth <= element.clientWidth + 1);
        expect(actionsFit, `Substitution history actions should fit at ${width}px`).toBe(true);
      }
    }
  }
  await page.setViewportSize({ width: 844, height: 390 });
  await expect(page.getByRole("heading", { name: "Substitute Teacher Coverage" })).toBeVisible();
  await expect.poll(
    () => page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
    { message: "Staff Substitution should not overflow in 844x390 landscape" },
  ).toBe(true);
  const phoneLandscapeWorkspace = page.locator(".staff-substitution-workspace");
  await expect(phoneLandscapeWorkspace).toBeVisible();
  expect(
    await phoneLandscapeWorkspace.evaluate(element => element.scrollWidth <= element.clientWidth + 1),
    "Staff Substitution workspace should fit in 844x390 landscape",
  ).toBe(true);
  for (const panel of await page.locator(".staff-substitution-panel").all()) {
    expect(
      await panel.evaluate(element => element.scrollWidth <= element.clientWidth + 1),
      "Staff Substitution history panels should fit in 844x390 landscape",
    ).toBe(true);
  }
  for (const record of await phoneLandscapeWorkspace.locator(".staff-substitution-record").all()) {
    expect(await record.evaluate(element => element.scrollWidth <= element.clientWidth + 1)).toBe(true);
    const main = record.locator(".staff-substitution-record-main");
    expect(await main.evaluate(element => element.scrollWidth <= element.clientWidth + 1)).toBe(true);
    const actions = record.locator(".staff-substitution-record-actions");
    if (await actions.count()) expect(await actions.evaluate(element => element.scrollWidth <= element.clientWidth + 1)).toBe(true);
  }

  await page.setViewportSize({ width: 1024, height: 768 });
  await expect.poll(
    () => page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
    { message: "Staff Substitution should not overflow on a 1024x768 landscape tablet" },
  ).toBe(true);
  const tabletLandscapeWorkspace = page.locator(".staff-substitution-workspace");
  expect(
    await tabletLandscapeWorkspace.evaluate(element => element.scrollWidth <= element.clientWidth + 1),
    "Staff Substitution workspace should fit on a 1024x768 landscape tablet",
  ).toBe(true);
  for (const panel of await page.locator(".staff-substitution-panel").all()) {
    expect(
      await panel.evaluate(element => element.scrollWidth <= element.clientWidth + 1),
      "Staff Substitution history panels should fit on a 1024x768 landscape tablet",
    ).toBe(true);
  }
  for (const record of await tabletLandscapeWorkspace.locator(".staff-substitution-record").all()) {
    expect(await record.evaluate(element => element.scrollWidth <= element.clientWidth + 1)).toBe(true);
    const main = record.locator(".staff-substitution-record-main");
    expect(await main.evaluate(element => element.scrollWidth <= element.clientWidth + 1)).toBe(true);
    const actions = record.locator(".staff-substitution-record-actions");
    if (await actions.count()) expect(await actions.evaluate(element => element.scrollWidth <= element.clientWidth + 1)).toBe(true);
  }
  for (const theme of ["light", "dark"] as const) {
    await page.locator("html").evaluate((element, value) => {
      element.setAttribute("data-theme", value);
    }, theme);
    for (const width of [320, 390, 768, 1024, 1440]) {
      await page.setViewportSize({ width, height: 900 });
      await page.getByRole("button", { name: "Add substitution", exact: true }).click();
      const dialog = page.getByRole("dialog", { name: "Assign substitute" });
      await expect(dialog).toBeVisible();
      const modal = dialog.locator(".app-modal");
      const modalContent = dialog.locator(".app-modal-content");
      await expect(dialog.getByLabel("Reason")).toBeVisible();
      await expect(dialog.getByRole("button", { name: "Cancel", exact: true })).toBeVisible();
      await expect(dialog.getByRole("button", { name: "Assign substitute", exact: true })).toBeVisible();

      const modalBounds = await modal.boundingBox();
      expect(modalBounds, `Assign substitute modal should have bounds in ${theme} theme at ${width}px`).not.toBeNull();
      expect(modalBounds!.x, `Modal should not extend past the left viewport edge in ${theme} at ${width}px`).toBeGreaterThanOrEqual(0);
      expect(modalBounds!.x + modalBounds!.width, `Modal should not extend past the right viewport edge in ${theme} at ${width}px`).toBeLessThanOrEqual(width + 1);
      expect(await modal.evaluate(element => element.scrollWidth <= element.clientWidth + 1)).toBe(true);
      expect(await modalContent.evaluate(element => element.scrollWidth <= element.clientWidth + 1)).toBe(true);
      expect(await modal.evaluate(element => ["auto", "scroll"].includes(getComputedStyle(element).overflowY))).toBe(true);

      const modalSurface = await modal.evaluate(element => getComputedStyle(element).backgroundColor);
      const reasonSurface = await dialog.getByLabel("Reason").evaluate(element => getComputedStyle(element).backgroundColor);
      expect(reasonSurface, `Reason field should use the modal surface in ${theme} theme at ${width}px`).toBe(modalSurface);
      await expect.poll(
        () => page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
        { message: `Assign substitute modal should not cause horizontal overflow in ${theme} theme at ${width}px` },
      ).toBe(true);

      await dialog.getByRole("button", { name: "Cancel", exact: true }).click();
      await expect(dialog).toHaveCount(0);
    }
  }
});
