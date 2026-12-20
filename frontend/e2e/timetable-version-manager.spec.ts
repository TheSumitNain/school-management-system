import { expect, test } from "@playwright/test";

test("School Admin creates and reviews a draft timetable version", async ({ page }) => {
  let createdPayload: Record<string, unknown> | null = null;
  let previewPayload: Record<string, unknown> | null = null;
  let publishPayload: Record<string, unknown> | null = null;
  let reorderPayload: Record<string, unknown> | null = null;
  let deletedPeriodID: number | null = null;
  const periodOne = { id: 901, school_id: 10, academic_year_id: 2026, period_number: 1, name: "Period 1", starts_at: "09:00", ends_at: "09:40", is_break: false, timing_set_id: 801 };
  const periodTwo = { id: 902, school_id: 10, academic_year_id: 2026, period_number: 2, name: "Period 2", starts_at: "09:40", ends_at: "10:20", is_break: false, timing_set_id: 801 };
  let versionPeriods = [periodOne, periodTwo];
  const versionEntry = { id: 501, school_id: 10, academic_year_id: 2026, section_id: 12, section_name: "A", class_name: "Class 8", subject_id: 501, subject_name: "Mathematics", teacher_principal_id: 51, teacher_username: "teacher.one", teacher_subject_assignment_id: 601, period_id: 901, period_number: 1, period_name: "Period 1", starts_at: "09:00", ends_at: "09:40", day_of_week: 1, room: "Room 12", has_substitution_history: false, timetable_version_id: 701 };
  let published = false;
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
    if (path === "/school/timetable/operational-week" && method === "GET") {
      await route.fulfill({ json: { timetable: { week_start: "2026-12-14", periods: [], entries: [], has_published_timetable: false } } });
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
      await route.fulfill({ json: { assignments: [{ id: 601, academic_year_id: 2026, section_id: 12, section_name: "A", class_name: "Class 8", subject_id: 501, subject_name: "Mathematics", teacher_principal_id: 51, teacher_username: "teacher.one", effective_from: "2026-04-01", effective_to: null, revoked_at: null }] } });
      return;
    }
    if (path === "/school/timetable/versions" && method === "GET") {
      await route.fulfill({ json: { versions: published ? [{
        id: 701, school_id: 10, academic_year_id: 2026, scope_type: "school_default",
        section_id: null, day_scope_type: "all_week", weekday_mask: 127, priority: 0,
        name: "Regular", revision_number: 1, status: "published", legacy_compatibility: false,
        created_at: "2026-12-15T06:00:00Z", updated_at: "2026-12-16T06:00:00Z",
      }] : [] } });
      return;
    }
    if (path === "/school/timetable/timing-sets" && method === "GET") {
      await route.fulfill({ json: { timing_sets: [{ id: 801, school_id: 10, academic_year_id: 2026, timetable_version_id: 701, name: "Regular timings", sort_order: 1, created_at: "2026-12-15T06:00:00Z" }] } });
      return;
    }
    if (path === "/school/timetable/version-weekdays" && method === "GET") {
      await route.fulfill({ json: { weekdays: [] } });
      return;
    }
    if (path === "/school/timetable/version-readiness" && method === "GET") {
      await route.fulfill({ json: { readiness: { is_ready: true, weekday_count: 7, unresolved_weekday_count: 0, scope_mismatch_count: 0, working_weekday_count: 5, invalid_timing_set_count: 0, missing_period_count: 0, blockers: [] } } });
      return;
    }
    if (path === "/school/timetable/version-periods" && method === "GET") {
      await route.fulfill({ json: { periods: versionPeriods } });
      return;
    }
    if (path === "/school/timetable/versions/701/timing-sets/801/periods/902" && method === "DELETE") {
      deletedPeriodID = 902;
      versionPeriods = versionPeriods.filter(period => period.id !== 902);
      await route.fulfill({ json: { message: "Timetable period removed" } });
      return;
    }
    if (path === "/school/timetable/versions/701/timing-sets/801/periods/901/reorder" && method === "POST") {
      reorderPayload = request.postDataJSON() as Record<string, unknown>;
      versionPeriods = [
        { ...periodTwo, period_number: 1 },
        { ...periodOne, period_number: 2 },
      ];
      await route.fulfill({ json: { periods: versionPeriods } });
      return;
    }
    if (path === "/school/timetable/version-entries" && method === "GET") {
      await route.fulfill({ json: { entries: [versionEntry] } });
      return;
    }
    if (path === "/school/timetable/versions/701/publication-preview" && method === "POST") {
      previewPayload = request.postDataJSON() as Record<string, unknown>;
      await route.fulfill({ json: { preview: {
        version: { id: 701, name: "Regular", revision_number: 1, status: "draft" },
        effective_from: "2026-12-21", effective_until_exclusive: "2027-04-01",
        affected_dates: ["2026-12-21", "2026-12-28"], affected_sections: [12], affected_teachers: [51],
        affected_rooms: ["Science Lab"], conflicts: [], blockers: [], warnings: [], can_publish: true,
      } } });
      return;
    }
    if (path === "/school/timetable/versions/701/publish" && method === "POST") {
      publishPayload = request.postDataJSON() as Record<string, unknown>;
      published = true;
      await route.fulfill({ status: 201, json: { publication: {
        id: 901, school_id: 10, academic_year_id: 2026, scope_type: "school_default",
        section_id: null, day_scope_type: "all_week", weekday_mask: 127, priority: 0,
        timetable_version_id: 701, effective_from: "2026-12-21", effective_until_exclusive: "2027-04-01",
        published_at: "2026-12-16T06:00:00Z",
      }, message: "Timetable version published successfully" } });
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
  const workspace = page.locator(".timetable-version-page");
  await expect(workspace).toBeVisible();
  await expect(page.getByRole("button", { name: "Back to weekly timetable" })).toHaveCount(0);
  await expect(workspace).toContainText("No timetable versions have been created");
  await expect(workspace.locator(".timetable-version-list")).toBeVisible();
  await expect(workspace.locator(".timetable-version-list-item")).toHaveCount(0);
  await expect(workspace.getByRole("button", { name: "+ Create version" })).toBeVisible();
  await expect(workspace.getByRole("button", { name: "Create draft version" })).toHaveCount(0);
  await workspace.getByRole("button", { name: "+ Create version" }).click();
  const createDialog = page.getByRole("dialog", { name: "Create timetable version" });
  await expect(createDialog).toBeVisible();
  const versionName = createDialog.getByLabel("Version name *");
  await createDialog.getByRole("button", { name: "Create draft version" }).click();
  await expect(versionName).toHaveAttribute("aria-invalid", "true");
  await expect(createDialog.getByRole("alert")).toHaveText("Enter a version name between 1 and 120 characters.");
  await versionName.fill("Regular");
  await expect(versionName).not.toHaveAttribute("aria-invalid", "true");

  const priority = createDialog.locator("#timetable-version-priority");
  await priority.fill("1001");
  await createDialog.getByRole("button", { name: "Create draft version" }).click();
  await expect(priority).toHaveAttribute("aria-invalid", "true");
  await expect(priority).toHaveAttribute("aria-describedby", "timetable-version-priority-error timetable-version-priority-help");
  await expect(createDialog.locator("#timetable-version-priority-error")).toHaveText("Priority must be a whole number between -1000 and 1000.");
  await priority.fill("0");
  await expect(priority).not.toHaveAttribute("aria-invalid", "true");

  await createDialog.getByRole("button", { name: "Version scope" }).click();
  await page.getByRole("option", { name: "Complete section override" }).click();
  await createDialog.getByRole("button", { name: "Create draft version" }).click();
  const sectionSelect = createDialog.getByRole("button", { name: "Version section" });
  await expect(sectionSelect).toHaveAttribute("aria-invalid", "true");
  await expect(createDialog.locator("#timetable-version-section-error")).toHaveText("Choose the section for this complete timetable override.");
  await createDialog.getByRole("button", { name: "Version scope" }).click();
  await page.getByRole("option", { name: "School-wide default" }).click();

  await createDialog.getByRole("button", { name: "Version weekday scope" }).click();
  await page.getByRole("option", { name: "Selected weekdays only" }).click();
  await createDialog.getByRole("button", { name: "Create draft version" }).click();
  const weekdayFieldset = createDialog.locator(".timetable-version-weekdays");
  await expect(weekdayFieldset).toHaveAttribute("aria-invalid", "true");
  await expect(createDialog.locator("#timetable-version-weekdays-error")).toHaveText("Choose at least one, but not all seven, weekdays for a selected-weekday version.");
  const sundayCheckbox = weekdayFieldset.getByLabel("Sunday");
  await expect(sundayCheckbox).toHaveCSS("width", "18px");
  await expect(sundayCheckbox).toHaveCSS("height", "18px");
  await sundayCheckbox.uncheck();
  await expect(weekdayFieldset).not.toHaveAttribute("aria-invalid", "true");
  await createDialog.getByRole("button", { name: "Version weekday scope" }).click();
  await page.getByRole("option", { name: "All seven days" }).click();

  await createDialog.getByRole("button", { name: "Create draft version" }).click();

  await expect(workspace).toContainText("Regular · Rev 1");
  await expect(workspace.locator(".timetable-version-list-item")).toHaveCount(1);
  await expect(createDialog).toHaveCount(0);
  await expect(workspace.locator(".timetable-version-list-trigger")).toHaveAttribute("aria-expanded", "true");
  await expect(workspace).toContainText("School default");
  await expect(workspace).toContainText("All week · Priority 0");
  await workspace.locator(".timetable-version-list-trigger").click();
  await expect(workspace.locator(".timetable-version-configuration")).toHaveCount(0);
  await workspace.locator(".timetable-version-list-trigger").click();
  const versionConfiguration = workspace.locator(".timetable-version-configuration");
  await expect(versionConfiguration).toBeVisible();
  await expect(versionConfiguration.locator("xpath=..")).toHaveClass(/timetable-version-list-item/);
  await expect(versionConfiguration.locator("details.timetable-workspace-card")).toHaveCount(4);
  for (const heading of ["Weekday calendar", "Periods", "Timetable allocations", "Publication readiness and preview"]) {
    await expect(versionConfiguration.getByText(heading, { exact: true })).toBeVisible();
  }
  const readinessCard = versionConfiguration.locator("details.timetable-workspace-card").filter({ hasText: "Publication readiness and preview" });
  await readinessCard.locator("summary").click();
  await expect(readinessCard.getByText("Configuration ready")).toBeVisible();
  await expect(workspace.locator(".timetable-version-weekday-table")).toHaveCount(1);
  await expect(workspace.getByText("Weekday calendar", { exact: true })).toHaveCount(1);
  const timingSetList = workspace.locator(".timetable-timing-set-list").first();
  await expect(timingSetList).toBeVisible();
  await expect(timingSetList.locator("xpath=..")).toHaveClass(/timetable-workspace-card-body/);
  await expect(timingSetList.locator("xpath=..").locator("form.timetable-timing-set-create-form")).toHaveCount(0);
  await expect(workspace.locator(".timetable-timing-set-create-form")).toHaveCount(0);
  await expect(workspace.getByText("Save timing set", { exact: true })).toHaveCount(0);
  await expect(workspace.getByLabel("Timing set 801 name")).toHaveCount(0);
  await expect(workspace.getByLabel("Timing set 801 order")).toHaveCount(0);
  await expect(workspace.locator(".timetable-version-periods-heading")).toContainText("Regular timings");

  const periodTableWrap = workspace.locator(".timetable-version-period-table-wrap").first();
  const periodTable = periodTableWrap.locator(".timetable-version-period-table");
  await expect(periodTable).toBeVisible();
  const periodWrapBox = await periodTableWrap.boundingBox();
  const periodTableBox = await periodTable.boundingBox();
  expect(periodWrapBox).not.toBeNull();
  expect(periodTableBox).not.toBeNull();
  expect(Math.abs((periodTableBox?.width ?? 0) - (periodWrapBox?.width ?? 0))).toBeLessThan(2);
  const periodColumnWidths = await periodTable.locator("tbody tr").first().locator("td").evaluateAll(cells => cells.map(cell => cell.getBoundingClientRect().width));
  expect(periodColumnWidths[0]).toBeLessThan(periodColumnWidths[1]);
  expect(periodColumnWidths[1]).toBeLessThanOrEqual(230);
  expect(periodColumnWidths[3]).toBeGreaterThan(periodColumnWidths[1]);
  const periodWrapClientWidth = await periodTableWrap.evaluate(element => element.clientWidth);
  const periodTableScrollWidth = await periodTable.evaluate(element => element.scrollWidth);
  expect(periodTableScrollWidth).toBeLessThanOrEqual(periodWrapClientWidth);

  await expect(periodTable.locator("thead th")).toHaveText(["No.", "Period", "Time", "Actions"]);
  const versionPeriodRows = workspace.locator(".timetable-version-period-table tbody tr");
  await expect(versionPeriodRows).toHaveCount(2);
  await expect(versionPeriodRows.nth(0).getByRole("cell").nth(2)).toHaveText("09:00 AM – 09:40 AM");
  await versionPeriodRows.getByRole("button", { name: "Move Period 1 down" }).click();
  await expect(versionPeriodRows.nth(0).getByRole("cell").nth(1)).toHaveText("Period 2");
  await expect(versionPeriodRows.nth(1).getByRole("cell").nth(1)).toHaveText("Period 1");
  const firstPeriodActions = versionPeriodRows.nth(0).locator(".timetable-version-period-table-actions button");
  expect(await firstPeriodActions.evaluateAll(buttons => buttons.map(button => button.getAttribute("aria-label"))))
    .toEqual(["Move Period 2 up", "Move Period 2 down", "Edit Period 2", "Remove Period 2"]);
  expect(reorderPayload).toEqual({ academic_year_id: 2026, direction: "down" });

  await workspace.getByRole("button", { name: "Remove Period 2" }).click();
  await expect(page.getByText(/Remove Period 2 from the selected draft version/)).toBeVisible();
  await page.getByRole("button", { name: "Remove period", exact: true }).last().click();
  await expect(workspace.locator(".timetable-version-period-table tbody tr")).toHaveCount(1);
  expect(deletedPeriodID).toBe(902);

  await workspace.getByRole("button", { name: "Add period", exact: true }).click();
  await workspace.getByRole("button", { name: "Add period", exact: true }).last().click();
  await expect(page.getByText("Enter a period name between 1 and 80 characters.")).toBeVisible();
  await expect(page.getByText("Choose a start time.")).toBeVisible();
  await expect(page.getByText("Choose an end time.")).toBeVisible();
  await page.getByRole("button", { name: "Cancel", exact: true }).last().click();

  await workspace.getByRole("button", { name: "Edit Period 1" }).click();
  const editPeriodSave = page.getByRole("button", { name: "Save changes", exact: true });
  await expect(editPeriodSave).toBeDisabled();
  await page.getByLabel("Period name *").fill("Period 1 revised");
  await expect(editPeriodSave).toBeEnabled();
  await page.getByRole("button", { name: "Cancel", exact: true }).last().click();

  await workspace.getByRole("button", { name: "Add allocation", exact: true }).click();
  await page.getByRole("button", { name: "Add allocation", exact: true }).last().click();
  await expect(page.getByText("Choose a valid section for this version.")).toBeVisible();
  await expect(page.getByText("Choose an active assignment for this section.")).toBeVisible();
  await expect(page.getByText("Choose a configured working weekday.")).toBeVisible();
  await expect(page.getByText("Choose a teaching period from this weekday's timing set.")).toBeVisible();
  await page.getByRole("button", { name: "Cancel", exact: true }).last().click();

  await workspace.getByRole("button", { name: "Edit allocation" }).click();
  const saveAllocation = page.getByRole("button", { name: "Save allocation", exact: true });
  await expect(saveAllocation).toBeDisabled();
  await page.getByRole("button", { name: "Cancel", exact: true }).last().click();

  await workspace.getByLabel("Effective from *").fill("2026-12-21");
  await workspace.getByRole("button", { name: "Preview publication impact" }).click();
  await expect(workspace).toContainText("Ready to publish");
  await expect(workspace).toContainText("Science Lab");
  expect(previewPayload).toEqual({ effective_from: "2026-12-21" });
  await workspace.getByLabel("Publication reason *").fill("Approved term timetable");
  await workspace.getByRole("button", { name: "Confirm publish" }).click();
  await expect(workspace).toContainText("published");
  await expect(workspace.getByRole("button", { name: "Confirm publish" })).toHaveCount(0);
  await expect(workspace.getByRole("button", { name: "Remove Period 1" })).toHaveCount(0);
  expect(publishPayload).toEqual({ effective_from: "2026-12-21", reason: "Approved term timetable" });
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
    expect(await workspace.evaluate(element => element.scrollWidth <= element.clientWidth + 1), `Version manager should fit at ${width}px`).toBe(true);
  }
});
