import { expect, test } from "@playwright/test";

test("timetable conflict preview checks the teacher across all sections despite the section filter", async ({ page }) => {
  const year = {
    id: 7, name: "2026–2027", starts_on: "2026-04-01", ends_on: "2027-03-31",
    status: "active", is_current: true,
  };
  const previousYear = {
    id: 8, name: "2025–2026", starts_on: "2025-04-01", ends_on: "2026-03-31",
    status: "active", is_current: false,
  };
  const entryQueries: string[] = [];
  const operationalQueries: string[] = [];
  let createRequests = 0;
  const deleteRequests: string[] = [];
  let timetableEntryRemoved = false;
  const updateRequests: Array<{ url: string; body: Record<string, unknown> }> = [];
  const periodUpdateRequests: Array<{ url: string; body: Record<string, unknown> }> = [];
  const periodReorderRequests: Array<{ url: string; body: Record<string, unknown> }> = [];
  let periodFixtures = [
    { id: 1, school_id: 10, academic_year_id: 7, period_number: 1, name: "Period 1", starts_at: "09:00", ends_at: "09:40", is_break: false },
    { id: 2, school_id: 10, academic_year_id: 7, period_number: 2, name: "Period 2", starts_at: "09:40", ends_at: "10:20", is_break: false },
  ];

  await page.route("**/api/**", async route => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.replace(/^\/api/, "");
    if (path === "/school/timetable/operational-week" && request.method() === "GET") {
      operationalQueries.push(url.search);
      return route.fulfill({ json: { timetable: { week_start: "2026-12-14", periods: [], entries: [], has_published_timetable: false } } });
    }
    const method = request.method();

    if (path === "/auth/refresh") {
      await route.fulfill({ status: 401, json: { message: "No active session" } });
      return;
    }
    if (path === "/auth/login" && method === "POST") {
      await route.fulfill({ json: {
        access_token: "e2e-timetable-conflict-token",
        token_type: "Bearer",
        principal: { principal_id: 112, principal_type: "staff", status: "active", school_id: 10 },
      } });
      return;
    }
    if (path === "/auth/me") {
      await route.fulfill({ json: {
        principal_id: 112, principal_type: "staff", school_id: 10, school_timezone: "Asia/Kolkata", school_timezone_configured: true,
        username: "e2e-timetable-admin",
        permissions: ["timetable.read", "timetable.manage", "academic_years.read", "classes.read", "teacher_assignments.read"],
      } });
      return;
    }
    if (path === "/school/academic-years" && method === "GET") {
      await route.fulfill({ json: { academic_years: [year, previousYear] } });
      return;
    }
    if (path === "/school/timetable/my-substitution-covers" && method === "GET") {
      await route.fulfill({ json: { substitutions: [], pagination: { page: 1, page_size: 50, total: 0 } } });
      return;
    }
    if (path === "/school/timetable/current-year") {
      await route.fulfill({ json: { academic_year: year } });
      return;
    }
    if (path === "/school/timetable/periods") {
      const requestedYearID = Number(url.searchParams.get("academic_year_id"));
      if (requestedYearID === previousYear.id) {
        await new Promise(resolve => setTimeout(resolve, 450));
        await route.fulfill({ json: { periods: [
          { id: 8, school_id: 10, academic_year_id: 8, period_number: 1, name: "Previous-year period", starts_at: "08:00", ends_at: "08:40", is_break: false },
        ] } });
        return;
      }
      await route.fulfill({ json: { periods: periodFixtures } });
      return;
    }
    if (path === "/school/timetable/periods/2/reorder" && method === "POST") {
      const body = request.postDataJSON() as Record<string, unknown>;
      periodReorderRequests.push({ url: request.url(), body });
      periodFixtures = periodFixtures.map(period => period.id === 2
        ? { ...period, period_number: 1 }
        : period.id === 1 ? { ...period, period_number: 2 } : period);
      await route.fulfill({ json: { periods: periodFixtures } });
      return;
    }
    if (path === "/school/timetable/entries" && method === "GET") {
      entryQueries.push(url.search);
      if (Number(url.searchParams.get("academic_year_id")) === previousYear.id) {
        await route.fulfill({ json: { entries: [] } });
        return;
      }
      const entries = [
        {
          id: 900, school_id: 10, academic_year_id: 7, section_id: 20,
          section_name: "A", class_name: "Class 6", subject_id: 11, subject_name: "Mathematics",
          teacher_principal_id: 501, teacher_username: "teacher.one", teacher_subject_assignment_id: 601,
          period_id: 1, period_number: 1, period_name: "Period 1", starts_at: "09:00", ends_at: "09:40",
          day_of_week: 1, room: "Room 1",
        },
        {
          id: 901, school_id: 10, academic_year_id: 7, section_id: 10,
          section_name: "B", class_name: "Class 6", subject_id: 14, subject_name: "History",
          teacher_principal_id: 503, teacher_username: "teacher.three", teacher_subject_assignment_id: 604,
          period_id: 2, period_number: 2, period_name: "Period 2", starts_at: "09:40", ends_at: "10:20",
          day_of_week: 1, room: "Room 2", has_substitution_history: true,
        },
      ];
      await route.fulfill({ json: { entries: timetableEntryRemoved ? entries.filter(entry => entry.id !== 900) : entries } });
      return;
    }
    if (path === "/school/sections" && method === "GET") {
      if (Number(url.searchParams.get("academic_year_id")) === previousYear.id) {
        await route.fulfill({ json: { sections: [] } });
        return;
      }
      await route.fulfill({ json: { sections: [
        { id: 10, school_id: 10, academic_year_id: 7, class_id: 6, class_name: "Class 6", name: "B", is_active: true },
        { id: 20, school_id: 10, academic_year_id: 7, class_id: 6, class_name: "Class 6", name: "A", is_active: true },
        { id: 30, school_id: 10, academic_year_id: 7, class_id: 7, class_name: "Class 7", name: "C", is_active: true },
      ] } });
      return;
    }
    if (path === "/school/teacher-assignments" && method === "GET") {
      if (Number(url.searchParams.get("academic_year_id")) === previousYear.id) {
        await route.fulfill({ json: { assignments: [] } });
        return;
      }
      await route.fulfill({ json: { assignments: [
        { id: 601, academic_year_id: 7, section_id: 20, section_name: "A", class_name: "Class 6", subject_id: 11, subject_name: "Mathematics", teacher_principal_id: 501, teacher_username: "teacher.one", revoked_at: null },
        { id: 602, academic_year_id: 7, section_id: 10, section_name: "B", class_name: "Class 6", subject_id: 12, subject_name: "Science", teacher_principal_id: 501, teacher_username: "teacher.one", revoked_at: null },
        { id: 603, academic_year_id: 7, section_id: 10, section_name: "B", class_name: "Class 6", subject_id: 13, subject_name: "English", teacher_principal_id: 502, teacher_username: "teacher.two", revoked_at: null },
        { id: 605, academic_year_id: 7, section_id: 20, section_name: "A", class_name: "Class 6", subject_id: 15, subject_name: "Physics", teacher_principal_id: 502, teacher_username: "teacher.two", revoked_at: null },
        { id: 606, academic_year_id: 7, section_id: 20, section_name: "A", class_name: "Class 6", subject_id: 16, subject_name: "Chemistry", teacher_principal_id: 503, teacher_username: "teacher.three", revoked_at: null },
      ] } });
      return;
    }
    if (path === "/school/timetable/entries" && method === "POST") {
      createRequests += 1;
      await route.fulfill({ status: 201, json: { entry: {} } });
      return;
    }
    if (path === "/school/timetable/entries/900" && method === "PATCH") {
      updateRequests.push({ url: request.url(), body: request.postDataJSON() as Record<string, unknown> });
      await route.fulfill({ json: { entry: {} } });
      return;
    }
    if (path === "/school/timetable/entries/900" && method === "DELETE") {
      deleteRequests.push(request.url());
      timetableEntryRemoved = true;
      await route.fulfill({ status: 200, json: {} });
      return;
    }
    if (path === "/school/timetable/periods/1" && method === "PATCH") {
      periodUpdateRequests.push({ url: request.url(), body: request.postDataJSON() as Record<string, unknown> });
      await route.fulfill({ json: { period: {} } });
      return;
    }
    await route.fulfill({ status: 404, json: { message: `No timetable conflict fixture for ${method} ${path}.` } });
  });

  await page.emulateMedia({ reducedMotion: "reduce" });
  await page.goto("/");
  await page.getByLabel("Username").fill("e2e-timetable-admin");
  await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button", { name: /Continue/ }).click();
  await page.evaluate(() => { window.history.pushState({}, "", "/timetable"); window.dispatchEvent(new PopStateEvent("popstate")); });
  await expect(page.getByRole("heading", { level: 1, name: "Timetable" })).toBeVisible();
  const previousWeekAction = page.getByRole("button", { name: "Previous week" });
  const previousWeekBounds = await previousWeekAction.boundingBox();
  expect(previousWeekBounds).not.toBeNull();
  expect(previousWeekBounds!.width).toBeGreaterThanOrEqual(32);
  expect(previousWeekBounds!.height).toBeGreaterThanOrEqual(32);
  await expect(page.getByText("Mathematics", { exact: true }).first()).toBeVisible();
  await page.getByRole("button", { name: "Academic year" }).click();
  await page.getByRole("option", { name: "2025–2026" }).click();
  await expect(page.getByText("Loading timetable…")).toBeVisible();
  await expect(page.getByText("Mathematics", { exact: true })).toHaveCount(0);
  // Switch back before the previous year's deliberately delayed response arrives.
  await page.getByRole("button", { name: "Academic year" }).click();
  await page.getByRole("option", { name: "2026–2027 · Current" }).click();
  await expect(page.getByText("Mathematics", { exact: true }).first()).toBeVisible();
  await page.waitForTimeout(550);
  await expect(page.getByText("Previous-year period")).toHaveCount(0);
  // Also verify that the other year can be loaded normally after the cancelled request.
  await page.getByRole("button", { name: "Academic year" }).click();
  await page.getByRole("option", { name: "2025–2026" }).click();
  await expect(page.getByText("Previous-year period")).toBeVisible();
  await page.getByRole("button", { name: "Academic year" }).click();
  await page.getByRole("option", { name: "2026–2027 · Current" }).click();
  await expect(page.getByText("Mathematics", { exact: true }).first()).toBeVisible();
  const reducedMotionStyles = await page.evaluate(() => {
    const spinner = document.createElement("span");
    spinner.className = "timetable-spinner";
    document.body.append(spinner);
    const spinnerAnimation = getComputedStyle(spinner).animationName;
    spinner.remove();
    const action = document.querySelector(".timetable-primary");
    return {
      spinnerAnimation,
      actionTransition: action ? getComputedStyle(action).transitionDuration : null,
    };
  });
  expect(reducedMotionStyles.spinnerAnimation).toBe("none");
  expect(Number.parseFloat(reducedMotionStyles.actionTransition ?? "1")).toBeLessThan(0.001);
  const protectedRemove = page.getByRole("button", { name: "Cannot remove History from Monday: substitution history exists" });
  await expect(protectedRemove).toBeDisabled();
  await expect(protectedRemove).toHaveAttribute("data-tooltip", "This class has substitution history and must be kept for historical records.");

  await page.getByRole("button", { name: "Show days" }).click();
  await page.getByRole("option", { name: "Monday" }).click();
  await expect(page.locator(".timetable-grid thead")).toContainText("Monday");
  await expect(page.locator(".timetable-grid thead")).not.toContainText("Tuesday");
  await page.getByRole("button", { name: "Show days" }).click();
  await page.getByRole("option", { name: "All days" }).click();
  await expect(page.locator(".timetable-grid thead")).toContainText("Tuesday");

  await page.locator(".timetable-filters").getByRole("button", { name: "Class / section" }).click();
  await page.getByRole("option", { name: "Class 6 · Section B" }).click();
  expect(entryQueries.length).toBeGreaterThan(0);
  expect(entryQueries.every(query => !new URLSearchParams(query).has("section_id"))).toBe(true);

  await page.getByRole("button", { name: "Add", exact: true }).click();
  await page.getByRole("dialog", { name: "Add to timetable" }).getByRole("button", { name: "Add class" }).click();
  const form = page.locator("form.timetable-form");
  await expect(form.locator("label").filter({ hasText: "Class / section *" })).toBeVisible();
  await expect(form.locator("label").filter({ hasText: "Teacher and subject assignment *" })).toBeVisible();
  await expect(form.locator("label").filter({ hasText: "Room (Optional)" })).toBeVisible();
  await form.getByRole("button", { name: "Add to timetable" }).click();
  const assignmentSelect = form.getByRole("button", { name: "Teacher and subject assignment" });
  await expect(form.getByText("Select an active teacher-subject assignment.")).toBeVisible();
  await expect(assignmentSelect).toHaveAttribute("aria-invalid", "true");
  await expect(assignmentSelect).toHaveAttribute("aria-describedby", "timetable-assignment-error");
  await expect(assignmentSelect).toBeFocused();
  await assignmentSelect.click();
  await page.getByRole("option", { name: "Science · teacher.one" }).click();
  await expect(assignmentSelect).not.toHaveAttribute("aria-invalid", "true");

  const review = page.locator(".timetable-slot-review");
  await expect(review).toContainText("Slot review · Monday · Period 1");
  await expect(review).toContainText("Already scheduled: Mathematics · Class 6 A");
  await expect(review).toContainText("Teacher's other classes on Monday");
  await expect(review).toContainText("P1 · Mathematics · Class 6 A");
  await expect(review).toContainText("No existing class for this section in the selected slot.");
  await expect(review).toContainText("An empty slot does not establish staff availability.");

  await form.getByRole("button", { name: "Add to timetable" }).click();
  await expect(page.getByText("This teacher is already scheduled in that period and day.")).toBeVisible();

  await form.getByRole("button", { name: "Teacher and subject assignment" }).click();
  await page.getByRole("option", { name: "English · teacher.two" }).click();
  await form.getByRole("button", { name: "Teaching period" }).click();
  await page.getByRole("option", { name: /2\. Period 2/ }).click();
  await expect(review).toContainText("No existing recurring class for this teacher in the selected slot.");
  await expect(review).toContainText("Already scheduled: History");
  await form.getByRole("button", { name: "Add to timetable" }).click();
  await expect(page.getByText("This section already has a class in that period and day.")).toBeVisible();
  expect(createRequests).toBe(0);

  await page.getByRole("dialog", { name: "Add class to timetable" }).getByRole("button", { name: "Cancel" }).click();
  const sectionFilter = page.locator(".timetable-filters").getByRole("button", { name: "Class / section" });
  await sectionFilter.click();
  await page.getByRole("option", { name: "Class 6 · Section A" }).click();
  await page.getByRole("button", { name: "Add class to Monday, Period 2" }).click();
  const slotForm = page.locator("form.timetable-form");
  await expect(slotForm.getByRole("button", { name: "Class / section" })).toContainText("Class 6 · Section A");
  await expect(slotForm.getByRole("button", { name: "Teaching period" })).toContainText("Period 2");
  await expect(slotForm.getByRole("button", { name: "Day of week" })).toContainText("Monday");
  await slotForm.getByRole("searchbox", { name: "Search teacher or subject assignment" }).fill("physics");
  await slotForm.getByRole("button", { name: "Teacher and subject assignment" }).click();
  await expect(page.getByRole("option", { name: "Physics · teacher.two" })).toBeVisible();
  await expect(page.getByRole("option", { name: "Chemistry · teacher.three" })).toHaveCount(0);
  await slotForm.getByRole("button", { name: "Cancel" }).click();

  const timetable = page.getByRole("table");
  await expect(timetable).toHaveAccessibleName("2026–2027 weekly timetable for Class 6 · Section A");
  const addPeriodAction = page.getByRole("button", { name: "Add", exact: true });
  await addPeriodAction.focus();
  // Switch Playwright's input modality to keyboard before checking :focus-visible.
  await page.keyboard.press("Tab");
  await page.keyboard.press("Shift+Tab");
  await expect(addPeriodAction).toHaveCSS("outline-style", "solid");
  await expect(addPeriodAction).toHaveCSS("outline-width", "2px");
  await expect(timetable.locator("thead th").first()).toHaveAttribute("scope", "col");
  await expect(timetable.locator("tbody th").first()).toHaveAttribute("scope", "row");

  const entryQueryCountBeforePeriodPreview = entryQueries.length;
  await page.getByRole("button", { name: "Edit Period 1" }).click();
  expect(entryQueries).toHaveLength(entryQueryCountBeforePeriodPreview);
  const periodDialog = page.getByRole("dialog", { name: "Edit timetable period" });
  await expect(periodDialog.locator(".timetable-period-impact")).toContainText("1 class use this period");
  await expect(periodDialog.locator(".timetable-period-impact")).toContainText("Current time: 09:00–09:40");
  await expect(periodDialog.locator(".timetable-period-impact")).toContainText("Monday");
  await expect(periodDialog.locator(".timetable-period-impact")).toContainText("Class 6 · Section A");
  await expect(periodDialog.locator(".timetable-period-impact")).toContainText("Mathematics · teacher.one");
  await periodDialog.getByRole("button", { name: "Save changes" }).click();
  await expect(page.getByText("No changes to save.")).toBeVisible();
  expect(periodUpdateRequests).toHaveLength(0);
  const breakCheckbox = periodDialog.getByLabel("This is a break period");
  await breakCheckbox.check();
  await periodDialog.getByRole("button", { name: "Save changes" }).click();
  await expect(periodDialog.getByRole("alert")).toContainText("Move the scheduled classes to another teaching period");
  await expect(breakCheckbox).toHaveAttribute("aria-invalid", "true");
  await expect(breakCheckbox).toHaveAttribute("aria-describedby", "timetable-period-break-error");
  await expect(breakCheckbox).toBeFocused();
  expect(periodUpdateRequests).toHaveLength(0);
  await breakCheckbox.uncheck();
  await expect(breakCheckbox).not.toHaveAttribute("aria-invalid", "true");
  await periodDialog.getByLabel("Starts at").fill("09:05");
  await periodDialog.getByRole("button", { name: "Save changes" }).click();
  await expect.poll(() => periodUpdateRequests.length).toBe(1);
  expect(periodUpdateRequests[0].url).toContain("/school/timetable/periods/1");
  expect(periodUpdateRequests[0].body).toMatchObject({
    academic_year_id: 7, period_number: 1, name: "Period 1", starts_at: "09:05", ends_at: "09:40", is_break: false,
  });

  await expect(periodDialog).toBeHidden();
  await page.getByRole("button", { name: "Add", exact: true }).click();
  await page.getByRole("dialog", { name: "Add to timetable" }).getByRole("button", { name: "Add period" }).click();
  const addPeriodDialog = page.getByRole("dialog", { name: "Add timetable period" });
  const periodNumber = addPeriodDialog.getByLabel("Period number");
  const periodName = addPeriodDialog.getByLabel("Period name");
  const periodStart = addPeriodDialog.getByLabel("Starts at");
  const periodEnd = addPeriodDialog.getByLabel("Ends at");
  await expect(addPeriodDialog.locator("label").filter({ hasText: "Period number *" })).toBeVisible();
  await expect(addPeriodDialog.locator("label").filter({ hasText: "Period name *" })).toBeVisible();
  await expect(addPeriodDialog.locator("label").filter({ hasText: "Starts at *" })).toBeVisible();
  await expect(addPeriodDialog.locator("label").filter({ hasText: "Ends at *" })).toBeVisible();
  await expect(periodNumber).toHaveValue("3");
  await addPeriodDialog.getByRole("button", { name: "Save period" }).click();
  await expect(periodName).toBeFocused();
  await expect(periodName).toHaveAttribute("aria-invalid", "true");
  await expect(periodName).toHaveAttribute("aria-describedby", "timetable-period-name-error");
  await expect(addPeriodDialog.getByText("Enter a period name.")).toBeVisible();
  await periodName.fill("Period 3");
  await expect(periodName).not.toHaveAttribute("aria-invalid", "true");
  await addPeriodDialog.getByRole("button", { name: "Save period" }).click();
  await expect(periodStart).toBeFocused();
  await expect(periodStart).toHaveAttribute("aria-invalid", "true");
  await expect(periodStart).toHaveAttribute("aria-describedby", "timetable-period-start-error");
  await periodStart.fill("10:20");
  await expect(periodStart).not.toHaveAttribute("aria-invalid", "true");
  await addPeriodDialog.getByRole("button", { name: "Save period" }).click();
  await expect(periodEnd).toBeFocused();
  await expect(periodEnd).toHaveAttribute("aria-invalid", "true");
  await expect(periodEnd).toHaveAttribute("aria-describedby", "timetable-period-end-error");
  await expect(addPeriodDialog.getByText("Choose an end time.")).toBeVisible();
  await periodEnd.fill("11:00");
  await expect(periodEnd).not.toHaveAttribute("aria-invalid", "true");
  await addPeriodDialog.getByRole("button", { name: "Cancel" }).click();

  const editAction = page.getByRole("button", { name: "Edit Mathematics for Monday" });
  const removeAction = page.getByRole("button", { name: "Remove Mathematics from Monday" });
  const editBounds = await editAction.boundingBox();
  const removeBounds = await removeAction.boundingBox();
  expect(editBounds).not.toBeNull();
  expect(removeBounds).not.toBeNull();
  expect(editBounds!.x + editBounds!.width).toBeLessThanOrEqual(removeBounds!.x);
  expect(editBounds!.width).toBeGreaterThanOrEqual(32);
  expect(editBounds!.height).toBeGreaterThanOrEqual(32);
  expect(removeBounds!.width).toBeGreaterThanOrEqual(32);
  expect(removeBounds!.height).toBeGreaterThanOrEqual(32);
  await editAction.click();
  const editDialog = page.getByRole("dialog", { name: "Edit timetable class" });
  const editForm = editDialog.locator("form.timetable-form");
  await expect(editForm.getByRole("button", { name: "Class / section" })).toContainText("Class 6 · Section A");
  await expect(editForm.getByRole("button", { name: "Teacher and subject assignment" })).toContainText("Mathematics · teacher.one");
  await expect(editForm.getByRole("button", { name: "Teaching period" })).toContainText("Period 1");
  await expect(editForm.getByRole("button", { name: "Day of week" })).toContainText("Monday");
  await expect(editDialog.locator(".timetable-slot-review")).toContainText("No existing recurring class for this teacher in the selected slot.");
  await editForm.getByRole("button", { name: "Save changes" }).click();
  await expect(page.getByText("No changes to save.")).toBeVisible();
  expect(updateRequests).toHaveLength(0);
  await editForm.getByPlaceholder("e.g. Room 12").fill("Room 12A");
  await editForm.getByRole("button", { name: "Save changes" }).click();
  await expect.poll(() => updateRequests.length).toBe(1);
  expect(updateRequests[0].url).toContain("/school/timetable/entries/900");
  expect(updateRequests[0].body).toMatchObject({
    academic_year_id: 7, section_id: 20, subject_id: 11, teacher_principal_id: 501,
    teacher_subject_assignment_id: 601, period_id: 1, day_of_week: 1, room: "Room 12A",
  });
  expect(createRequests).toBe(0);

  const firstPeriodUp = page.getByRole("button", { name: "Move Period 1 up" });
  const secondPeriodDown = page.getByRole("button", { name: "Move Period 2 down" });
  await expect(firstPeriodUp).toBeDisabled();
  await expect(secondPeriodDown).toBeDisabled();
  await page.getByRole("button", { name: "Move Period 2 up" }).click();
  await expect.poll(() => periodReorderRequests.length).toBe(1);
  expect(periodReorderRequests[0].url).toContain("/school/timetable/periods/2/reorder");
  expect(periodReorderRequests[0].body).toEqual({ academic_year_id: 7, direction: "up" });
  await expect(page.locator(".timetable-grid tbody tr").first()).toContainText("Period 2");
  await expect(page.getByRole("button", { name: "Move Period 2 up" })).toBeDisabled();
  await expect(page.getByRole("button", { name: "Move Period 1 down" })).toBeDisabled();

  const queryCountBeforeMobileNavigation = entryQueries.length;
  const operationalQueryCountBeforeSectionFilter = operationalQueries.length;
  // Tablet portrait should use the focused day navigator too, rather than the
  // compressed seven-column grid.
  await page.setViewportSize({ width: 768, height: 1024 });
  const tabletDayNav = page.getByRole("navigation", { name: "Choose timetable day" });
  await expect(tabletDayNav).toBeVisible();
  await tabletDayNav.getByRole("button", { name: "Wed" }).focus();
  await page.keyboard.press("Enter");
  await expect(page.locator(".timetable-grid")).toHaveClass(/single-day/);
  await expect(page.locator(".timetable-grid thead")).toContainText("Wednesday");
  expect(entryQueries).toHaveLength(queryCountBeforeMobileNavigation);
  const tabletDocumentWidth = await page.evaluate(() => document.documentElement.scrollWidth);
  expect(tabletDocumentWidth).toBeLessThanOrEqual(768);

  await page.setViewportSize({ width: 390, height: 844 });
  const mobileDayNav = page.getByRole("navigation", { name: "Choose timetable day" });
  await expect(mobileDayNav).toBeVisible();
  await mobileDayNav.getByRole("button", { name: "Tue" }).click();
  await expect(page.locator(".timetable-grid")).toHaveClass(/single-day/);
  await expect(page.locator(".timetable-grid thead")).toContainText("Tuesday");
  await expect(page.locator(".timetable-grid thead")).not.toContainText("Monday");
  expect(entryQueries).toHaveLength(queryCountBeforeMobileNavigation);

  await page.locator(".timetable-filters").getByRole("button", { name: "Class / section" }).click();
  await page.getByRole("option", { name: "Class 7 · Section C" }).click();
  await expect(page.locator(".timetable-section-empty")).toContainText("No classes scheduled for Class 7 · Section C");
  await expect(page.locator(".timetable-section-empty").getByRole("button", { name: "Add first class" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Add class to Tuesday, Period 1" })).toBeVisible();
  expect(entryQueries).toHaveLength(queryCountBeforeMobileNavigation);
  expect(operationalQueries).toHaveLength(operationalQueryCountBeforeSectionFilter + 1);

  await mobileDayNav.getByRole("button", { name: "All" }).click();
  await page.locator(".timetable-filters").getByRole("button", { name: "Class / section" }).click();
  await page.getByRole("option", { name: "Class 6 · Section A" }).click();
  const removeClass = page.getByRole("button", { name: "Remove Mathematics from Monday" });
  await removeClass.click();
  const removeDialog = page.getByRole("dialog", { name: "Remove timetable class?" });
  await expect(removeDialog).toContainText("Remove Mathematics from Class 6 · Section A on Monday?");
  await expect(removeDialog.locator(".app-modal-actions button").first()).toHaveText("Cancel");
  await expect(removeDialog.locator(".app-modal-actions button").last()).toHaveText("Remove class");
  await removeDialog.getByRole("button", { name: "Cancel" }).click();
  await expect(removeDialog).toHaveCount(0);
  await removeClass.click();
  await removeDialog.getByRole("button", { name: "Remove class" }).click();
  await expect.poll(() => deleteRequests.length).toBe(1);
  await expect(removeDialog).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Edit Mathematics for Monday" })).toHaveCount(0);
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
    if (path === "/school/timetable/periods") return route.fulfill({ json: { periods: [
      { id: 1, school_id: 10, academic_year_id: 7, period_number: 1, name: "Period 1", starts_at: "09:00", ends_at: "09:40", is_break: false },
    ] } });
    if (path === "/school/timetable/entries") return route.fulfill({ json: { entries: [
      { id: 910, school_id: 10, academic_year_id: 7, section_id: 20, section_name: "A", class_name: "Class 6", subject_id: 11, subject_name: "Mathematics", teacher_principal_id: 501, teacher_username: "teacher.one", period_id: 1, period_number: 1, period_name: "Period 1", starts_at: "09:00", ends_at: "09:40", day_of_week: 1, room: "Room 1" },
    ] } });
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
  await expect(page.getByRole("status")).toContainText("Read-only view");
  await expect(page.getByText("Mathematics", { exact: true })).toBeVisible();
  await expect(page.getByRole("button", { name: "Refresh" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Add", exact: true })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Add period" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Add class", exact: true })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Edit Mathematics for Monday" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: /Remove Mathematics from Monday/ })).toHaveCount(0);
  expect(sectionRequests).toBe(0);
  expect(assignmentRequests).toBe(0);
});

test("timetable load error can be retried without leaving stale partial data", async ({ page }) => {
  let entryRequests = 0;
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
    if (path === "/school/timetable/periods") return route.fulfill({ json: { periods: [
      { id: 1, school_id: 10, academic_year_id: 7, period_number: 1, name: "Period 1", starts_at: "09:00", ends_at: "09:40", is_break: false },
    ] } });
    if (path === "/school/timetable/entries") {
      entryRequests += 1;
      if (entryRequests === 1) return route.fulfill({ status: 503, json: { message: "Timetable service temporarily unavailable." } });
      return route.fulfill({ json: { entries: [
        { id: 911, school_id: 10, academic_year_id: 7, section_id: 20, section_name: "A", class_name: "Class 6", subject_id: 11, subject_name: "Mathematics", teacher_principal_id: 501, teacher_username: "teacher.one", period_id: 1, period_number: 1, period_name: "Period 1", starts_at: "09:00", ends_at: "09:40", day_of_week: 1, room: "Room 1" },
      ] } });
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
  expect(entryRequests).toBe(2);
});

test("timetable retry recovers when the initial academic-year request fails", async ({ page }) => {
  let yearRequests = 0;
  let periodRequests = 0;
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
    if (path === "/school/academic-years") {
      yearRequests += 1;
      // React.StrictMode mounts effects twice in the development E2E build.
      // Fail both initial discovery attempts so the live attempt exposes the error state;
      // the explicit user retry is the third request and succeeds.
      if (yearRequests <= 2) return route.fulfill({ status: 503, json: { message: "Academic years are temporarily unavailable." } });
      return route.fulfill({ json: { academic_years: [
        { id: 7, name: "2026–2027", starts_on: "2026-04-01", ends_on: "2027-03-31", status: "active", is_current: true },
      ] } });
    }
    if (path === "/school/timetable/periods") {
      periodRequests += 1;
      return route.fulfill({ json: { periods: [
        { id: 1, school_id: 10, academic_year_id: 7, period_number: 1, name: "Period 1", starts_at: "09:00", ends_at: "09:40", is_break: false },
      ] } });
    }
    if (path === "/school/timetable/entries") return route.fulfill({ json: { entries: [
      { id: 912, school_id: 10, academic_year_id: 7, section_id: 20, section_name: "A", class_name: "Class 6", subject_id: 11, subject_name: "Mathematics", teacher_principal_id: 501, teacher_username: "teacher.one", period_id: 1, period_number: 1, period_name: "Period 1", starts_at: "09:00", ends_at: "09:40", day_of_week: 1, room: "Room 1" },
    ] } });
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
  expect(periodRequests).toBe(1);
});

