import { expect, test } from "@playwright/test";

async function chooseDate(dialog: import("@playwright/test").Locator, label: string, isoDate: string) {
  const [year, month, day] = isoDate.split("-").map(Number);
  const monthLabel = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"][month - 1];
  await dialog.getByRole("button", { name: label, exact: true }).click();
  const calendar = dialog.getByRole("dialog", { name: `Choose ${label.toLowerCase()}` });
  await calendar.getByRole("button", { name: "Choose year" }).click();
  await calendar.getByRole("button", { name: String(year), exact: true }).click();
  await calendar.getByRole("button", { name: "Choose month" }).click();
  await calendar.getByRole("group", { name: "Months" }).getByRole("button", { name: monthLabel, exact: true }).click();
  await calendar.locator(".app-date-day").filter({ hasText: new RegExp("^" + day + "$") }).click();
}

test("School Admin creates and reviews a draft timetable version", async ({ page }) => {
  let createdPayload: Record<string, unknown> | null = null;
  let createVersionRequests = 0;
  let weekdayBatchAttempts = 0;
  let publicationAlertRequests = 0;
  let alertAcknowledgementRequests = 0;
  let updatedPayload: Record<string, unknown> | null = null;
  let publishedUpdatePayload: Record<string, unknown> | null = null;
  let weekdayBatchPayload: { academic_year_id: number; weekdays: Array<{ iso_weekday: number; day_state: string; timing_set_id?: number | null }> } | null = null;
  let publishPayload: Record<string, unknown> | null = null;
  let schedulePayload: Record<string, unknown> | null = null;
  let scheduled = false;
  let scheduleCancelled = false;
  let reorderPayload: Record<string, unknown> | null = null;
  let publishedReorderPayload: Record<string, unknown> | null = null;
  let deletedPeriodID: number | null = null;
  let updatedPeriod: Record<string, unknown> | null = null;
  let createdVersionPeriod: Record<string, unknown> | null = null;
  const periodOne = { id: 901, school_id: 10, academic_year_id: 2026, period_number: 1, name: "Period 1", starts_at: "09:00", ends_at: "09:40", is_break: false, timing_set_id: 801 };
  const periodTwo = { id: 902, school_id: 10, academic_year_id: 2026, period_number: 2, name: "Period 2", starts_at: "09:40", ends_at: "10:20", is_break: false, timing_set_id: 801 };
  let versionPeriods = [periodOne, periodTwo];
  const versionEntry = { id: 501, school_id: 10, academic_year_id: 2026, section_id: 12, section_name: "A", class_name: "Class 8", subject_id: 501, subject_name: "Mathematics", teacher_principal_id: 51, teacher_username: "teacher.one", teacher_subject_assignment_id: 601, period_id: 901, period_number: 1, period_name: "Period 1", starts_at: "09:00", ends_at: "09:40", day_of_week: 1, room: "Room 12", has_substitution_history: false, timetable_version_id: 701 };
  let versionEntries: Array<typeof versionEntry> = [versionEntry];
  let updatedVersionEntry: typeof versionEntry | null = null;
  let createdVersionEntry: typeof versionEntry | null = null;
  let createdVersionEntryPayload: Record<string, unknown> | null = null;
  let deletedVersionEntryID: number | null = null;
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
    if (path === "/school/timetable/publication-alerts" && method === "GET") {
      publicationAlertRequests += 1;
      await route.fulfill({ json: { alerts: [{
        id: 1901, school_id: 10, alert_type: "auto_publish_upcoming",
        title: "Upcoming timetable auto-publish",
        message: 'Timetable "Annual timetable" is scheduled to auto-publish on 21 Dec 2026.',
        alert_date: "2026-12-14", created_at: "2026-12-14T06:00:00Z",
      }] } });
      return;
    }
    if (path === "/school/timetable/publication-alerts/1901/acknowledge" && method === "POST") {
      alertAcknowledgementRequests += 1;
      await route.fulfill({ json: { message: "Timetable alert acknowledged" } });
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
      await route.fulfill({ json: { versions: createdPayload ? [{
        id: 701, school_id: 10, academic_year_id: 2026, scope_type: "school_default",
        section_id: null, day_scope_type: "all_week", weekday_mask: 127, priority: 0,
        name: String(createdPayload?.name ?? "Regular"), revision_number: 1, status: published ? "published" : "draft", legacy_compatibility: false,
        start_date: String(createdPayload?.start_date ?? "2026-04-01"), end_date: String(createdPayload?.end_date ?? "2027-03-31"),
        auto_publish: Boolean(createdPayload?.auto_publish), school_start_at: "08:30", school_end_at: "14:00", school_local_today: "2026-12-25",
        created_at: "2026-12-15T06:00:00Z", updated_at: "2026-12-16T06:00:00Z",
      }, {
        id: 702, school_id: 10, academic_year_id: 2026, scope_type: "school_default",
        section_id: null, day_scope_type: "all_week", weekday_mask: 127, priority: 0,
        name: "Independent blank draft", revision_number: 1, status: "draft", legacy_compatibility: false,
        start_date: "2027-01-01", end_date: "2027-01-31", auto_publish: false,
        created_at: "2026-12-17T06:00:00Z", updated_at: "2026-12-17T06:00:00Z",
      }] : [] } });
      return;
    }
    if (path === "/school/timetable/timing-sets" && method === "GET") {
      await route.fulfill({ json: { timing_sets: [{ id: 801, school_id: 10, academic_year_id: 2026, timetable_version_id: 701, name: "Regular timings", sort_order: 1, created_at: "2026-12-15T06:00:00Z" }] } });
      return;
    }
    if (path === "/school/timetable/versions/701/weekdays" && method === "PUT") {
      weekdayBatchAttempts += 1;
      if (weekdayBatchAttempts === 1) {
        await route.fulfill({ status: 503, json: { message: "Temporary weekday configuration failure." } });
        return;
      }
      const payload = request.postDataJSON() as { academic_year_id: number; weekdays: Array<{ iso_weekday: number; day_state: string; timing_set_id?: number | null }> };
      weekdayBatchPayload = payload;
      expect(payload.weekdays).toHaveLength(7);
      await route.fulfill({ json: { weekdays: payload.weekdays.map(day => ({ ...day, school_id: 10, academic_year_id: 2026, timetable_version_id: 701, updated_at: "2026-12-21T06:00:00Z" })) } });
      return;
    }
    if (path === "/school/timetable/version-weekdays" && method === "GET") {
      await route.fulfill({ json: { weekdays: [1,2,3,4,5,6,7].map(day => ({ iso_weekday: day, day_state: day <= 5 ? "working" : "non_working", timing_set_id: day <= 5 ? 801 : null })) } });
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
    if (path === "/school/timetable/versions/701/timing-sets/801/periods" && method === "POST") {
      const payload = request.postDataJSON() as Record<string, unknown>;
      const created = {
        id: 903, school_id: 10, academic_year_id: 2026, timing_set_id: 801,
        period_number: Number(payload.period_number), name: String(payload.name),
        starts_at: String(payload.starts_at), ends_at: String(payload.ends_at),
        is_break: Boolean(payload.is_break),
      };
      versionPeriods = [...versionPeriods, created];
      createdVersionPeriod = created;
      await route.fulfill({ status: 201, json: { period: created } });
      return;
    }
    if (path === "/school/timetable/versions/701/timing-sets/801/periods/901" && method === "PATCH") {
      const payload = request.postDataJSON() as Record<string, unknown>;
      const current = versionPeriods.find(period => period.id === 901) ?? periodOne;
      const updated = { ...current, period_number: Number(payload.period_number), name: String(payload.name), starts_at: String(payload.starts_at), ends_at: String(payload.ends_at), is_break: Boolean(payload.is_break) };
      versionPeriods = versionPeriods.map(period => period.id === 901 ? updated : period);
      updatedPeriod = updated;
      await route.fulfill({ json: { period: updated } });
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
      if (published) publishedReorderPayload = reorderPayload;
      const currentIndex = versionPeriods.findIndex(period => period.id === 901);
      const direction = String(reorderPayload.direction);
      const targetIndex = direction === "up" ? currentIndex - 1 : currentIndex + 1;
      if (currentIndex >= 0 && targetIndex >= 0 && targetIndex < versionPeriods.length) {
        const reordered = [...versionPeriods];
        [reordered[currentIndex], reordered[targetIndex]] = [reordered[targetIndex], reordered[currentIndex]];
        versionPeriods = reordered.map((period, index) => ({ ...period, period_number: index + 1 }));
      }
      await route.fulfill({ json: { periods: versionPeriods } });
      return;
    }
    if (path === "/school/timetable/versions/701/publication-schedules" && method === "GET") {
      await route.fulfill({ json: { schedules: scheduled ? [{
        id: 1001, school_id: 10, academic_year_id: 2026, timetable_version_id: 701,
        actor_principal_id: 41, effective_from: "2026-12-21", school_timezone: "Asia/Kolkata",
        reason: "Approved term timetable", status: scheduleCancelled ? "cancelled" : "scheduled", attempts: 0,
        created_at: "2026-12-16T06:00:00Z", updated_at: "2026-12-16T06:00:00Z",
      }] : [] } });
      return;
    }
    if (path === "/school/timetable/versions/701/publication-schedules" && method === "POST") {
      schedulePayload = request.postDataJSON() as Record<string, unknown>;
      scheduled = true;
      await route.fulfill({ status: 201, json: { schedule: {
        id: 1001, school_id: 10, academic_year_id: 2026, timetable_version_id: 701,
        actor_principal_id: 41, effective_from: "2026-12-21", school_timezone: "Asia/Kolkata",
        reason: "Approved term timetable", status: "scheduled", attempts: 0,
        created_at: "2026-12-16T06:00:00Z", updated_at: "2026-12-16T06:00:00Z",
      }, impact: { can_publish: true }, message: "Timetable auto-publication scheduled successfully" } });
      return;
    }
    if (path === "/school/timetable/version-entries" && method === "GET") {
      await route.fulfill({ json: { entries: versionEntries } });
      return;
    }
    if (path === "/school/timetable/versions/701/entries" && method === "POST") {
      const payload = request.postDataJSON() as Record<string, unknown>;
      const period = versionPeriods.find(item => item.id === Number(payload.period_id)) ?? periodOne;
      const created = { ...versionEntry, id: 502, section_id: Number(payload.section_id), teacher_subject_assignment_id: Number(payload.teacher_subject_assignment_id), period_id: Number(payload.period_id), period_number: period.period_number, period_name: period.name, starts_at: period.starts_at, ends_at: period.ends_at, day_of_week: Number(payload.day_of_week), room: String(payload.room ?? ""), has_substitution_history: false };
      versionEntries = [...versionEntries, created];
      createdVersionEntry = created;
      createdVersionEntryPayload = payload;
      await route.fulfill({ status: 201, json: { entry: created } });
      return;
    }
    if (path === "/school/timetable/versions/701/entries/501" && method === "PATCH") {
      const payload = request.postDataJSON();
      const current = versionEntries.find(entry => entry.id === 501) ?? versionEntry;
      const period = versionPeriods.find(item => item.id === Number(payload.period_id)) ?? periodOne;
      const updated = { ...current, section_id: Number(payload.section_id), teacher_subject_assignment_id: Number(payload.teacher_subject_assignment_id), period_id: Number(payload.period_id), period_number: period.period_number, period_name: period.name, starts_at: period.starts_at, ends_at: period.ends_at, day_of_week: Number(payload.day_of_week), room: payload.room as string | null };
      versionEntries = versionEntries.map(entry => entry.id === 501 ? updated : entry);
      updatedVersionEntry = updated;
      await route.fulfill({ json: { entry: updated } });
      return;
    }
    if (path === "/school/timetable/versions/701/entries/501" && method === "DELETE") {
      deletedVersionEntryID = 501;
      versionEntries = versionEntries.filter(entry => entry.id !== 501);
      await route.fulfill({ json: { message: "Timetable version entry deleted" } });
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
    if (path === "/school/timetable/versions/701" && method === "PATCH") {
      updatedPayload = request.postDataJSON() as Record<string, unknown>;
      if (published) publishedUpdatePayload = updatedPayload;
      const autoPublishEnabled = Boolean(updatedPayload.auto_publish);
      if (scheduled && !autoPublishEnabled) scheduleCancelled = true;
      await route.fulfill({ json: { version: {
        id: 701, school_id: 10, academic_year_id: 2026, scope_type: "school_default",
        section_id: null, day_scope_type: "all_week", weekday_mask: 127, priority: 0,
        name: String(updatedPayload.name ?? "Regular"), revision_number: 1, status: published ? "published" : "draft", legacy_compatibility: false,
        start_date: String(updatedPayload.start_date ?? "2026-04-01"),
        end_date: String(updatedPayload.end_date ?? "2027-03-30"),
        auto_publish: autoPublishEnabled, school_start_at: "08:30", school_end_at: "14:00", school_local_today: "2026-12-25",
        created_at: "2026-12-15T06:00:00Z", updated_at: "2026-12-20T06:00:00Z",
      } } });
      return;
    }
    if (path === "/school/timetable/versions" && method === "POST") {
      createVersionRequests += 1;
      createdPayload = request.postDataJSON() as Record<string, unknown>;
      await route.fulfill({ status: 201, json: { version: {
        id: 701, school_id: 10, academic_year_id: 2026, scope_type: "school_default",
        section_id: null, day_scope_type: "all_week", weekday_mask: 127, priority: 0,
        name: String(createdPayload.name ?? "Regular"), revision_number: 1, status: "draft", legacy_compatibility: false,
        start_date: String(createdPayload.start_date ?? "2026-04-01"), end_date: String(createdPayload.end_date ?? "2027-03-31"),
        auto_publish: Boolean(createdPayload.auto_publish), school_start_at: "08:30", school_end_at: "14:00", school_local_today: "2026-12-25",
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

  const alertsPanel = page.getByRole("region", { name: "Timetable updates" });
  await expect(alertsPanel).toContainText("Upcoming timetable auto-publish");
  await expect(alertsPanel).toContainText("Annual timetable");
  await expect(alertsPanel.getByRole("button", { name: "Dismiss" })).toHaveCount(0);

  await page.getByRole("button", { name: "Versions", exact: true }).click();
  await expect(alertsPanel).toContainText("Annual timetable");
  expect(publicationAlertRequests).toBeGreaterThanOrEqual(2);
  expect(alertAcknowledgementRequests).toBe(0);
  const workspace = page.locator(".timetable-version-page");
  await expect(workspace).toBeVisible();
  await expect(page.getByRole("button", { name: "Back to weekly timetable" })).toHaveCount(0);
  await expect(workspace).toContainText("No timetables have been created yet");
  await expect(workspace.locator(".timetable-version-list")).toBeVisible();
  await expect(workspace.locator(".timetable-version-list-item")).toHaveCount(0);
  await expect(workspace.getByRole("button", { name: "+ Create timetable" })).toBeVisible();
  await expect(workspace.getByRole("button", { name: "Create timetable", exact: true })).toHaveCount(0);
  await workspace.getByRole("button", { name: "+ Create timetable" }).click();
  const createDialog = page.getByRole("dialog", { name: "Create timetable" });
  await expect(createDialog).toBeVisible();
  const versionName = createDialog.getByLabel("Timetable name *");
  await createDialog.getByRole("button", { name: "Create timetable" }).click();
  await expect(versionName).toHaveAttribute("aria-invalid", "true");
  await expect(createDialog.getByRole("alert")).toHaveText("Enter a version name between 1 and 120 characters.");
  await versionName.fill("Regular");
  await expect(versionName).not.toHaveAttribute("aria-invalid", "true");
  await expect(createDialog.getByRole("button", { name: "Start Date", exact: true })).toBeVisible();
  await expect(createDialog.getByRole("button", { name: "End Date", exact: true })).toBeVisible();
  await chooseDate(createDialog, "Start Date", "2026-12-21");
  await chooseDate(createDialog, "End Date", "2027-03-31");

  const workingDays = createDialog.locator(".timetable-working-days");
  for (const day of ["Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"]) {
    await expect(workingDays.getByLabel(day)).toBeChecked();
  }
  await expect(workingDays.getByLabel("Sunday")).not.toBeChecked();
  await expect(workingDays).toContainText("Sunday is off by default.");
  await workingDays.getByLabel("Saturday").uncheck();

  await createDialog.getByRole("button", { name: "Create timetable" }).click();
  const retryDialog = page.getByRole("dialog", { name: "Edit timetable" });
  await expect(retryDialog.getByRole("alert")).toHaveText("Temporary weekday configuration failure.");
  await expect(retryDialog.getByRole("button", { name: "Save changes" })).toBeVisible();
  await retryDialog.getByRole("button", { name: "Save changes" }).click();
  await expect(retryDialog).toHaveCount(0);
  expect(createVersionRequests).toBe(1);
  expect(weekdayBatchAttempts).toBe(2);

  expect(weekdayBatchPayload?.weekdays).toHaveLength(7);
  expect(weekdayBatchPayload?.weekdays.filter(day => day.day_state === "working").map(day => day.iso_weekday)).toEqual([1, 2, 3, 4, 5]);
  expect(weekdayBatchPayload?.weekdays.find(day => day.iso_weekday === 6)).toMatchObject({ day_state: "non_working", timing_set_id: null });
  expect(weekdayBatchPayload?.weekdays.find(day => day.iso_weekday === 7)).toMatchObject({ day_state: "non_working", timing_set_id: null });

  await expect(workspace).toContainText("Regular Draft");
  await expect(workspace.locator(".timetable-version-list-item")).toHaveCount(1);
  const versionCards = workspace.locator(".timetable-version-list-item");
  const firstVersionTrigger = versionCards.nth(0).locator(".timetable-version-expand-toggle");
  await expect(firstVersionTrigger).toHaveAttribute("aria-expanded", "true");
  await expect(createDialog).toHaveCount(0);
  await expect(firstVersionTrigger).toHaveAttribute("aria-expanded", "true");
  await versionCards.nth(0).locator(".timetable-version-card-actions").getByRole("button", { name: "Edit settings" }).click();
  const editDialog = page.getByRole("dialog", { name: "Edit timetable" });
  await expect(editDialog).toBeVisible();
  await expect(editDialog.getByLabel("Timetable name *")).toHaveValue("Regular");
  const editWorkingDays = editDialog.locator(".timetable-working-days");
  for (const day of ["Monday", "Tuesday", "Wednesday", "Thursday", "Friday"]) await expect(editWorkingDays.getByLabel(day)).toBeChecked();
  await expect(editWorkingDays.getByLabel("Saturday")).not.toBeChecked();
  await expect(editWorkingDays.getByLabel("Sunday")).not.toBeChecked();
  await chooseDate(editDialog, "End Date", "2027-03-30");
  await editDialog.getByRole("button", { name: "Save changes" }).click();
  await expect(editDialog).toHaveCount(0);
  expect(updatedPayload).toMatchObject({
    academic_year_id: 2026, scope_type: "school_default", section_id: null,
    day_scope_type: "all_week", weekday_mask: 127, name: "Regular", end_date: "2027-03-30",
  });
    await expect(versionCards.nth(0).locator(".timetable-version-card-actions").getByRole("button", { name: "Edit settings" })).toBeVisible();
  await firstVersionTrigger.click();
  await expect(workspace.locator(".timetable-version-configuration")).toHaveCount(0);
  await expect(firstVersionTrigger).toHaveAttribute("aria-expanded", "false");
  await firstVersionTrigger.click();
  const versionConfiguration = workspace.locator(".timetable-version-configuration");
  await expect(versionConfiguration).toBeVisible();
  await expect(workspace.locator(".timetable-version-configuration")).toHaveCount(1);
  await expect(versionCards.nth(0).locator(".timetable-version-configuration")).toHaveCount(1);
  await expect(versionConfiguration.locator("xpath=..")).toHaveClass(/timetable-version-list-item/);
  await expect(versionConfiguration.locator("details.timetable-workspace-card")).toHaveCount(0);
  await expect(versionConfiguration.getByRole("heading", { name: "Basic Details" })).toHaveCount(0);
  await expect(versionConfiguration.getByText("School Days", { exact: true })).toBeVisible();
  await expect(versionConfiguration.getByRole("heading", { name: "Weekly Class Schedule" })).toBeVisible();
  await expect(versionConfiguration.getByText("Select an empty slot to schedule a class.", { exact: true })).toHaveCount(0);
  await expect(versionConfiguration.getByRole("button", { name: "Add period", exact: true })).toBeVisible();
  await expect(versionConfiguration.locator(".timetable-weekly-class-actions").getByRole("button", { name: "Add class", exact: true })).toBeVisible();
  await expect(workspace.locator(".timetable-version-weekday-table")).toHaveCount(0);
  await expect(workspace.getByText("Weekday calendar", { exact: true })).toHaveCount(0);
  const versionSectionFilter = versionConfiguration.getByRole("button", { name: "Class / section" });
  await expect(versionSectionFilter).toBeVisible();
  await expect(versionSectionFilter).toContainText("All sections");
  const weekGrid = workspace.locator(".timetable-version-week-grid");
  await expect(weekGrid).toBeVisible();
  await expect(weekGrid.locator("thead th")).toHaveText(["Period", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday"]);
  await expect(workspace.locator(".timetable-version-period-table")).toHaveCount(0);
  await expect(workspace.locator(".timetable-version-entry-list")).toHaveCount(0);
  await expect(weekGrid).toContainText("Mathematics");
  await expect(weekGrid).toContainText("teacher.one");
  const firstDayCell = weekGrid.locator("tbody tr").first().locator("td").first();
  await expect(firstDayCell).toContainText("Mathematics");
  await expect(firstDayCell).not.toContainText("Period 1");
  await expect(firstDayCell.locator(".timetable-version-grid-period-heading")).toHaveCount(0);
  await expect(firstDayCell.locator(".timetable-version-grid-time")).toHaveCount(0);
  await expect(firstDayCell.getByRole("button", { name: /Edit allocation Mathematics Monday Period 1/ })).toBeVisible();
  await expect(firstDayCell.getByRole("button", { name: "Add class" })).toHaveCount(0);
  await expect(firstDayCell.getByRole("button", { name: /Move .* (up|down)/ })).toHaveCount(0);
  const firstPeriodHeader = weekGrid.locator("tbody tr").first().locator("th");
  await expect(firstPeriodHeader.getByRole("button", { name: "Move Period 1 up" })).toBeVisible();
  await expect(firstPeriodHeader.getByRole("button", { name: "Move Period 1 down" })).toBeVisible();
  await expect(firstPeriodHeader.getByRole("button", { name: "Edit Period 1" })).toBeVisible();
  await expect(weekGrid.locator("tbody td button[aria-label^='Move ']")).toHaveCount(0);
  const emptyTuesdayCell = weekGrid.locator("tbody tr").first().locator("td").nth(1);
  await expect(emptyTuesdayCell.getByRole("button", { name: "Add class" })).toBeVisible();
  await expect(emptyTuesdayCell.locator(".timetable-version-grid-period-heading")).toHaveCount(0);
  await expect(emptyTuesdayCell.locator(".timetable-version-grid-time")).toHaveCount(0);
  await expect(emptyTuesdayCell.getByRole("button", { name: /Edit allocation|Remove allocation/ })).toHaveCount(0);

  await weekGrid.getByRole("button", { name: "Move Period 1 down" }).click();
  await expect(weekGrid.locator("tbody tr").first().locator("th")).toContainText("Period 2");
  await expect(weekGrid.locator("tbody tr").nth(1).locator("th")).toContainText("Period 1");
  await expect(weekGrid.locator("tbody tr").first().locator("td").first()).not.toContainText("Period 2");
  expect(reorderPayload).toEqual({ academic_year_id: 2026, direction: "down" });

  await weekGrid.getByRole("button", { name: "Remove Period 2" }).first().click();
  await expect(page.getByText(/Remove Period 2 from the selected draft version/)).toBeVisible();
  await page.getByRole("button", { name: "Remove period", exact: true }).last().click();
  await expect(weekGrid.locator("tbody tr")).toHaveCount(1);
  expect(deletedPeriodID).toBe(902);

  await workspace.getByRole("button", { name: "Add period", exact: true }).click();
  await page.getByRole("button", { name: "Add period", exact: true }).last().click();
  await expect(page.getByText("Enter a period name between 1 and 80 characters.")).toBeVisible();
  await expect(page.getByText("Choose a start time.")).toBeVisible();
  await expect(page.getByText("Choose an end time.")).toBeVisible();
  await page.getByRole("button", { name: "Cancel", exact: true }).last().click();

  await weekGrid.getByRole("button", { name: "Edit Period 1" }).first().click();
  const editPeriodSave = page.getByRole("button", { name: "Save changes", exact: true });
  await expect(editPeriodSave).toBeDisabled();
  await page.getByLabel("Period name *").fill("Period 1 revised");
  await expect(editPeriodSave).toBeEnabled();
  await editPeriodSave.click();
  await expect(page.getByRole("dialog", { name: /Edit period/ })).toHaveCount(0);
  await expect(weekGrid.locator("tbody tr").first().locator("th")).toContainText("Period 1 revised");
  expect(updatedPeriod).toMatchObject({ id: 901, period_number: 2, name: "Period 1 revised", starts_at: "09:00", ends_at: "09:40" });

  await workspace.getByRole("button", { name: "Add period", exact: true }).click();
  const addPeriodDialog = page.getByRole("dialog", { name: "Add period · Regular timings" });
  await addPeriodDialog.getByLabel("Number *").fill("3");
  await addPeriodDialog.getByLabel("Period name *").fill("Period 3");
  await addPeriodDialog.getByRole("button", { name: "Starts" }).click();
  const startsPicker = page.getByRole("dialog", { name: "Choose starts" });
  await startsPicker.getByRole("listbox", { name: "Hours" }).getByRole("option", { name: "10", exact: true }).click();
  await startsPicker.getByRole("listbox", { name: "Minutes" }).getByRole("option", { name: "20", exact: true }).click();
  await startsPicker.getByRole("button", { name: "Done" }).click();
  await addPeriodDialog.getByRole("button", { name: "Ends" }).click();
  const endsPicker = page.getByRole("dialog", { name: "Choose ends" });
  await endsPicker.getByRole("listbox", { name: "Hours" }).getByRole("option", { name: "11", exact: true }).click();
  await endsPicker.getByRole("listbox", { name: "Minutes" }).getByRole("option", { name: "00", exact: true }).click();
  await endsPicker.getByRole("button", { name: "Done" }).click();
  await addPeriodDialog.getByRole("button", { name: "Add period", exact: true }).click();
  await expect(addPeriodDialog).toHaveCount(0);
  await expect(weekGrid.locator("tbody tr")).toHaveCount(2);
  await expect(weekGrid.locator("tbody tr").nth(1).locator("th")).toContainText("Period 3");
  expect(createdVersionPeriod).toMatchObject({
    id: 903, academic_year_id: 2026, timing_set_id: 801,
    period_number: 3, name: "Period 3", starts_at: "10:20", ends_at: "11:00", is_break: false,
  });

  const tuesdayEmptyCell = weekGrid.locator("tbody tr").first().locator("td").nth(1);
  await tuesdayEmptyCell.getByRole("button", { name: "Add class" }).click();
  const addAllocationDialog = page.getByRole("dialog", { name: "Add timetable allocation" });
  await expect(addAllocationDialog).toBeVisible();
  await expect(addAllocationDialog.getByRole("button", { name: "Version entry weekday" })).toContainText("Tuesday");
  await addAllocationDialog.getByRole("button", { name: "Version entry section" }).click();
  await page.getByRole("option", { name: "Class 8 · A" }).click();
  await addAllocationDialog.getByRole("button", { name: "Version entry teacher and subject" }).click();
  await page.getByRole("option", { name: "Mathematics · teacher.one" }).click();
  await addAllocationDialog.getByRole("button", { name: "Version entry period" }).click();
  await page.getByRole("option", { name: /Period 1 revised/ }).click();
  await addAllocationDialog.getByLabel("Room (optional)").fill("Room 16");
  await addAllocationDialog.getByRole("button", { name: "Add allocation", exact: true }).click();
  await expect(addAllocationDialog).toHaveCount(0);
  await expect(tuesdayEmptyCell).toContainText("Mathematics");
  await expect(tuesdayEmptyCell).toContainText("Room 16");
  expect(createdVersionEntryPayload).toMatchObject({
    academic_year_id: 2026, section_id: 12, teacher_subject_assignment_id: 601,
    period_id: 901, day_of_week: 2, room: "Room 16",
  });
  expect(createdVersionEntry).toMatchObject({
    id: 502, section_id: 12, teacher_subject_assignment_id: 601,
    period_id: 901, day_of_week: 2, room: "Room 16",
    period_number: 2, period_name: "Period 1 revised",
  });

  await weekGrid.getByRole("button", { name: /Edit allocation Mathematics Monday Period 2/ }).click();
  const saveAllocation = page.getByRole("button", { name: "Save allocation", exact: true });
  await expect(saveAllocation).toBeDisabled();
  await page.getByLabel("Room (optional)").fill("Room 14");
  await expect(saveAllocation).toBeEnabled();
  await saveAllocation.click();
  await expect(page.getByRole("dialog", { name: "Edit timetable allocation" })).toHaveCount(0);
  await expect(weekGrid).toContainText("Room 14");
  expect(updatedVersionEntry).toMatchObject({ id: 501, room: "Room 14", period_id: 901, period_number: 2, period_name: "Period 1 revised", day_of_week: 1 });

  await weekGrid.getByRole("button", { name: /Remove allocation Mathematics Monday Period 2/ }).click();
  await expect(page.getByRole("dialog", { name: "Remove timetable allocation?" })).toBeVisible();
  await page.getByRole("button", { name: "Remove allocation", exact: true }).click();
  await expect(page.getByRole("dialog", { name: "Remove timetable allocation?" })).toHaveCount(0);
  const mondayCellAfterRemoval = weekGrid.locator("tbody tr").first().locator("td").first();
  await expect(mondayCellAfterRemoval).not.toContainText("Mathematics");
  await expect(mondayCellAfterRemoval.getByRole("button", { name: "Add class" })).toBeVisible();
  await expect(tuesdayEmptyCell).toContainText("Mathematics");
  expect(deletedVersionEntryID).toBe(501);
  expect(versionEntries).toHaveLength(1);
  expect(versionEntries[0].id).toBe(502);

  const saveAutoPublishSetting = async (enabled: boolean) => {
    await versionCards.nth(0).locator(".timetable-version-card-actions").getByRole("button", { name: "Edit settings" }).click();
    const basicDetails = page.getByRole("dialog", { name: "Edit timetable" });
    const autoPublish = basicDetails.getByRole("switch", { name: "Auto-publish on Start Date" });
    const currentValue = await autoPublish.isChecked();
    if (currentValue !== enabled) {
      if (enabled) await autoPublish.check({ force: true });
      else await autoPublish.uncheck({ force: true });
    }
    await expect(autoPublish).toBeChecked({ checked: enabled });
    await expect(basicDetails.getByRole("button", { name: "Save changes" })).toBeEnabled();
    await basicDetails.getByRole("button", { name: "Save changes" }).click();
    await expect(basicDetails).toHaveCount(0);
  };
  const setAutoPublish = async (enabled: boolean) => {
    await versionCards.nth(0).locator(".timetable-version-card-actions").getByRole("button", { name: "Edit settings" }).click();
    const basicDetails = page.getByRole("dialog", { name: "Edit timetable" });
    const autoPublish = basicDetails.getByRole("switch", { name: "Auto-publish on Start Date" });
    if (await autoPublish.isChecked() === enabled) {
      await autoPublish.setChecked(!enabled, { force: true });
      await expect(basicDetails.getByRole("button", { name: "Save changes" })).toBeEnabled();
      await basicDetails.getByRole("button", { name: "Save changes" }).click();
      await expect(basicDetails).toHaveCount(0);
      await saveAutoPublishSetting(enabled);
      return;
    }
    if (enabled) await autoPublish.check({ force: true });
    else await autoPublish.uncheck({ force: true });
    await expect(autoPublish).toBeChecked({ checked: enabled });
    await expect(basicDetails.getByRole("button", { name: "Save changes" })).toBeEnabled();
    await basicDetails.getByRole("button", { name: "Save changes" }).click();
    await expect(basicDetails).toHaveCount(0);
  };
  await setAutoPublish(true);
  await expect(workspace.getByRole("checkbox", { name: "Automatically publish this timetable on the selected date" })).toHaveCount(0);
  await expect(workspace.getByRole("button", { name: "Effective from" })).toHaveCount(0);
  await workspace.getByRole("button", { name: "Schedule auto-publish" }).click();
  await expect(page.getByRole("dialog", { name: "Publish timetable?" })).toHaveCount(0);
  await expect(workspace).toContainText("Timetable auto-publication scheduled successfully");
  await expect(workspace).toContainText("scheduled");
  await expect(workspace).toContainText("To cancel this schedule, turn Auto-publish OFF in Edit settings.");
  expect(schedulePayload).toEqual({ effective_from: "2026-12-21", reason: "Scheduled from SchoolDesk timetable management." });
  expect(published).toBe(false);

  await setAutoPublish(false);
  expect(scheduleCancelled).toBe(true);
  await expect(workspace).not.toContainText("AUTO-PUBLISH SCHEDULED");
  await expect(workspace).not.toContainText("To cancel this schedule, turn Auto-publish OFF in Edit settings.");
  await expect(workspace.getByRole("button", { name: "Schedule auto-publish" })).toHaveCount(0);
  await expect(workspace.getByRole("button", { name: "Publish Timetable" })).toBeVisible();
  await workspace.getByRole("button", { name: "Publish Timetable" }).click();
  const replacementDialog = page.getByRole("dialog", { name: "Publish timetable?" });
  await expect(replacementDialog).toBeVisible();
  await expect(replacementDialog).toContainText("Regular");
  await expect(replacementDialog).toContainText("Will become active from 2026-12-21");
  await replacementDialog.getByRole("button", { name: "Confirm publish" }).click();
  await expect(replacementDialog).toHaveCount(0);
  await expect(workspace).toContainText("PUBLISHED");
  await expect(workspace.getByRole("button", { name: "Confirm publish" })).toHaveCount(0);
  await expect(workspace.getByRole("button", { name: "Remove Period 1 revised" })).toBeVisible();
  await weekGrid.getByRole("button", { name: "Edit Period 1 revised" }).click();
  const publishedPeriodDialog = page.getByRole("dialog", { name: /Edit period/ });
  await expect(publishedPeriodDialog).toBeVisible();
  await publishedPeriodDialog.getByLabel("Period name *").fill("Period 1 published edit");
  await publishedPeriodDialog.getByRole("button", { name: "Save changes" }).click();
  await expect(publishedPeriodDialog).toHaveCount(0);
  await expect(weekGrid).toContainText("Period 1 published edit");
  expect(updatedPeriod).toMatchObject({ id: 901, name: "Period 1 published edit" });
  await weekGrid.getByRole("button", { name: "Move Period 1 published edit down" }).click();
  expect(publishedReorderPayload).toEqual({ academic_year_id: 2026, direction: "down" });
  await expect(weekGrid.locator("tbody tr").nth(1).locator("th")).toContainText("Period 1 published edit");

  const versionsBeforePublishedEdit = await workspace.locator(".timetable-version-list-item").count();
  await versionCards.nth(0).locator(".timetable-version-card-actions").getByRole("button", { name: "Edit settings" }).click();
  const publishedEditDialog = page.getByRole("dialog", { name: "Edit timetable" });
  await expect(publishedEditDialog).toBeVisible();
  await expect(publishedEditDialog.getByLabel("Apply changes from")).toContainText("25 Dec 2026");
  await publishedEditDialog.getByLabel("Timetable name *").fill("Regular Published Edit");
  await publishedEditDialog.getByRole("button", { name: "Save changes" }).click();
  await expect(publishedEditDialog).toHaveCount(0);
  expect(publishedUpdatePayload).toMatchObject({ name: "Regular Published Edit", effective_from: "2026-12-25" });
  expect(publishedUpdatePayload?.weekdays).toHaveLength(7);
  await expect(workspace).toContainText("PUBLISHED");
  await expect(workspace.locator(".timetable-version-list-item")).toHaveCount(versionsBeforePublishedEdit);
  expect(createVersionRequests).toBe(1);
  expect(publishPayload).toEqual({ effective_from: "2026-12-21", reason: "Published from SchoolDesk timetable management." });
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


test("Versions filters timetables by academic year and refresh keeps the selected year", async ({ page }) => {
  const requestedYears: string[] = [];
  await page.route("**/api/**", async route => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.replace(/^\/api/, "");
    const method = request.method();
    if (path === "/auth/refresh") return route.fulfill({ status: 401, json: { message: "No active session" } });
    if (path === "/auth/login" && method === "POST") return route.fulfill({ json: { access_token: "versions-year-filter-token", token_type: "Bearer", principal: { principal_id: 41, principal_type: "staff", status: "active", school_id: 10 } } });
    if (path === "/auth/me") return route.fulfill({ json: { principal_id: 41, principal_type: "staff", school_id: 10, username: "school-admin", school_timezone: "Asia/Kolkata", school_timezone_configured: true, permissions: ["academic_years.read", "classes.read", "teacher_assignments.read", "timetable.read", "timetable.manage"] } });
    if (path === "/school/academic-years" && method === "GET") return route.fulfill({ json: { academic_years: [
      { id: 2026, name: "2026–27", starts_on: "2026-04-01", ends_on: "2027-03-31", status: "active", is_current: true },
      { id: 2027, name: "2027–28", starts_on: "2027-04-01", ends_on: "2028-03-31", status: "planned", is_current: false },
    ] } });
    if (path === "/school/timetable/publication-alerts" && method === "GET") return route.fulfill({ json: { alerts: [] } });
    if (path === "/school/timetable/operational-week" && method === "GET") return route.fulfill({ json: { timetable: { week_start: "2026-12-21", periods: [], entries: [], has_published_timetable: false } } });
    if (path === "/school/sections" && method === "GET") return route.fulfill({ json: { sections: [] } });
    if (path === "/school/teacher-assignments" && method === "GET") return route.fulfill({ json: { assignments: [] } });
    if (path === "/school/timetable/versions" && method === "GET") {
      requestedYears.push(url.searchParams.get("academic_year_id") ?? "");
      return route.fulfill({ json: { versions: [] } });
    }
    return route.fulfill({ status: 404, json: { message: `No timetable fixture for ${method} ${path}.` } });
  });

  await page.goto("/");
  await page.getByLabel("Username").fill("school-admin");
  await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button", { name: /Continue/ }).click();
  await page.evaluate(() => { window.history.pushState({}, "", "/timetable"); window.dispatchEvent(new PopStateEvent("popstate")); });
  await expect(page.getByRole("heading", { level: 1, name: "Timetable" })).toBeVisible();
  await page.getByRole("button", { name: "Versions", exact: true }).click();
  const academicYear = page.getByRole("button", { name: "Versions academic year" });
  await expect(academicYear).toBeVisible();
  await expect(academicYear).toContainText("2026–27");
  await academicYear.click();
  await page.getByRole("option", { name: "2027–28" }).click();
  await expect.poll(() => requestedYears).toEqual(["2026", "2027"]);
  await expect(page.getByRole("button", { name: "Versions academic year" })).toContainText("2027–28");
  await page.getByRole("button", { name: "Refresh", exact: true }).click();
  await expect.poll(() => requestedYears).toEqual(["2026", "2027", "2027"]);
  await expect(page.getByRole("button", { name: "Versions academic year" })).toContainText("2027–28");
});
