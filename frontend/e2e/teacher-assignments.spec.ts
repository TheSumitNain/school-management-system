import { expect, test, type Locator } from "@playwright/test";

function getISTDateISO(value: Date = new Date()) {
  const parts = new Intl.DateTimeFormat("en-GB", {
    timeZone: "Asia/Kolkata",
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  }).formatToParts(value);
  const values = Object.fromEntries(parts.map(part => [part.type, part.value]));
  return `${values.year}-${values.month}-${values.day}`;
}

function formatAssignmentDate(isoDate: string) {
  const [year, month, day] = isoDate.split("-").map(Number);
  const monthNames = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];
  return `${String(day).padStart(2, "0")}-${monthNames[month - 1]}-${year}`;
}

async function chooseDate(dialog: Locator, label: string, isoDate: string) {
  const [year, month, day] = isoDate.split("-").map(Number);
  const trigger = dialog.getByRole("button", { name: label, exact: true });
  const calendar = dialog.getByRole("dialog", { name: `Choose ${label.toLowerCase()}` });
  if (!(await calendar.isVisible().catch(() => false))) await trigger.click();
  await calendar.getByRole("button", { name: "Choose year" }).click();
  await calendar.getByRole("button", { name: String(year), exact: true }).click();
  await calendar.getByRole("button", { name: "Choose month" }).click();
  const monthLabel = new Date(Date.UTC(year, month - 1, 1)).toLocaleDateString("en-US", { month: "short", timeZone: "UTC" });
  await calendar.getByRole("button", { name: monthLabel, exact: true }).click();
  await calendar.locator(".app-date-day").filter({ hasText: new RegExp(`^${day}$`) }).click();
}

async function openAssignmentRowMenu(row: Locator) {
  await row.locator(".assignment-row-menu > summary").click();
}

async function expectSelectTextAligned(trigger: Locator) {
  const text = trigger.locator(".app-select-value, .app-select-placeholder");
  const geometry = await trigger.evaluate((element, textSelector) => {
    const field = element.getBoundingClientRect();
    const value = element.querySelector(textSelector)?.getBoundingClientRect();
    if (!value) throw new Error("Select value text is missing.");
    return {
      verticalCenterOffset: Math.abs((field.top + field.height / 2) - (value.top + value.height / 2)),
      leftInset: value.left - field.left,
    };
  }, ".app-select-value, .app-select-placeholder");
  await expect(text).toBeVisible();
  expect(geometry.verticalCenterOffset).toBeLessThanOrEqual(2);
  expect(geometry.leftInset).toBeGreaterThanOrEqual(8);
  expect(geometry.leftInset).toBeLessThanOrEqual(16);
}

test("subject teacher assignment validates fields, maps server errors and preserves revoke history", async ({ page }) => {
  let assignments: Array<Record<string, unknown>> = [];
  let createCalls = 0;
  let deleteCalls = 0;
  let failCreate = true;
  let failDelete = true;
  let hasDependencies = false;
  await page.route("**/api/**", async route => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.replace(/^\/api/, "");
    const method = request.method();
    if (path === "/auth/refresh") { await route.fulfill({ status: 401, json: { message: "No active session" } }); return; }
    if (path === "/auth/login" && method === "POST") {
      await route.fulfill({ json: { access_token: "e2e-teacher-assignments-token", token_type: "Bearer", principal: { principal_id: 121, principal_type: "staff", status: "active", school_id: 10 } } }); return;
    }
    if (path === "/auth/me") {
      await route.fulfill({ json: { principal_id: 121, principal_type: "staff", school_id: 10, school_timezone: "Asia/Kolkata", school_timezone_configured: true, username: "e2e-teacher-assignments", permissions: ["academic_years.read","classes.read","subjects.read","teacher_assignments.read","teacher_assignments.manage","class_incharge_assignments.read","class_incharge_assignments.manage"] } }); return;
    }
    if (path === "/school/academic-years") { await route.fulfill({ json: { academic_years: [{ id: 7, name: "2026–2027", starts_on: "2026-04-01", ends_on: "2027-03-31", status: "active", is_current: false }] } }); return; }
    if (path === "/school/classes") { await route.fulfill({ json: { classes: [{ id: 8, name: "Class 4", is_active: true }] } }); return; }
    if (path === "/school/sections") { await route.fulfill({ json: { sections: [{ id: 19, academic_year_id: 7, class_id: 8, name: "A", is_active: true }] } }); return; }
    if (path === "/school/subjects") { await route.fulfill({ json: { subjects: [{ id: 21, name: "Mathematics", is_active: true }] } }); return; }
    if (path === "/school/eligible-teachers") { await route.fulfill({ json: { teachers: [{ principal_id: 31, username: "teacher.one" },{ principal_id: 32, username: "teacher.two" }] } }); return; }
    if (path === "/school/teacher-assignments/qualification-review" && method === "GET") {
      const teacherID = url.searchParams.get("teacher_principal_id");
      await route.fulfill({ json: { review: teacherID === "31" ? { has_specialization_data: true, has_exact_subject_match: false } : { has_specialization_data: true, has_exact_subject_match: true } } }); return;
    }
    if (path === "/school/teacher-assignments" && method === "GET") { await route.fulfill({ json: { assignments } }); return; }
    if (path === "/school/class-incharge-assignments") { await route.fulfill({ json: { assignments: [] } }); return; }
    if (path === "/school/teacher-assignments" && method === "POST") {
      createCalls += 1;
      const body = request.postDataJSON() as Record<string, unknown>;
      if (failCreate) { failCreate = false; await route.fulfill({ status: 409, json: { status: "error", message: "This teacher already has this subject assignment.", field_errors: { teacher_principal_id: "Choose a different teacher for this subject and section." } } }); return; }
      assignments = [{ id: 91, academic_year_id: 7, section_id: 19, section_name: "A", class_name: "Class 4", subject_id: 21, subject_name: "Mathematics", teacher_principal_id: Number(body.teacher_principal_id), teacher_username: body.teacher_principal_id === 32 ? "teacher.two" : "teacher.one", effective_from: body.effective_from, effective_to: body.effective_to ?? null, revoked_at: null }];
      await route.fulfill({ status: 201, json: { assignment: assignments[0] } }); return;
    }
    if (path === "/school/teacher-assignments/91/dependencies" && method === "GET") {
      await route.fulfill({ json: { preview: { assignment_id: 91, academic_year_id: 7, section_id: 19, subject_id: 21, teacher_principal_id: 32, effective_to: url.searchParams.get("effective_to"), dependencies: hasDependencies ? [{ id: 501, section_id: 19, section_name: "A", class_name: "Class 4", subject_id: 21, subject_name: "Mathematics", day_of_week: 1, period_id: 3, period_number: 1, period_name: "Period 1", starts_at: "09:00", ends_at: "09:45", dependency_kind: "legacy", requires_resolution: true, blocks_assignment_end: true }] : [] } } }); return;
    }
    if (path === "/school/teacher-assignments/91" && method === "DELETE") {
      deleteCalls += 1;
      if (failDelete) { failDelete = false; await route.fulfill({ status: 500, json: { status: "error", message: "Temporary revoke failure." } }); return; }
      assignments = assignments.map(item => ({ ...item, revoked_at: "2026-11-21T10:00:00Z" }));
      await route.fulfill({ json: { message: "Assignment revoked." } }); return;
    }
    await route.fulfill({ status: 404, json: { message: `Unmocked E2E API request: ${method} ${path}` } });
  });

  await page.goto("/");
  await page.getByLabel("Username").fill("e2e-teacher-assignments");
  await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button", { name: /Continue/ }).click();
  await page.getByRole("navigation", { name: "Main navigation" }).getByRole("button", { name: "Academics", exact: true }).click();
  await page.getByRole("tab", { name: "Teacher assignments" }).click();

  await page.getByRole("button", { name: "Assign subject teacher" }).click();
  const dialog = page.getByRole("dialog", { name: "Assign a subject teacher" });
  await dialog.getByRole("button", { name: "Assign subject" }).click();
  await expect(dialog.getByText("Select an academic year.")).toBeVisible();
  await expect(dialog.getByText("Select an effective start date.")).toBeVisible();
  await expect(dialog.getByText("Select a section.")).toBeVisible();
  await expect(dialog.getByText("Select a subject.")).toBeVisible();
  await expect(dialog.getByText("Select a teacher.")).toBeVisible();
  expect(createCalls).toBe(0);

  const subjectYearSelect = dialog.locator('button[aria-label="Subject assignment academic year"]');
  await expectSelectTextAligned(subjectYearSelect);
  await subjectYearSelect.click();
  await page.getByRole("option", { name: "2026–2027" }).click();
  await expectSelectTextAligned(subjectYearSelect);
  if (await subjectYearSelect.getAttribute("aria-expanded") === "true") await page.keyboard.press("Escape");
  const subjectSectionSelect = dialog.locator('button[aria-label="Subject assignment section"]');
  await subjectSectionSelect.click();
  await page.getByRole("option", { name: "Class 4 · A" }).click();
  if (await subjectSectionSelect.getAttribute("aria-expanded") === "true") await page.keyboard.press("Escape");
  const subjectSelect = dialog.getByRole("button", { name: "Subject", exact: true });
  await subjectSelect.click();
  await page.getByRole("option", { name: "Mathematics" }).click();
  if (await subjectSelect.getAttribute("aria-expanded") === "true") await page.keyboard.press("Escape");
  const subjectTeacherSelect = dialog.getByRole("combobox", { name: "Subject assignment teacher" });
  await expect(dialog.getByRole("option")).toHaveCount(0);
  await subjectTeacherSelect.fill("teacher.one");
  await expect(dialog.getByRole("option", { name: "teacher.one" })).toBeVisible();
  await expect(dialog.getByRole("option", { name: "teacher.two" })).toHaveCount(0);
  await dialog.getByRole("option", { name: "teacher.one" }).click();
  await expect(dialog.getByText(/No exact specialization match was found/)).toBeVisible();
  await chooseDate(dialog, "Effective From", "2026-04-10");
  await dialog.getByRole("button", { name: "Effective To", exact: true }).click();
  const subjectEndCalendar=dialog.getByRole("dialog",{name:"Choose effective to"});
  await subjectEndCalendar.getByRole("button",{name:"Choose year"}).click();
  await subjectEndCalendar.getByRole("button",{name:"2026",exact:true}).click();
  await subjectEndCalendar.getByRole("button",{name:"Choose month"}).click();
  await subjectEndCalendar.getByRole("button",{name:"Apr",exact:true}).click();
  await expect(subjectEndCalendar.locator(".app-date-day").filter({hasText:/^9$/})).toBeDisabled();
  await chooseDate(dialog,"Effective To","2026-04-10");
  await dialog.getByRole("button", { name: "Assign subject" }).click();

  await expect(dialog.getByText("Choose a different teacher for this subject and section.")).toBeVisible();
  await expect(page.locator(".app-toast-error").filter({ hasText: "This teacher already has this subject assignment." })).toBeVisible();
  expect(createCalls).toBe(1);

  await subjectTeacherSelect.fill("teacher.two");
  await expect(dialog.getByRole("option", { name: "teacher.two" })).toBeVisible();
  await expect(dialog.getByRole("option", { name: "teacher.one" })).toHaveCount(0);
  await dialog.getByRole("option", { name: "teacher.two" }).click();
  await expect(dialog.getByText(/No exact specialization match was found/)).not.toBeVisible();
  const todayIST = getISTDateISO();
  await chooseDate(dialog, "Effective From", todayIST);
  await dialog.getByRole("button", { name: "Effective To", exact: true }).click();
  await dialog.getByRole("dialog", { name: "Choose effective to" }).getByRole("button", { name: "Clear date" }).click();
  const subjectSubmit=dialog.getByRole("button", { name: "Assign subject" });
  await subjectSubmit.evaluate(element=>{
    element.dispatchEvent(new MouseEvent("click",{bubbles:true}));
    element.dispatchEvent(new MouseEvent("click",{bubbles:true}));
  });
  await expect(page.getByRole("status").filter({ hasText: "Teacher assigned to the subject and section." })).toBeVisible();
  await expect(dialog).not.toBeVisible();
  await expect(page.getByRole("cell", { name: "teacher.two" })).toBeVisible();
  expect(createCalls).toBe(2);

  await openAssignmentRowMenu(page.getByRole("row").filter({ hasText: "teacher.two" }));
  await page.getByRole("button", { name: "Revoke", exact: true }).click();
  const revokeDialog = page.getByRole("dialog", { name: "Revoke subject assignment?" });
  await revokeDialog.getByRole("button", { name: "Cancel" }).click();
  await expect(revokeDialog).not.toBeVisible();
  expect(deleteCalls).toBe(0);
  await expect(page.getByRole("cell", { name: "Active", exact: true })).toBeVisible();

  hasDependencies = true;
  await openAssignmentRowMenu(page.getByRole("row").filter({ hasText: "teacher.two" }));
  await page.getByRole("button", { name: "Revoke", exact: true }).click();
  const dependencyDialog = page.getByRole("dialog", { name: "Revoke subject assignment?" });
  await expect(dependencyDialog).toContainText("1 linked weekly timetable entry must be resolved first. Revoke is blocked.");
  await dependencyDialog.getByRole("button", { name: "Revoke assignment" }).click();
  await expect(dependencyDialog.getByText("Resolve those entries before ending the assignment. No changes were made.")).toBeVisible();
  expect(deleteCalls).toBe(0);
  await dependencyDialog.getByRole("button", { name: "Cancel" }).click();
  hasDependencies = false;

  await openAssignmentRowMenu(page.getByRole("row").filter({ hasText: "teacher.two" }));
  await page.getByRole("button", { name: "Revoke", exact: true }).click();
  const retryDialog = page.getByRole("dialog", { name: "Revoke subject assignment?" });
  await retryDialog.getByRole("button", { name: "Revoke assignment" }).click();
  await expect(retryDialog.getByText("Temporary revoke failure.")).toBeVisible();
  expect(deleteCalls).toBe(1);
  await retryDialog.getByRole("button", { name: "Revoke assignment" }).click();
  await expect(page.getByRole("status").filter({ hasText: "Subject assignment revoked. Its history has been retained." })).toBeVisible();
  await expect(page.getByRole("cell", { name: "Revoked", exact: true })).toBeVisible();
  await expect(page.getByRole("cell").filter({ hasText: `${formatAssignmentDate(todayIST)} – Revoked on 21 Nov 2026` })).toBeVisible();
  expect(deleteCalls).toBe(2);
});

test("failed assignment refresh clears stale rows and disables new assignment actions", async ({ page }) => {
  let failAssignments = false;
  await page.route("**/api/**", async route => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.replace(/^\/api/, "");
    const method = request.method();
    if (path === "/auth/refresh") { await route.fulfill({ status: 401, json: { message: "No active session" } }); return; }
    if (path === "/auth/login" && method === "POST") { await route.fulfill({ json: { access_token: "e2e-teacher-load-token", token_type: "Bearer", principal: { principal_id: 122, principal_type: "staff", status: "active", school_id: 10 } } }); return; }
    if (path === "/auth/me") { await route.fulfill({ json: { principal_id: 122, principal_type: "staff", school_id: 10, school_timezone: "Asia/Kolkata", school_timezone_configured: true, username: "e2e-teacher-load", permissions: ["academic_years.read","classes.read","subjects.read","teacher_assignments.read","teacher_assignments.manage","class_incharge_assignments.read"] } }); return; }
    if (path === "/school/academic-years") { await route.fulfill({ json: { academic_years: [{ id: 7, name: "2026–2027", starts_on: "2026-04-01", ends_on: "2027-03-31", status: "active", is_current: true }] } }); return; }
    if (path === "/school/classes") { await route.fulfill({ json: { classes: [{ id: 8, name: "Class 4", is_active: true }] } }); return; }
    if (path === "/school/sections") { await route.fulfill({ json: { sections: [{ id: 19, academic_year_id: 7, class_id: 8, name: "A", is_active: true }] } }); return; }
    if (path === "/school/subjects") { await route.fulfill({ json: { subjects: [{ id: 21, name: "Mathematics", is_active: true }] } }); return; }
    if (path === "/school/eligible-teachers") { await route.fulfill({ json: { teachers: [{ principal_id: 31, username: "teacher.one" }] } }); return; }
    if (path === "/school/teacher-assignments" && method === "GET") {
      if (failAssignments) { await route.fulfill({ status: 503, json: { message: "Assignment service temporarily unavailable." } }); return; }
      await route.fulfill({ json: { assignments: [{ id: 91, academic_year_id: 7, section_id: 19, section_name: "A", class_name: "Class 4", subject_id: 21, subject_name: "Mathematics", teacher_principal_id: 31, teacher_username: "teacher.one", effective_from: "2026-04-01", effective_to: null, revoked_at: null }] } }); return;
    }
    if (path === "/school/class-incharge-assignments" && method === "GET") {
      if (failAssignments) { await route.fulfill({ status: 503, json: { message: "Assignment service temporarily unavailable." } }); return; }
      await route.fulfill({ json: { assignments: [{ id: 51, academic_year_id: 7, section_id: 19, section_name: "A", class_name: "Class 4", teacher_principal_id: 41, teacher_username: "incharge.teacher", effective_from: "2026-04-01", effective_to: null, revoked_at: null }] } }); return;
    }
    await route.fulfill({ status: 404, json: { message: `Unmocked E2E API request: ${method} ${path}` } });
  });

  await page.goto("/");
  await page.getByLabel("Username").fill("e2e-teacher-load");
  await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button", { name: /Continue/ }).click();
  await page.getByRole("navigation", { name: "Main navigation" }).getByRole("button", { name: "Academics", exact: true }).click();
  await page.getByRole("tab", { name: "Teacher assignments" }).click();
  await expect(page.getByRole("cell", { name: "teacher.one" })).toBeVisible();
  await expect(page.getByRole("cell", { name: "incharge.teacher" })).toBeVisible();

  failAssignments = true;
  await page.locator(".teacher-assignments .assignment-heading-actions").getByRole("button", { name: "Refresh", exact: true }).click();
  await expect(page.getByRole("alert").filter({ hasText: "Assignment service temporarily unavailable." })).toBeVisible();
  await expect(page.getByRole("cell", { name: "teacher.one" })).not.toBeVisible();
  await expect(page.getByRole("cell", { name: "incharge.teacher" })).not.toBeVisible();
  await expect(page.getByRole("button", { name: "Assign subject teacher" })).toBeDisabled();
});


test("class in-charge assignment validates fields, recovers from server errors and revokes with history", async ({ page }) => {
  let incharges: Array<Record<string, unknown>> = [];
  let createCalls = 0;
  let deleteCalls = 0;
  let failCreate = true;
  let failDelete = true;
  await page.route("**/api/**", async route => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.replace(/^\/api/, "");
    const method = request.method();
    if (path === "/auth/refresh") { await route.fulfill({ status: 401, json: { message: "No active session" } }); return; }
    if (path === "/auth/login" && method === "POST") { await route.fulfill({ json: { access_token: "e2e-incharge-token", token_type: "Bearer", principal: { principal_id: 123, principal_type: "staff", status: "active", school_id: 10 } } }); return; }
    if (path === "/auth/me") { await route.fulfill({ json: { principal_id: 123, principal_type: "staff", school_id: 10, school_timezone: "Asia/Kolkata", school_timezone_configured: true, username: "e2e-incharge", permissions: ["academic_years.read","classes.read","class_incharge_assignments.read","class_incharge_assignments.manage"] } }); return; }
    if (path === "/school/academic-years") { await route.fulfill({ json: { academic_years: [{ id: 7, name: "2026–2027", starts_on: "2026-04-01", ends_on: "2027-03-31", status: "active", is_current: false }] } }); return; }
    if (path === "/school/classes") { await route.fulfill({ json: { classes: [{ id: 8, name: "Class 4", is_active: true }] } }); return; }
    if (path === "/school/sections") { await route.fulfill({ json: { sections: [{ id: 19, academic_year_id: 7, class_id: 8, name: "A", is_active: true }] } }); return; }
    if (path === "/school/eligible-teachers") { await route.fulfill({ json: { teachers: [{ principal_id: 31, username: "teacher.one" },{ principal_id: 32, username: "teacher.two" }] } }); return; }
    if (path === "/school/class-incharge-assignments" && method === "GET") { await route.fulfill({ json: { assignments: incharges } }); return; }
    if (path === "/school/class-incharge-assignments" && method === "POST") {
      createCalls += 1;
      const body = request.postDataJSON() as Record<string, unknown>;
      if (failCreate) { failCreate = false; await route.fulfill({ status: 409, json: { status: "error", message: "This section already has an active class in-charge.", field_errors: { teacher_principal_id: "Choose an eligible teacher for this section." } } }); return; }
      incharges = [{ id: 51, academic_year_id: 7, section_id: 19, section_name: "A", class_name: "Class 4", teacher_principal_id: Number(body.teacher_principal_id), teacher_username: body.teacher_principal_id === 32 ? "teacher.two" : "teacher.one", effective_from: "2026-04-01", effective_to: null, revoked_at: null }];
      await route.fulfill({ status: 201, json: { assignment: incharges[0] } }); return;
    }
    if (path === "/school/class-incharge-assignments/51" && method === "DELETE") {
      deleteCalls += 1;
      if (failDelete) {
        failDelete = false;
        await route.fulfill({ status: 500, json: { status: "error", message: "Temporary class in-charge revoke failure." } });
        return;
      }
      incharges = incharges.map(item => ({ ...item, revoked_at: "2026-11-21T10:00:00Z" }));
      await route.fulfill({ json: { message: "Class in-charge revoked." } }); return;
    }
    await route.fulfill({ status: 404, json: { message: `Unmocked E2E API request: ${method} ${path}` } });
  });

  await page.goto("/");
  await page.getByLabel("Username").fill("e2e-incharge");
  await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button", { name: /Continue/ }).click();
  await page.getByRole("navigation", { name: "Main navigation" }).getByRole("button", { name: "Academics", exact: true }).click();
  await page.getByRole("tab", { name: "Teacher assignments" }).click();
  await page.getByRole("button", { name: "Assign class in-charge" }).click();
  const dialog = page.getByRole("dialog", { name: "Assign class in-charge" });
  await dialog.getByRole("button", { name: "Assign in-charge" }).click();
  await expect(dialog.getByText("Select an academic year.")).toBeVisible();
  await expect(dialog.getByText("Select a section.")).toBeVisible();
  await expect(dialog.getByText("Select a teacher.")).toBeVisible();
  await expect(dialog.getByText("Select an effective start date.")).toBeVisible();
  expect(createCalls).toBe(0);

  const inchargeYearSelect = dialog.locator('button[aria-label="Class in-charge academic year"]');
  await inchargeYearSelect.click();
  await page.getByRole("option", { name: "2026–2027" }).click();
  if (await inchargeYearSelect.getAttribute("aria-expanded") === "true") await page.keyboard.press("Escape");
  const inchargeSectionSelect = dialog.locator('button[aria-label="Class in-charge section"]');
  await inchargeSectionSelect.click();
  await page.getByRole("option", { name: "Class 4 · A" }).click();
  if (await inchargeSectionSelect.getAttribute("aria-expanded") === "true") await page.keyboard.press("Escape");
  const inchargeTeacherSelect = dialog.getByRole("combobox", { name: "Class in-charge teacher" });
  await expect(dialog.getByRole("option")).toHaveCount(0);
  await inchargeTeacherSelect.fill("teacher.one");
  await expect(dialog.getByRole("option", { name: "teacher.one" })).toBeVisible();
  await expect(dialog.getByRole("option", { name: "teacher.two" })).toHaveCount(0);
  await dialog.getByRole("option", { name: "teacher.one" }).click();
  await chooseDate(dialog, "Class in-charge Effective From", "2026-04-10");
  await dialog.getByRole("button", { name: "Class in-charge Effective To", exact: true }).click();
  const inchargeEndCalendar=dialog.getByRole("dialog",{name:"Choose class in-charge effective to"});
  await inchargeEndCalendar.getByRole("button",{name:"Choose year"}).click();
  await inchargeEndCalendar.getByRole("button",{name:"2026",exact:true}).click();
  await inchargeEndCalendar.getByRole("button",{name:"Choose month"}).click();
  await inchargeEndCalendar.getByRole("button",{name:"Apr",exact:true}).click();
  await expect(inchargeEndCalendar.locator(".app-date-day").filter({hasText:/^9$/})).toBeDisabled();
  await chooseDate(dialog,"Class in-charge Effective To","2026-04-10");
  await dialog.getByRole("button", { name: "Assign in-charge" }).click();
  await expect(dialog.getByText("Choose an eligible teacher for this section.")).toBeVisible();
  expect(createCalls).toBe(1);

  // Reopen the autocomplete after the rejected submit blurred the field.
  await inchargeTeacherSelect.click();
  await inchargeTeacherSelect.fill("teacher.two");
  await expect(dialog.getByRole("option", { name: "teacher.two" })).toBeVisible();
  await expect(dialog.getByRole("option", { name: "teacher.one" })).toHaveCount(0);
  await dialog.getByRole("option", { name: "teacher.two" }).click();
  if (await inchargeTeacherSelect.getAttribute("aria-expanded") === "true") await page.keyboard.press("Escape");
  await chooseDate(dialog, "Class in-charge Effective From", "2026-04-01");
  const inchargeSubmit=dialog.getByRole("button", { name: "Assign in-charge" });
  await inchargeSubmit.evaluate(element=>{
    element.dispatchEvent(new MouseEvent("click",{bubbles:true}));
    element.dispatchEvent(new MouseEvent("click",{bubbles:true}));
  });
  await expect(page.getByRole("status").filter({ hasText: "Class in-charge assigned successfully." })).toBeVisible();
  await expect(dialog).not.toBeVisible();
  await expect(page.getByRole("cell", { name: "teacher.two" })).toBeVisible();
  expect(createCalls).toBe(2);

  await openAssignmentRowMenu(page.getByRole("row").filter({ hasText: "teacher.two" }));
  await page.getByRole("button", { name: "Revoke", exact: true }).click();
  const revokeDialog = page.getByRole("dialog", { name: "Revoke class in-charge?" });
  await revokeDialog.getByRole("button", { name: "Revoke assignment" }).click();
  await expect(revokeDialog.getByText("Temporary class in-charge revoke failure.")).toBeVisible();
  expect(deleteCalls).toBe(1);
  await revokeDialog.getByRole("button", { name: "Revoke assignment" }).click();
  await expect(page.getByRole("status").filter({ hasText: "Class in-charge assignment revoked. Its history has been retained." })).toBeVisible();
  await expect(page.getByRole("cell", { name: "Revoked", exact: true })).toBeVisible();
  await expect(page.getByRole("cell").filter({ hasText: `01-Apr-2026 – Revoked on 21 Nov 2026` })).toBeVisible();
  expect(deleteCalls).toBe(2);
});


test("ends subject teacher and class in-charge assignments with retained effective dates", async ({ page }) => {
  const subject = { id: 91, academic_year_id: 7, section_id: 19, section_name: "A", class_name: "Class 4", subject_id: 21, subject_name: "Mathematics", teacher_principal_id: 31, teacher_username: "teacher.one", effective_from: "2026-04-01", effective_to: null, revoked_at: null };
  const incharge = { id: 51, academic_year_id: 7, section_id: 19, section_name: "A", class_name: "Class 4", teacher_principal_id: 32, teacher_username: "teacher.two", effective_from: "2026-04-01", effective_to: null, revoked_at: null };
  let subjectRow = { ...subject };
  let inchargeRow = { ...incharge };
  let subjectEndCalls = 0;
  let inchargeEndCalls = 0;
  let candidatePageCalls = 0;
  const candidateSubjectFilters: Array<string | null> = [];
  const previewEndDates: string[] = [];
  await page.route("**/api/**", async route => {
    const request=route.request(); const url=new URL(request.url()); const path=url.pathname.replace(/^\/api/,""); const method=request.method();
    if(path==="/auth/refresh"){await route.fulfill({status:401,json:{message:"No active session"}});return;}
    if(path==="/auth/login"&&method==="POST"){await route.fulfill({json:{access_token:"e2e-end-token",token_type:"Bearer",principal:{principal_id:124,principal_type:"staff",status:"active",school_id:10}}});return;}
    if(path==="/auth/me"){await route.fulfill({json:{principal_id:124,principal_type:"staff",school_id:10,school_timezone:"Asia/Kolkata",school_timezone_configured:true,username:"e2e-end",permissions:["academic_years.read","classes.read","subjects.read","teacher_assignments.read","teacher_assignments.manage","timetable.manage","class_incharge_assignments.read","class_incharge_assignments.manage"]}});return;}
    if(path==="/school/academic-years"){await route.fulfill({json:{academic_years:[{id:7,name:"2026–2027",starts_on:"2026-04-01",ends_on:"2027-03-31",status:"active",is_current:true}]}});return;}
    if(path==="/school/classes"){await route.fulfill({json:{classes:[{id:8,name:"Class 4",is_active:true}]}});return;}
    if(path==="/school/sections"){await route.fulfill({json:{sections:[{id:19,academic_year_id:7,class_id:8,name:"A",is_active:true}]}});return;}
    if(path==="/school/subjects"){await route.fulfill({json:{subjects:[{id:21,name:"Mathematics",is_active:true}]}});return;}
    if(path==="/school/eligible-teachers"){await route.fulfill({json:{teachers:[{principal_id:31,username:"teacher.one"},{principal_id:32,username:"teacher.two"}]}});return;}
    if(path==="/school/teacher-assignments"&&method==="GET"){
      if(url.searchParams.get("limit")==="100"){
        candidatePageCalls++;
        candidateSubjectFilters.push(url.searchParams.get("subject_id"));
      }
      await route.fulfill({json:{assignments:[subjectRow,{...subject,id:92,teacher_principal_id:32,teacher_username:"teacher.two",effective_to:null}]}});return;
    }
    if(path==="/school/class-incharge-assignments"&&method==="GET"){await route.fulfill({json:{assignments:[inchargeRow]}});return;}
    if(path==="/school/teacher-assignments/91/dependencies"){previewEndDates.push(url.searchParams.get("effective_to")??"");await route.fulfill({json:{preview:{assignment_id:91,effective_to:url.searchParams.get("effective_to"),academic_year_id:7,section_id:19,subject_id:21,teacher_principal_id:31,dependencies:[{id:701,section_id:19,section_name:"A",class_name:"Class 4",subject_id:21,subject_name:"Mathematics",day_of_week:1,period_id:1,period_number:1,period_name:"Period 1",starts_at:"09:00",ends_at:"09:40",has_substitution_history:true,blocking_substitution_count:0,dependency_kind:"legacy",requires_resolution:true,blocks_assignment_end:true},{id:702,section_id:19,section_name:"A",class_name:"Class 4",subject_id:21,subject_name:"Mathematics",day_of_week:3,period_id:1,period_number:1,period_name:"Period 1",starts_at:"09:00",ends_at:"09:40",has_substitution_history:false,blocking_substitution_count:0,dependency_kind:"legacy",requires_resolution:true,blocks_assignment_end:true}]}}});return;}
    if(path==="/school/teacher-assignments/92/dependencies"){await route.fulfill({json:{preview:{assignment_id:92,effective_to:url.searchParams.get("effective_to"),academic_year_id:7,section_id:19,subject_id:21,teacher_principal_id:32,dependencies:[]}}});return;}
    if(path==="/school/teacher-assignments/91/end"&&method==="POST"){subjectEndCalls++;const body=request.postDataJSON() as {effective_to:string;resolutions:Array<{timetable_entry_id:number;replacement_assignment_id?:number;remove?:boolean}>};expect(body.resolutions).toEqual([{timetable_entry_id:701,replacement_assignment_id:92},{timetable_entry_id:702,remove:true}]);subjectRow={...subjectRow,effective_to:body.effective_to};await route.fulfill({json:{message:"Teacher assignment ended",result:{assignment_id:91,effective_to:body.effective_to,replaced_entries:1,removed_entries:1}}});return;}
    if(path==="/school/class-incharge-assignments/51/end"&&method==="POST"){inchargeEndCalls++;const body=request.postDataJSON() as {effective_to:string};inchargeRow={...inchargeRow,effective_to:body.effective_to};await route.fulfill({json:{message:"Class in-charge assignment ended",effective_to:body.effective_to}});return;}
    await route.fulfill({status:404,json:{message:`Unmocked E2E API request: ${method} ${path}`}});
  });
  await page.goto("/");
  await page.getByLabel("Username").fill("e2e-end"); await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button",{name:/Continue/}).click(); await page.locator(".nav-item[data-tooltip='Academics']").click();
  await page.getByRole("tab",{name:"Teacher assignments"}).click();
  const subjectRows = page.locator(".assignment-panel").first().getByRole("row");
  await openAssignmentRowMenu(subjectRows.filter({ hasText: "teacher.one" }));
  await page.getByRole("button",{name:"End assignment"}).click();
  const subjectDialog=page.getByRole("dialog",{name:"End assignment"});
  const endTodayIST=getISTDateISO();
  await expect.poll(() => previewEndDates.length).toBe(1);
  const tomorrowDate = new Date(endTodayIST + "T00:00:00Z");
  tomorrowDate.setUTCDate(tomorrowDate.getUTCDate() + 1);
  const tomorrowIST = tomorrowDate.toISOString().slice(0,10);
  await chooseDate(subjectDialog, "Assignment Effective To", tomorrowIST);
  await expect.poll(() => previewEndDates.length).toBe(2);
  expect(previewEndDates[1]).toBe(tomorrowIST);
  await chooseDate(subjectDialog, "Assignment Effective To", endTodayIST);
  await expect.poll(() => previewEndDates.length).toBe(3);
  expect(previewEndDates[2]).toBe(endTodayIST);
  await subjectDialog.getByLabel("Resolve timetable entry 701").click();
  await expect(page.getByRole("option",{name:"Remove this weekly timetable entry"})).toHaveCount(0);
  await page.keyboard.press("Escape");
  await subjectDialog.getByLabel("Resolve timetable entry 702").click();
  await expect(page.getByRole("option",{name:"Remove this weekly timetable entry"})).toBeVisible();
  await page.keyboard.press("Escape");
  const removeResolution=subjectDialog.getByLabel("Resolve timetable entry 702");
  await removeResolution.click();
  await page.getByRole("option",{name:"Remove this weekly timetable entry"}).click();
  const subjectEndButton = subjectDialog.getByRole("button",{name:"End assignment"});
  await subjectEndButton.evaluate(element => {
    element.dispatchEvent(new MouseEvent("click", { bubbles: true }));
    element.dispatchEvent(new MouseEvent("click", { bubbles: true }));
  });
  await expect(subjectDialog).not.toBeVisible();
  await expect(page.getByRole("cell",{name: new RegExp(`${formatAssignmentDate("2026-04-01")} – ${formatAssignmentDate(endTodayIST)}`)})).toBeVisible();
  expect(subjectEndCalls).toBe(1);
  expect(candidatePageCalls).toBeGreaterThan(0);
  expect(candidateSubjectFilters.every(subjectID => subjectID === "21")).toBe(true);
  const candidateCallsBeforeNoDependencyEnd = candidatePageCalls;
  await openAssignmentRowMenu(subjectRows.filter({ hasText: "teacher.two" }));
  await page.getByRole("button",{name:"End assignment"}).click();
  const noDependencyDialog=page.getByRole("dialog",{name:"End assignment"});
  await expect(noDependencyDialog.getByText("No linked weekly timetable entries. Assignment history will be retained.")).toBeVisible();
  expect(candidatePageCalls).toBe(candidateCallsBeforeNoDependencyEnd);
  await noDependencyDialog.getByRole("button",{name:"Cancel"}).click();
  const inchargeRows = page.locator(".assignment-panel").nth(1).getByRole("row");
  const inchargeTeacherRow = inchargeRows.filter({ hasText: "teacher.two" });
  await openAssignmentRowMenu(inchargeTeacherRow);
  const inchargeActionMenu = inchargeTeacherRow.locator(".assignment-row-menu-popover");
  await expect(inchargeActionMenu).toBeVisible();
  await inchargeActionMenu.getByRole("button",{name:"End assignment",exact:true}).click();
  const inchargeDialog=page.getByRole("dialog",{name:"End assignment"});
  await chooseDate(inchargeDialog, "Assignment Effective To", "2026-12-21");
  await inchargeDialog.getByRole("button",{name:"End assignment"}).click();
  await expect(inchargeDialog).not.toBeVisible();
  await expect(inchargeTeacherRow.getByRole("cell",{name: new RegExp(`${formatAssignmentDate("2026-04-01")} – ${formatAssignmentDate("2026-12-21")}`)})).toBeVisible();
  expect(inchargeEndCalls).toBe(1);
});


test("replaces permanent class in-charge in one request and retains previous history", async ({ page }) => {
  const original = { id: 61, academic_year_id: 7, section_id: 19, section_name: "A", class_name: "Class 4", teacher_principal_id: 32, teacher_username: "teacher.two", effective_from: "2026-04-01", effective_to: null, revoked_at: null };
  let rows = [{ ...original }];
  let replacementCalls = 0;
  let failReplacement = true;
  let expectedStart = "";
  await page.route("**/api/**", async route => {
    const request=route.request(); const url=new URL(request.url()); const path=url.pathname.replace(/^\/api/,""); const method=request.method();
    if(path==="/auth/refresh"){await route.fulfill({status:401,json:{message:"No active session"}});return;}
    if(path==="/auth/login"&&method==="POST"){await route.fulfill({json:{access_token:"e2e-replace-token",token_type:"Bearer",principal:{principal_id:124,principal_type:"staff",status:"active",school_id:10}}});return;}
    if(path==="/auth/me"){await route.fulfill({json:{principal_id:124,principal_type:"staff",school_id:10,school_timezone:"Asia/Kolkata",school_timezone_configured:true,username:"e2e-replace",permissions:["academic_years.read","classes.read","class_incharge_assignments.read","class_incharge_assignments.manage"]}});return;}
    if(path==="/school/academic-years"){await route.fulfill({json:{academic_years:[{id:7,name:"2026–2027",starts_on:"2026-04-01",ends_on:"2027-03-31",status:"active",is_current:true}]}});return;}
    if(path==="/school/classes"){await route.fulfill({json:{classes:[{id:8,name:"Class 4",is_active:true}]}});return;}
    if(path==="/school/sections"){await route.fulfill({json:{sections:[{id:19,academic_year_id:7,class_id:8,name:"A",is_active:true}]}});return;}
    if(path==="/school/eligible-teachers"){await route.fulfill({json:{teachers:[{principal_id:31,username:"teacher.one"},{principal_id:32,username:"teacher.two"}]}});return;}
    if(path==="/school/class-incharge-assignments"&&method==="GET"){await route.fulfill({json:{assignments:rows}});return;}
    if(path==="/school/class-incharge-assignments/61/replace"&&method==="POST"){
      replacementCalls++;const body=request.postDataJSON() as {teacher_principal_id:number;effective_from:string};
      expectedStart=body.effective_from;expect(body.teacher_principal_id).toBe(31);
      if(failReplacement){failReplacement=false;await route.fulfill({status:500,json:{status:"error",message:"Temporary class in-charge replacement failure."}});return;}
      const previousEnd=new Date(expectedStart+"T00:00:00Z");previousEnd.setUTCDate(previousEnd.getUTCDate()-1);
      rows=[{...original,effective_to:previousEnd.toISOString().slice(0,10)},{...original,id:62,teacher_principal_id:31,teacher_username:"teacher.one",effective_from:expectedStart}];
      await route.fulfill({status:201,json:{message:"Class in-charge replacement saved",assignment:rows[1]}});return;
    }
    await route.fulfill({status:404,json:{message:`Unmocked E2E API request: ${method} ${path}`}});
  });
  await page.goto("/");
  await page.getByLabel("Username").fill("e2e-replace"); await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button",{name:/Continue/}).click(); await page.getByRole("navigation",{name:"Main navigation"}).getByRole("button",{name:"Academics",exact:true}).click();
  await page.getByRole("tab",{name:"Teacher assignments"}).click();
  // This test user only has class in-charge permissions, so that is the first and only panel.
  const inchargeRow = page.locator(".assignment-panel").first().getByRole("row").filter({ hasText: "teacher.two" });
  await expect(inchargeRow).toBeVisible();
  await expect(inchargeRow.locator(".assignment-row-menu > summary")).toBeVisible();
  await openAssignmentRowMenu(inchargeRow);
  await page.getByRole("button",{name:"Replace"}).click();
  const dialog=page.getByRole("dialog",{name:"Replace class in-charge"});
  await dialog.getByLabel("Successor class in-charge teacher").click();
  await page.getByRole("option",{name:"teacher.one"}).click();
  const start=getISTDateISO();
  const yesterdayDate=new Date(start+"T00:00:00Z");yesterdayDate.setUTCDate(yesterdayDate.getUTCDate()-1);
  await dialog.getByLabel("Successor Effective From").click();
  const yesterdayCell=dialog.locator(".app-date-day").filter({hasText:new RegExp("^"+yesterdayDate.getUTCDate()+"$")});
  await expect(yesterdayCell).toBeDisabled();
  const effectiveStart=start>"2026-04-02"?start:"2026-04-02";
  await chooseDate(dialog, "Successor Effective From", effectiveStart);
  const confirmReplacement=dialog.getByRole("button",{name:"Confirm replacement"});
  await confirmReplacement.evaluate(element=>{
    element.dispatchEvent(new MouseEvent("click",{bubbles:true}));
    element.dispatchEvent(new MouseEvent("click",{bubbles:true}));
  });
  await expect(dialog.getByText("Temporary class in-charge replacement failure.")).toBeVisible();
  expect(replacementCalls).toBe(1);
  await expect(inchargeRow.getByRole("cell",{name:"teacher.two"})).toBeVisible();
  await expect(inchargeRow.getByRole("cell",{name:"01-Apr-2026 – Ongoing",exact:true})).toBeVisible();
  await dialog.getByRole("button",{name:"Confirm replacement"}).click();
  await expect(dialog).toBeHidden();
  expect(replacementCalls).toBe(2);
  const previousEnd=new Date(effectiveStart+"T00:00:00Z");previousEnd.setUTCDate(previousEnd.getUTCDate()-1);
  const previousEndLabel=formatAssignmentDate(previousEnd.toISOString().slice(0,10));
  await expect(page.getByRole("cell",{name:`01-Apr-2026 – ${previousEndLabel}`,exact:true})).toBeVisible();
  await expect(page.getByRole("cell",{name:`${formatAssignmentDate(effectiveStart)} – Ongoing`,exact:true})).toBeVisible();
});


test("scheduled class in-charge exposes cancellation wording and retains future lifecycle actions", async ({ page }) => {
  const tomorrowIST = new Date(getISTDateISO() + "T00:00:00Z");
  tomorrowIST.setUTCDate(tomorrowIST.getUTCDate() + 1);
  const scheduled = { id: 71, academic_year_id: 7, section_id: 19, section_name: "A", class_name: "Class 4", teacher_principal_id: 32, teacher_username: "teacher.two", effective_from: tomorrowIST.toISOString().slice(0, 10), effective_to: null, revoked_at: null as string | null };
  let row = { ...scheduled };
  let revokeCalls = 0;
  await page.route("**/api/**", async route => {
    const request=route.request(); const url=new URL(request.url()); const path=url.pathname.replace(/^\/api/,""); const method=request.method();
    if(path==="/auth/refresh"){await route.fulfill({status:401,json:{message:"No active session"}});return;}
    if(path==="/auth/login"&&method==="POST"){await route.fulfill({json:{access_token:"e2e-scheduled-token",token_type:"Bearer",principal:{principal_id:124,principal_type:"staff",status:"active",school_id:10}}});return;}
    if(path==="/auth/me"){await route.fulfill({json:{principal_id:124,principal_type:"staff",school_id:10,school_timezone:"Asia/Kolkata",school_timezone_configured:true,username:"e2e-scheduled",permissions:["academic_years.read","classes.read","class_incharge_assignments.read","class_incharge_assignments.manage"]}});return;}
    if(path==="/school/academic-years"){await route.fulfill({json:{academic_years:[{id:7,name:"2026–2027",starts_on:"2026-04-01",ends_on:"2027-03-31",status:"active",is_current:true}]}});return;}
    if(path==="/school/classes"){await route.fulfill({json:{classes:[{id:8,name:"Class 4",is_active:true}]}});return;}
    if(path==="/school/sections"){await route.fulfill({json:{sections:[{id:19,academic_year_id:7,class_id:8,name:"A",is_active:true}]}});return;}
    if(path==="/school/eligible-teachers"){await route.fulfill({json:{teachers:[{principal_id:31,username:"teacher.one"},{principal_id:32,username:"teacher.two"}]}});return;}
    if(path==="/school/class-incharge-assignments"&&method==="GET"){await route.fulfill({json:{assignments:[row]}});return;}
    if(path==="/school/class-incharge-assignments/71"&&method==="DELETE"){revokeCalls++;row={...row,revoked_at:new Date().toISOString()};await route.fulfill({json:{message:"Class in-charge assignment revoked."}});return;}
    await route.fulfill({status:404,json:{message:`Unmocked E2E API request: ${method} ${path}`}});
  });
  await page.goto("/");
  await page.getByLabel("Username").fill("e2e-scheduled"); await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button",{name:/Continue/}).click(); await page.getByRole("button",{name:"Academics"}).click();
  await page.getByRole("tab",{name:"Teacher assignments"}).click();
  await expect(page.getByRole("cell",{name:"Scheduled",exact:true})).toBeVisible();
  const scheduledRow = page.getByRole("row").filter({ hasText: "teacher.two" });
  await expect(scheduledRow.locator(".assignment-row-menu > summary")).toBeVisible();
  await openAssignmentRowMenu(scheduledRow);
  await expect(scheduledRow.getByRole("button",{name:"Replace"})).toBeVisible();
  await expect(scheduledRow.getByRole("button",{name:"End assignment"})).toBeVisible();
  await expect(scheduledRow.getByRole("button",{name:"Cancel scheduled assignment"})).toBeVisible();
  await expect(scheduledRow.getByRole("button",{name:"Revoke",exact:true})).toHaveCount(0);
  await scheduledRow.getByRole("button",{name:"Cancel scheduled assignment"}).click();
  const dialog=page.getByRole("dialog",{name:"Cancel scheduled class in-charge?"});
  await expect(dialog.getByText(/will never become effective/)).toBeVisible();
  await expect(dialog.getByRole("button",{name:"Cancel scheduled assignment"})).toBeVisible();
  await expect(dialog.getByRole("button",{name:"Revoke assignment"})).toHaveCount(0);
  await dialog.getByRole("button",{name:"Cancel scheduled assignment"}).click();
  await expect(page.getByRole("status").filter({hasText:"Class in-charge assignment revoked. Its history has been retained."})).toBeVisible();
  await expect(page.getByRole("cell",{name:"Revoked",exact:true})).toBeVisible();
  expect(revokeCalls).toBe(1);
});

test("requires timetable management permission before resolving linked entries", async ({ page }) => {
  const assignment = { id: 95, academic_year_id: 7, section_id: 19, section_name: "A", class_name: "Class 4", subject_id: 21, subject_name: "Mathematics", teacher_principal_id: 31, teacher_username: "teacher.one", effective_from: "2026-04-01", effective_to: null, revoked_at: null };
  let endCalls = 0;
  let previewCalls = 0;
  let candidatePageCalls = 0;
  await page.route("**/api/**", async route => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.replace(/^\/api/, "");
    const method = request.method();
    if (path === "/auth/refresh") { await route.fulfill({ status: 401, json: { message: "No active session" } }); return; }
    if (path === "/auth/login" && method === "POST") {
      await route.fulfill({ json: { access_token: "e2e-no-timetable-manage-token", token_type: "Bearer", principal: { principal_id: 125, principal_type: "staff", status: "active", school_id: 10 } } }); return;
    }
    if (path === "/auth/me") {
      await route.fulfill({ json: { principal_id: 125, principal_type: "staff", school_id: 10, school_timezone: "Asia/Kolkata", school_timezone_configured: true, username: "e2e-no-timetable-manage", permissions: ["academic_years.read", "classes.read", "subjects.read", "teacher_assignments.read", "teacher_assignments.manage"] } }); return;
    }
    if (path === "/school/academic-years") { await route.fulfill({ json: { academic_years: [{ id: 7, name: "2026–2027", starts_on: "2026-04-01", ends_on: "2027-03-31", status: "active", is_current: true }] } }); return; }
    if (path === "/school/classes") { await route.fulfill({ json: { classes: [{ id: 8, name: "Class 4", is_active: true }] } }); return; }
    if (path === "/school/sections") { await route.fulfill({ json: { sections: [{ id: 19, academic_year_id: 7, class_id: 8, name: "A", is_active: true }] } }); return; }
    if (path === "/school/subjects") { await route.fulfill({ json: { subjects: [{ id: 21, name: "Mathematics", is_active: true }] } }); return; }
    if (path === "/school/eligible-teachers") { await route.fulfill({ json: { teachers: [{ principal_id: 31, username: "teacher.one" }] } }); return; }
    if (path === "/school/teacher-assignments" && method === "GET") { if (url.searchParams.get("limit") === "100") candidatePageCalls += 1; await route.fulfill({ json: { assignments: [assignment] } }); return; }
    if (path === "/school/class-incharge-assignments") { await route.fulfill({ json: { assignments: [] } }); return; }
    if (path === "/school/teacher-assignments/95/dependencies" && method === "GET") {
      previewCalls += 1;
      await route.fulfill({ json: { preview: { assignment_id: 95, academic_year_id: 7, section_id: 19, subject_id: 21, teacher_principal_id: 31, effective_to: url.searchParams.get("effective_to"), dependencies: [{ id: 951, section_id: 19, section_name: "A", class_name: "Class 4", subject_id: 21, subject_name: "Mathematics", day_of_week: 1, period_id: 3, period_number: 1, period_name: "Period 1", starts_at: "09:00", ends_at: "09:45", dependency_kind: "legacy", requires_resolution: true, blocks_assignment_end: true }] } } }); return;
    }
    if (path === "/school/teacher-assignments/95/end" && method === "POST") {
      endCalls += 1;
      await route.fulfill({ json: { message: "Teacher assignment ended" } }); return;
    }
    await route.fulfill({ status: 404, json: { message: `Unmocked E2E API request: ${method} ${path}` } });
  });

  await page.goto("/");
  await page.getByLabel("Username").fill("e2e-no-timetable-manage");
  await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button", { name: /Continue/ }).click();
  await page.getByRole("navigation", { name: "Main navigation" }).getByRole("button", { name: "Academics", exact: true }).click();
  await page.getByRole("tab", { name: "Teacher assignments" }).click();

  const assignmentRow = page.getByRole("row").filter({ hasText: "teacher.one" });
  await openAssignmentRowMenu(assignmentRow);
  await page.getByRole("button", { name: "End assignment" }).click();
  const dialog = page.getByRole("dialog", { name: "End assignment" });
  await expect(dialog.getByText("Timetable management permission is required to resolve legacy entries.")).toBeVisible();
  await expect(dialog.getByRole("button", { name: "End assignment" })).toBeDisabled();
  expect(previewCalls).toBe(1);
  expect(candidatePageCalls).toBe(0);
  expect(endCalls).toBe(0);
});

test("read-only assignment users cannot see lifecycle actions or request dependency previews", async ({ page }) => {
  const assignment = { id: 96, academic_year_id: 7, section_id: 19, section_name: "A", class_name: "Class 4", subject_id: 21, subject_name: "Mathematics", teacher_principal_id: 31, teacher_username: "teacher.one", effective_from: "2026-04-01", effective_to: null, revoked_at: null };
  let previewCalls = 0;
  let endCalls = 0;
  let revokeCalls = 0;
  let eligibleTeacherCalls = 0;
  let classCalls = 0;
  let sectionCalls = 0;
  let subjectCalls = 0;
  await page.route("**/api/**", async route => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.replace(/^\/api/, "");
    const method = request.method();
    if (path === "/auth/refresh") { await route.fulfill({ status: 401, json: { message: "No active session" } }); return; }
    if (path === "/auth/login" && method === "POST") {
      await route.fulfill({ json: { access_token: "e2e-read-only-assignment-token", token_type: "Bearer", principal: { principal_id: 126, principal_type: "staff", status: "active", school_id: 10 } } }); return;
    }
    if (path === "/auth/me") {
      await route.fulfill({ json: { principal_id: 126, principal_type: "staff", school_id: 10, school_timezone: "Asia/Kolkata", school_timezone_configured: true, username: "e2e-read-only-assignment", permissions: ["academic_years.read", "classes.read", "subjects.read", "teacher_assignments.read", "class_incharge_assignments.read"] } }); return;
    }
    if (path === "/school/academic-years") { await route.fulfill({ json: { academic_years: [{ id: 7, name: "2026–2027", starts_on: "2026-04-01", ends_on: "2027-03-31", status: "active", is_current: true }] } }); return; }
    if (path === "/school/classes") { classCalls += 1; await route.fulfill({ json: { classes: [{ id: 8, name: "Class 4", is_active: true }] } }); return; }
    if (path === "/school/sections") { sectionCalls += 1; await route.fulfill({ json: { sections: [{ id: 19, academic_year_id: 7, class_id: 8, name: "A", is_active: true }] } }); return; }
    if (path === "/school/subjects") { subjectCalls += 1; await route.fulfill({ json: { subjects: [{ id: 21, name: "Mathematics", is_active: true }] } }); return; }
    if (path === "/school/eligible-teachers" && method === "GET") { eligibleTeacherCalls += 1; await route.fulfill({ json: { teachers: [] } }); return; }
    if (path === "/school/teacher-assignments" && method === "GET") { await route.fulfill({ json: { assignments: [assignment] } }); return; }
    if (path === "/school/class-incharge-assignments" && method === "GET") { await route.fulfill({ json: { assignments: [] } }); return; }
    if (path === "/school/teacher-assignments/96/dependencies" && method === "GET") { previewCalls += 1; await route.fulfill({ json: { preview: { assignment_id: 96, effective_to: url.searchParams.get("effective_to"), dependencies: [] } } }); return; }
    if (path === "/school/teacher-assignments/96/end" && method === "POST") { endCalls += 1; await route.fulfill({ json: {} }); return; }
    if (path === "/school/teacher-assignments/96/revoke" && method === "POST") { revokeCalls += 1; await route.fulfill({ json: {} }); return; }
    await route.fulfill({ status: 404, json: { message: `Unmocked E2E API request: ${method} ${path}` } });
  });

  await page.goto("/");
  await page.getByLabel("Username").fill("e2e-read-only-assignment");
  await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button", { name: /Continue/ }).click();
  await page.getByRole("navigation", { name: "Main navigation" }).getByRole("button", { name: "Academics", exact: true }).first().click();
  await page.getByRole("tab", { name: "Teacher assignments" }).click();
  await expect(page.getByRole("cell", { name: "teacher.one" })).toBeVisible();
  // Wait for any dashboard metrics requests to finish before measuring this page.
  await page.waitForLoadState("networkidle");
  classCalls = 0;
  sectionCalls = 0;
  subjectCalls = 0;
  await expect(page.getByRole("button", { name: "Assign subject teacher" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "End assignment" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Revoke", exact: true })).toHaveCount(0);
  expect(previewCalls).toBe(0);
  expect(endCalls).toBe(0);
  expect(revokeCalls).toBe(0);
  expect(eligibleTeacherCalls).toBe(0);
  expect(classCalls).toBe(0);
  expect(sectionCalls).toBe(0);
  expect(subjectCalls).toBe(0);
});


test("academic year filter resets both assignment lists to the first server page", async ({ page }) => {
  const subjectRequests: Array<{ year: string | null; offset: string | null }> = [];
  const inchargeRequests: Array<{ year: string | null; offset: string | null }> = [];
  const subjectRow = (offset: number) => ({
    id: 900 + offset, academic_year_id: 7, section_id: 19, section_name: "A", class_name: "Class 4",
    subject_id: 21, subject_name: "Mathematics", teacher_principal_id: 31 + offset,
    teacher_username: `subject.teacher.${offset}`, effective_from: "2026-04-01", effective_to: null, revoked_at: null,
  });
  const inchargeRow = (offset: number) => ({
    id: 800 + offset, academic_year_id: 7, section_id: 19, section_name: "A", class_name: "Class 4",
    teacher_principal_id: 41 + offset, teacher_username: `incharge.teacher.${offset}`,
    effective_from: "2026-04-01", effective_to: null, revoked_at: null,
  });

  await page.route("**/api/**", async route => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.replace(/^\/api/, "");
    const method = request.method();
    if (path === "/auth/refresh") { await route.fulfill({ status: 401, json: { message: "No active session" } }); return; }
    if (path === "/auth/login" && method === "POST") { await route.fulfill({ json: { access_token: "e2e-assignment-pagination-token", token_type: "Bearer", principal: { principal_id: 124, principal_type: "staff", status: "active", school_id: 10 } } }); return; }
    if (path === "/auth/me") { await route.fulfill({ json: { principal_id: 124, principal_type: "staff", school_id: 10, school_timezone: "Asia/Kolkata", school_timezone_configured: true, username: "e2e-assignment-pagination", permissions: ["academic_years.read","teacher_assignments.read","class_incharge_assignments.read"] } }); return; }
    if (path === "/school/academic-years") {
      await route.fulfill({ json: { academic_years: [
        { id: 7, name: "2026–2027", starts_on: "2026-04-01", ends_on: "2027-03-31", status: "active", is_current: true },
        { id: 8, name: "2027–2028", starts_on: "2027-04-01", ends_on: "2028-03-31", status: "active", is_current: false },
      ] } }); return;
    }
    if (path === "/school/teacher-assignments" && method === "GET") {
      const year = url.searchParams.get("academic_year_id");
      const offset = url.searchParams.get("offset");
      subjectRequests.push({ year, offset });
      await route.fulfill({ json: { assignments: [subjectRow(Number(offset ?? 0))], pagination: { limit: 50, offset: Number(offset ?? 0), total: 100 } } }); return;
    }
    if (path === "/school/class-incharge-assignments" && method === "GET") {
      const year = url.searchParams.get("academic_year_id");
      const offset = url.searchParams.get("offset");
      inchargeRequests.push({ year, offset });
      await route.fulfill({ json: { assignments: [inchargeRow(Number(offset ?? 0))], pagination: { limit: 50, offset: Number(offset ?? 0), total: 100 } } }); return;
    }
    await route.fulfill({ status: 404, json: { message: `Unmocked E2E API request: ${method} ${path}` } });
  });

  await page.goto("/");
  await page.getByLabel("Username").fill("e2e-assignment-pagination");
  await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button", { name: /Continue/ }).click();
  await page.getByRole("navigation", { name: "Main navigation" }).getByRole("button", { name: "Academics", exact: true }).click();
  await page.getByRole("tab", { name: "Teacher assignments" }).click();

  const panels = page.locator(".assignment-panel");
  const subjectPanel = panels.nth(0);
  const inchargePanel = panels.nth(1);
  await expect(subjectPanel.getByText("Showing 1–50 of 100 records")).toBeVisible();
  await expect(inchargePanel.getByText("Showing 1–50 of 100 records")).toBeVisible();

  await subjectPanel.getByRole("button", { name: "Next" }).click();
  await inchargePanel.getByRole("button", { name: "Next" }).click();
  await expect(subjectPanel.getByText("Showing 51–100 of 100 records")).toBeVisible();
  await expect(inchargePanel.getByText("Showing 51–100 of 100 records")).toBeVisible();

  const yearFilter = page.locator('button[aria-label="Filter assignments by academic year"]');
  await yearFilter.click();
  await page.getByRole("option", { name: "2027–2028" }).click();

  await expect(subjectPanel.getByText("Showing 1–50 of 100 records")).toBeVisible();
  await expect(inchargePanel.getByText("Showing 1–50 of 100 records")).toBeVisible();
  await expect.poll(() => subjectRequests.some(item => item.year === "8" && item.offset === "0")).toBe(true);
  await expect.poll(() => inchargeRequests.some(item => item.year === "8" && item.offset === "0")).toBe(true);
  expect(subjectRequests.some(item => item.year === "8" && item.offset === "50")).toBe(false);
  expect(inchargeRequests.some(item => item.year === "8" && item.offset === "50")).toBe(false);
});


test("a delayed end preview cannot overwrite a newer revoke preview", async ({ page }) => {
  const first = { id: 101, academic_year_id: 7, section_id: 19, section_name: "A", class_name: "Class 4", subject_id: 21, subject_name: "Mathematics", teacher_principal_id: 31, teacher_username: "teacher.one", effective_from: "2026-04-01", effective_to: null, revoked_at: null };
  const second = { ...first, id: 102, teacher_principal_id: 32, teacher_username: "teacher.two" };
  let firstPreviewCalls = 0;
  let secondPreviewCalls = 0;

  await page.route("**/api/**", async route => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.replace(/^\/api/, "");
    const method = request.method();
    if (path === "/auth/refresh") { await route.fulfill({ status: 401, json: { message: "No active session" } }); return; }
    if (path === "/auth/login" && method === "POST") {
      await route.fulfill({ json: { access_token: "e2e-preview-race-token", token_type: "Bearer", principal: { principal_id: 126, principal_type: "staff", status: "active", school_id: 10 } } }); return;
    }
    if (path === "/auth/me") {
      await route.fulfill({ json: { principal_id: 126, principal_type: "staff", school_id: 10, school_timezone: "Asia/Kolkata", school_timezone_configured: true, username: "e2e-preview-race", permissions: ["academic_years.read", "classes.read", "subjects.read", "teacher_assignments.read", "teacher_assignments.manage"] } }); return;
    }
    if (path === "/school/academic-years") { await route.fulfill({ json: { academic_years: [{ id: 7, name: "2026–2027", starts_on: "2026-04-01", ends_on: "2027-03-31", status: "active", is_current: true }] } }); return; }
    if (path === "/school/classes") { await route.fulfill({ json: { classes: [{ id: 8, name: "Class 4", is_active: true }] } }); return; }
    if (path === "/school/sections") { await route.fulfill({ json: { sections: [{ id: 19, academic_year_id: 7, class_id: 8, name: "A", is_active: true }] } }); return; }
    if (path === "/school/subjects") { await route.fulfill({ json: { subjects: [{ id: 21, name: "Mathematics", is_active: true }] } }); return; }
    if (path === "/school/eligible-teachers") { await route.fulfill({ json: { teachers: [{ principal_id: 31, username: "teacher.one" }, { principal_id: 32, username: "teacher.two" }] } }); return; }
    if (path === "/school/teacher-assignments" && method === "GET") { await route.fulfill({ json: { assignments: [first, second] } }); return; }
    if (path === "/school/class-incharge-assignments") { await route.fulfill({ json: { assignments: [] } }); return; }
    if (path === "/school/teacher-assignments/101/dependencies" && method === "GET") {
      firstPreviewCalls += 1;
      await new Promise(resolve => setTimeout(resolve, 700));
      try {
        await route.fulfill({ json: { preview: { assignment_id: 101, effective_to: url.searchParams.get("effective_to"), academic_year_id: 7, section_id: 19, subject_id: 21, teacher_principal_id: 31, dependencies: [] } } });
      } catch { /* The browser may already have cancelled this stale request. */ }
      return;
    }
    if (path === "/school/teacher-assignments/102/dependencies" && method === "GET") {
      secondPreviewCalls += 1;
      await route.fulfill({ json: { preview: { assignment_id: 102, effective_to: url.searchParams.get("effective_to"), academic_year_id: 7, section_id: 19, subject_id: 21, teacher_principal_id: 32, dependencies: [{ id: 902, section_id: 19, section_name: "A", class_name: "Class 4", subject_id: 21, subject_name: "Mathematics", day_of_week: 3, period_id: 2, period_number: 2, period_name: "Period 2", starts_at: "09:45", ends_at: "10:30", dependency_kind: "legacy", requires_resolution: true, blocks_assignment_end: true }] } } }); return;
    }
    await route.fulfill({ status: 404, json: { message: `Unmocked E2E API request: ${method} ${path}` } });
  });

  await page.goto("/");
  await page.getByLabel("Username").fill("e2e-preview-race");
  await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button", { name: /Continue/ }).click();
  await page.getByRole("navigation", { name: "Main navigation" }).getByRole("button", { name: "Academics", exact: true }).click();
  await page.getByRole("tab", { name: "Teacher assignments" }).click();

  const subjectRows = page.locator(".assignment-panel").first().getByRole("row");
  await openAssignmentRowMenu(subjectRows.filter({ hasText: "teacher.one" }));
  await page.getByRole("button", { name: "End assignment", exact: true }).click();
  await expect.poll(() => firstPreviewCalls).toBe(1);
  // The end dialog is modal, so close it before starting a newer lifecycle
  // action. Its delayed preview may still resolve, but must not replace the
  // subsequent revoke preview or reopen stale end state.
  const endDialog = page.getByRole("dialog", { name: "End assignment" });
  await endDialog.getByRole("button", { name: "Cancel" }).click();

  await openAssignmentRowMenu(subjectRows.filter({ hasText: "teacher.two" }));
  await page.getByRole("button", { name: "Revoke", exact: true }).click();

  const dialog = page.getByRole("dialog", { name: "Revoke subject assignment?" });
  await expect(dialog.getByText(/Revoke teacher\.two’s subject assignment/)).toBeVisible();
  await expect(dialog.getByText("Day 3 · Period 2 · A · Mathematics")).toBeVisible();
  expect(secondPreviewCalls).toBe(1);

  await page.waitForTimeout(800);
  await expect(dialog.getByText(/Revoke teacher\.two’s subject assignment/)).toBeVisible();
  await expect(dialog.getByText("Day 3 · Period 2 · A · Mathematics")).toBeVisible();
  await expect(dialog.getByText(/Revoke teacher\.one’s subject assignment/)).toHaveCount(0);
});

test("scheduled subject assignment uses cancellation wording and retains history", async ({ page }) => {
  const tomorrowIST = new Date(getISTDateISO() + "T00:00:00Z");
  tomorrowIST.setUTCDate(tomorrowIST.getUTCDate() + 1);
  const scheduled = { id: 111, academic_year_id: 7, section_id: 19, section_name: "A", class_name: "Class 4", subject_id: 21, subject_name: "Mathematics", teacher_principal_id: 31, teacher_username: "teacher.one", effective_from: tomorrowIST.toISOString().slice(0, 10), effective_to: null, revoked_at: null };
  let row = { ...scheduled };
  let revokeCalls = 0;

  await page.route("**/api/**", async route => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.replace(/^\/api/, "");
    const method = request.method();
    if (path === "/auth/refresh") { await route.fulfill({ status: 401, json: { message: "No active session" } }); return; }
    if (path === "/auth/login" && method === "POST") {
      await route.fulfill({ json: { access_token: "e2e-scheduled-subject-token", token_type: "Bearer", principal: { principal_id: 127, principal_type: "staff", status: "active", school_id: 10 } } }); return;
    }
    if (path === "/auth/me") {
      await route.fulfill({ json: { principal_id: 127, principal_type: "staff", school_id: 10, school_timezone: "Asia/Kolkata", school_timezone_configured: true, username: "e2e-scheduled-subject", permissions: ["academic_years.read", "classes.read", "subjects.read", "teacher_assignments.read", "teacher_assignments.manage"] } }); return;
    }
    if (path === "/school/academic-years") { await route.fulfill({ json: { academic_years: [{ id: 7, name: "2026–2027", starts_on: "2026-04-01", ends_on: "2027-03-31", status: "active", is_current: true }] } }); return; }
    if (path === "/school/classes") { await route.fulfill({ json: { classes: [{ id: 8, name: "Class 4", is_active: true }] } }); return; }
    if (path === "/school/sections") { await route.fulfill({ json: { sections: [{ id: 19, academic_year_id: 7, class_id: 8, name: "A", is_active: true }] } }); return; }
    if (path === "/school/subjects") { await route.fulfill({ json: { subjects: [{ id: 21, name: "Mathematics", is_active: true }] } }); return; }
    if (path === "/school/eligible-teachers") { await route.fulfill({ json: { teachers: [{ principal_id: 31, username: "teacher.one" }] } }); return; }
    if (path === "/school/teacher-assignments" && method === "GET") {
      await route.fulfill({ json: { assignments: [row], pagination: { limit: 50, offset: 0, total: 1 } } }); return;
    }
    if (path === "/school/teacher-assignments/111/dependencies" && method === "GET") {
      await route.fulfill({ json: { preview: { assignment_id: 111, effective_to: url.searchParams.get("effective_to"), academic_year_id: 7, section_id: 19, subject_id: 21, teacher_principal_id: 31, dependencies: [] } } }); return;
    }
    if (path === "/school/teacher-assignments/111" && method === "DELETE") {
      revokeCalls += 1;
      row = { ...row, revoked_at: new Date().toISOString() };
      await route.fulfill({ json: { message: "Assignment revoked." } }); return;
    }
    await route.fulfill({ status: 404, json: { message: `Unmocked E2E API request: ${method} ${path}` } });
  });

  await page.goto("/");
  await page.getByLabel("Username").fill("e2e-scheduled-subject");
  await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button", { name: /Continue/ }).click();
  await page.getByRole("navigation", { name: "Main navigation" }).getByRole("button", { name: "Academics", exact: true }).click();
  await page.getByRole("tab", { name: "Teacher assignments" }).click();

  const scheduledRow = page.getByRole("row").filter({ hasText: "teacher.one" });
  await expect(scheduledRow.getByRole("cell", { name: "Scheduled", exact: true })).toBeVisible();
  await openAssignmentRowMenu(scheduledRow);
  await page.getByRole("button", { name: "Cancel scheduled assignment", exact: true }).click();

  const dialog = page.getByRole("dialog", { name: "Cancel scheduled subject assignment?" });
  await expect(dialog).toContainText("Cancel teacher.one’s subject assignment");
  await expect(dialog).toContainText("will never become effective");
  await expect(dialog.getByRole("button", { name: "Cancel scheduled assignment", exact: true })).toBeVisible();
  expect(revokeCalls).toBe(0);

  await dialog.getByRole("button", { name: "Cancel scheduled assignment", exact: true }).click();
  await expect(page.getByRole("status").filter({ hasText: "Subject assignment revoked. Its history has been retained." })).toBeVisible();
  await expect(page.getByRole("cell", { name: "Revoked", exact: true })).toBeVisible();
  expect(revokeCalls).toBe(1);
});

test("subject revoke can be retried after a dependency preview failure", async ({ page }) => {
  let previewCalls = 0;
  let revokeCalls = 0;
  let row = {
    id: 118, academic_year_id: 7, section_id: 19, section_name: "A", class_name: "Class 4",
    subject_id: 21, subject_name: "Mathematics", teacher_principal_id: 31,
    teacher_username: "teacher.retry", effective_from: "2026-04-01", effective_to: null, revoked_at: null,
  };

  await page.route("**/api/**", async route => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.replace(/^\/api/, "");
    const method = request.method();
    if (path === "/auth/refresh") { await route.fulfill({ status: 401, json: { message: "No active session" } }); return; }
    if (path === "/auth/login" && method === "POST") {
      await route.fulfill({ json: { access_token: "e2e-revoke-retry-token", token_type: "Bearer", principal: { principal_id: 128, principal_type: "staff", status: "active", school_id: 10 } } }); return;
    }
    if (path === "/auth/me") {
      await route.fulfill({ json: { principal_id: 128, principal_type: "staff", school_id: 10, school_timezone: "Asia/Kolkata", school_timezone_configured: true, username: "e2e-revoke-retry", permissions: ["academic_years.read", "classes.read", "subjects.read", "teacher_assignments.read", "teacher_assignments.manage"] } }); return;
    }
    if (path === "/school/academic-years") { await route.fulfill({ json: { academic_years: [{ id: 7, name: "2026–2027", starts_on: "2026-04-01", ends_on: "2027-03-31", status: "active", is_current: true }] } }); return; }
    if (path === "/school/classes") { await route.fulfill({ json: { classes: [{ id: 8, name: "Class 4", is_active: true }] } }); return; }
    if (path === "/school/sections") { await route.fulfill({ json: { sections: [{ id: 19, academic_year_id: 7, class_id: 8, name: "A", is_active: true }] } }); return; }
    if (path === "/school/subjects") { await route.fulfill({ json: { subjects: [{ id: 21, name: "Mathematics", is_active: true }] } }); return; }
    if (path === "/school/eligible-teachers") { await route.fulfill({ json: { teachers: [{ principal_id: 31, username: "teacher.retry" }] } }); return; }
    if (path === "/school/teacher-assignments" && method === "GET") {
      await route.fulfill({ json: { assignments: [row], pagination: { limit: 50, offset: 0, total: 1 } } }); return;
    }
    if (path === "/school/class-incharge-assignments" && method === "GET") { await route.fulfill({ json: { assignments: [] } }); return; }
    if (path === "/school/teacher-assignments/118/dependencies" && method === "GET") {
      previewCalls += 1;
      if (previewCalls === 1) {
        await route.fulfill({ status: 503, json: { message: "Temporary timetable preview failure." } });
      } else {
        await route.fulfill({ json: { preview: { assignment_id: 118, effective_to: url.searchParams.get("effective_to"), academic_year_id: 7, section_id: 19, subject_id: 21, teacher_principal_id: 31, dependencies: [] } } });
      }
      return;
    }
    if (path === "/school/teacher-assignments/118" && method === "DELETE") {
      revokeCalls += 1;
      row = { ...row, revoked_at: new Date().toISOString() };
      await route.fulfill({ json: { message: "Assignment revoked." } }); return;
    }
    await route.fulfill({ status: 404, json: { message: `Unmocked E2E API request: ${method} ${path}` } });
  });

  await page.goto("/");
  await page.getByLabel("Username").fill("e2e-revoke-retry");
  await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button", { name: /Continue/ }).click();
  await page.getByRole("navigation", { name: "Main navigation" }).getByRole("button", { name: "Academics", exact: true }).click();
  await page.getByRole("tab", { name: "Teacher assignments" }).click();

  const rowLocator = page.getByRole("row").filter({ hasText: "teacher.retry" });
  await openAssignmentRowMenu(rowLocator);
  await page.getByRole("button", { name: "Revoke", exact: true }).click();
  await expect.poll(() => previewCalls).toBe(1);
  await expect(page.getByRole("dialog", { name: "Revoke subject assignment?" })).toHaveCount(0);
  await expect(page.getByText("Temporary timetable preview failure.", { exact: true })).toBeVisible();
  expect(revokeCalls).toBe(0);

  await openAssignmentRowMenu(rowLocator);
  await page.getByRole("button", { name: "Revoke", exact: true }).click();
  const dialog = page.getByRole("dialog", { name: "Revoke subject assignment?" });
  await expect(dialog).toContainText("No linked weekly timetable entries");
  await expect.poll(() => previewCalls).toBe(2);
  await dialog.getByRole("button", { name: "Revoke assignment", exact: true }).click();
  await expect(page.getByRole("cell", { name: "Revoked", exact: true })).toBeVisible();
  expect(revokeCalls).toBe(1);
});

test("academic assignment workspace stays within mobile tablet and desktop viewports", async ({ page }) => {
  await page.route("**/api/**", async route => {
    const request=route.request(); const url=new URL(request.url()); const path=url.pathname.replace(/^\/api/,""); const method=request.method();
    if(path==="/auth/refresh"){await route.fulfill({status:401,json:{message:"No active session"}});return;}
    if(path==="/auth/login"&&method==="POST"){await route.fulfill({json:{access_token:"e2e-responsive-token",token_type:"Bearer",principal:{principal_id:126,principal_type:"staff",status:"active",school_id:10}}});return;}
    if(path==="/auth/me"){await route.fulfill({json:{principal_id:126,principal_type:"staff",school_id:10,username:"e2e-responsive",permissions:["academic_years.read","classes.read","class_incharge_assignments.read","class_incharge_assignments.manage"]}});return;}
    if(path==="/school/academic-years"){await route.fulfill({json:{academic_years:[{id:7,name:"2026–2027",starts_on:"2026-04-01",ends_on:"2027-03-31",status:"active",is_current:true}]}});return;}
    if(path==="/school/classes"){await route.fulfill({json:{classes:[{id:8,name:"Class 4",is_active:true}]}});return;}
    if(path==="/school/sections"){await route.fulfill({json:{sections:[{id:19,academic_year_id:7,class_id:8,name:"A",is_active:true}]}});return;}
    if(path==="/school/eligible-teachers"){await route.fulfill({json:{teachers:[{principal_id:31,username:"teacher.with.a.longer.username"},{principal_id:32,username:"another.teacher.username"}]}});return;}
    if(path==="/school/class-incharge-assignments"&&method==="GET"){await route.fulfill({json:{assignments:[{id:81,academic_year_id:7,section_id:19,section_name:"A",class_name:"Class 4",teacher_principal_id:31,teacher_username:"teacher.with.a.longer.username",effective_from:"2026-04-01",effective_to:null,revoked_at:null}]}});return;}
    await route.fulfill({status:404,json:{message:`Unmocked E2E API request: ${method} ${path}`}});
  });
  await page.goto("/");
  await page.getByLabel("Username").fill("e2e-responsive");
  await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button",{name:/Continue/}).click();
  await page.getByRole("button",{name:"Academics"}).click();
  await page.getByRole("tab",{name:"Teacher assignments"}).click();
  await expect(page.getByRole("cell",{name:"teacher.with.a.longer.username"})).toBeVisible();

  for (const viewport of [{width:375,height:812},{width:768,height:1024},{width:1440,height:900}]) {
    await page.setViewportSize(viewport);
    await expect(page.getByRole("tab",{name:"Teacher assignments"})).toBeVisible();
    const dimensions=await page.evaluate(()=>({viewport:document.documentElement.clientWidth,document:document.documentElement.scrollWidth,body:document.body.scrollWidth}));
    expect(dimensions.document, `document overflow at ${viewport.width}px: ${JSON.stringify(dimensions)}`).toBeLessThanOrEqual(dimensions.viewport);
    expect(dimensions.body, `body overflow at ${viewport.width}px: ${JSON.stringify(dimensions)}`).toBeLessThanOrEqual(dimensions.viewport);
  }
});


test("assignment status respects inclusive effective dates for both assignment types", async ({ page }) => {
  const today = getISTDateISO();
  const yesterdayDate = new Date(today + "T00:00:00Z");
  yesterdayDate.setUTCDate(yesterdayDate.getUTCDate() - 1);
  const yesterday = yesterdayDate.toISOString().slice(0, 10);
  const tomorrowDate = new Date(today + "T00:00:00Z");
  tomorrowDate.setUTCDate(tomorrowDate.getUTCDate() + 1);
  const tomorrow = tomorrowDate.toISOString().slice(0, 10);
  const subjectRows = [
    { id: 201, teacher_username: "active.today", effective_from: today, effective_to: today, revoked_at: null },
    { id: 202, teacher_username: "expired.yesterday", effective_from: "2026-04-01", effective_to: yesterday, revoked_at: null },
    { id: 203, teacher_username: "scheduled.tomorrow", effective_from: tomorrow, effective_to: null, revoked_at: null },
    { id: 204, teacher_username: "revoked.assignment", effective_from: "2026-04-01", effective_to: null, revoked_at: new Date().toISOString() },
  ].map(row => ({ academic_year_id: 7, section_id: 19, section_name: "A", class_name: "Class 4", subject_id: 21, subject_name: "Mathematics", teacher_principal_id: 31, ...row }));
  const inchargeRows = subjectRows.map((row, index) => ({
    id: 301 + index, academic_year_id: 7, section_id: 19, section_name: "A",
    class_name: "Class 4", teacher_principal_id: 31, teacher_username: row.teacher_username,
    effective_from: row.effective_from, effective_to: row.effective_to, revoked_at: row.revoked_at,
  }));

  await page.route("**/api/**", async route => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.replace(/^\/api/, "");
    const method = request.method();
    if (path === "/auth/refresh") { await route.fulfill({ status: 401, json: { message: "No active session" } }); return; }
    if (path === "/auth/login" && method === "POST") {
      await route.fulfill({ json: { access_token: "e2e-assignment-status-token", token_type: "Bearer", principal: { principal_id: 129, principal_type: "staff", status: "active", school_id: 10 } } }); return;
    }
    if (path === "/auth/me") {
      await route.fulfill({ json: { principal_id: 129, principal_type: "staff", school_id: 10, school_timezone: "Asia/Kolkata", school_timezone_configured: true, username: "e2e-assignment-status", permissions: ["academic_years.read", "teacher_assignments.read", "class_incharge_assignments.read"] } }); return;
    }
    if (path === "/school/academic-years") {
      await route.fulfill({ json: { academic_years: [{ id: 7, name: "2026–2027", starts_on: "2026-04-01", ends_on: "2027-03-31", status: "active", is_current: true }] } }); return;
    }
    if (path === "/school/teacher-assignments" && method === "GET") {
      await route.fulfill({ json: { assignments: subjectRows, pagination: { limit: 50, offset: 0, total: subjectRows.length } } }); return;
    }
    if (path === "/school/class-incharge-assignments" && method === "GET") {
      await route.fulfill({ json: { assignments: inchargeRows, pagination: { limit: 50, offset: 0, total: inchargeRows.length } } }); return;
    }
    await route.fulfill({ status: 404, json: { message: `Unmocked E2E API request: ${method} ${path}` } });
  });

  await page.goto("/");
  await page.getByLabel("Username").fill("e2e-assignment-status");
  await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button", { name: /Continue/ }).click();
  await page.getByRole("navigation", { name: "Main navigation" }).getByRole("button", { name: "Academics", exact: true }).click();
  await page.getByRole("tab", { name: "Teacher assignments" }).click();

  const panels = page.locator(".assignment-panel");
  await expect(panels).toHaveCount(2);
  for (const panel of await panels.all()) {
    await expect(panel.getByRole("row").filter({ hasText: "active.today" }).getByRole("cell", { name: "Active", exact: true })).toBeVisible();
    await expect(panel.getByRole("row").filter({ hasText: "expired.yesterday" }).getByRole("cell", { name: "Expired", exact: true })).toBeVisible();
    await expect(panel.getByRole("row").filter({ hasText: "scheduled.tomorrow" }).getByRole("cell", { name: "Scheduled", exact: true })).toBeVisible();
    await expect(panel.getByRole("row").filter({ hasText: "revoked.assignment" }).getByRole("cell", { name: "Revoked", exact: true })).toBeVisible();
  }
});


test("read-only subject assignment access loads only required data", async ({ page }) => {
  const requestCounts: Record<string, number> = {};
  await page.route("**/api/**", async route => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.startsWith("/api/") ? url.pathname.slice(4) : url.pathname;
    const method = request.method();
    requestCounts[`${method} ${path}`] = (requestCounts[`${method} ${path}`] ?? 0) + 1;

    if (path === "/auth/refresh") { await route.fulfill({ status: 401, json: { message: "No active session" } }); return; }
    if (path === "/auth/login" && method === "POST") {
      await route.fulfill({ json: { access_token: "e2e-read-only-subject-token", token_type: "Bearer", principal: { principal_id: 132, principal_type: "staff", status: "active", school_id: 10 } } }); return;
    }
    if (path === "/auth/me") {
      await route.fulfill({ json: { principal_id: 132, principal_type: "staff", school_id: 10, school_timezone: "Asia/Kolkata", school_timezone_configured: true, username: "e2e-read-only-subject", permissions: ["academic_years.read", "teacher_assignments.read"] } }); return;
    }
    if (path === "/school/academic-years") {
      await route.fulfill({ json: { academic_years: [{ id: 7, name: "2026–2027", starts_on: "2026-04-01", ends_on: "2027-03-31", status: "active", is_current: true }] } }); return;
    }
    if (path === "/school/teacher-assignments" && method === "GET") {
      await route.fulfill({ json: { assignments: [], pagination: { limit: 50, offset: 0, total: 0 } } }); return;
    }
    await route.fulfill({ status: 404, json: { message: `Unmocked E2E API request: ${method} ${path}` } });
  });

  await page.goto("/");
  await page.getByLabel("Username").fill("e2e-read-only-subject");
  await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button", { name: /Continue/ }).click();
  await page.getByRole("navigation", { name: "Main navigation" }).getByRole("button", { name: "Academics", exact: true }).click();
  await page.getByRole("tab", { name: "Teacher assignments" }).click();

  await expect(page.getByRole("heading", { name: "Subject teachers" })).toBeVisible();
  await expect(page.locator(".assignment-panel")).toHaveCount(1);
  await expect(page.getByRole("button", { name: "Assign subject teacher" })).toHaveCount(0);
  // The route also observes the dashboard and Academic Structure parent loaders;
  // React StrictMode can replay mount effects, so assert required data is requested
  // without treating shared/strict-mode requests as duplicate page-specific work.
  expect(requestCounts["GET /school/academic-years"] ?? 0).toBeGreaterThan(0);
  expect(requestCounts["GET /school/teacher-assignments"] ?? 0).toBeGreaterThan(0);
  for (const unnecessaryPath of ["/school/classes", "/school/sections", "/school/subjects", "/school/eligible-teachers", "/school/class-incharge-assignments"]) {
    expect(requestCounts[`GET ${unnecessaryPath}`] ?? 0, `${unnecessaryPath} should not load for read-only subject assignment access`).toBe(0);
  }
});

test("class in-charge revoke can be retried after a server failure", async ({ page }) => {
  let revokeCalls = 0;
  let row = {
    id: 141, academic_year_id: 7, section_id: 19, section_name: "A",
    class_name: "Class 4", teacher_principal_id: 32, teacher_username: "teacher.retry",
    effective_from: "2026-04-01", effective_to: null, revoked_at: null as string | null,
  };

  await page.route("**/api/**", async route => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.replace(/^\/api/, "");
    const method = request.method();
    if (path === "/auth/refresh") { await route.fulfill({ status: 401, json: { message: "No active session" } }); return; }
    if (path === "/auth/login" && method === "POST") {
      await route.fulfill({ json: { access_token: "e2e-incharge-retry-token", token_type: "Bearer", principal: { principal_id: 131, principal_type: "staff", status: "active", school_id: 10 } } }); return;
    }
    if (path === "/auth/me") {
      await route.fulfill({ json: { principal_id: 131, principal_type: "staff", school_id: 10, school_timezone: "Asia/Kolkata", school_timezone_configured: true, username: "e2e-incharge-retry", permissions: ["academic_years.read", "classes.read", "class_incharge_assignments.read", "class_incharge_assignments.manage"] } }); return;
    }
    if (path === "/school/academic-years") {
      await route.fulfill({ json: { academic_years: [{ id: 7, name: "2026–2027", starts_on: "2026-04-01", ends_on: "2027-03-31", status: "active", is_current: true }] } }); return;
    }
    if (path === "/school/classes") {
      await route.fulfill({ json: { classes: [{ id: 8, name: "Class 4", is_active: true }] } }); return;
    }
    if (path === "/school/sections") {
      await route.fulfill({ json: { sections: [{ id: 19, academic_year_id: 7, class_id: 8, name: "A", is_active: true }] } }); return;
    }
    if (path === "/school/eligible-teachers") {
      await route.fulfill({ json: { teachers: [{ principal_id: 32, username: "teacher.retry" }] } }); return;
    }
    if (path === "/school/class-incharge-assignments" && method === "GET") {
      await route.fulfill({ json: { assignments: [row], pagination: { limit: 50, offset: 0, total: 1 } } }); return;
    }
    if (path === "/school/class-incharge-assignments/141" && method === "DELETE") {
      revokeCalls += 1;
      if (revokeCalls === 1) {
        await route.fulfill({ status: 500, json: { status: "error", message: "Temporary class in-charge revoke failure." } });
      } else {
        row = { ...row, revoked_at: new Date().toISOString() };
        await route.fulfill({ json: { message: "Class in-charge assignment revoked." } });
      }
      return;
    }
    await route.fulfill({ status: 404, json: { message: `Unmocked E2E API request: ${method} ${path}` } });
  });

  await page.goto("/");
  await page.getByLabel("Username").fill("e2e-incharge-retry");
  await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button", { name: /Continue/ }).click();
  await page.getByRole("navigation", { name: "Main navigation" }).getByRole("button", { name: "Academics", exact: true }).click();
  await page.getByRole("tab", { name: "Teacher assignments" }).click();

  const rowLocator = page.locator(".assignment-panel").first().getByRole("row").filter({ hasText: "teacher.retry" });
  await expect(rowLocator).toBeVisible();
  await openAssignmentRowMenu(rowLocator);
  await page.getByRole("button", { name: "Revoke", exact: true }).click();

  const dialog = page.getByRole("dialog", { name: "Revoke class in-charge?" });
  await expect(dialog).toContainText("teacher.retry");
  await dialog.getByRole("button", { name: "Revoke assignment" }).click();
  await expect(dialog.getByText("Temporary class in-charge revoke failure.")).toBeVisible();
  expect(revokeCalls).toBe(1);
  await expect(rowLocator.getByRole("cell", { name: "Active", exact: true })).toBeVisible();

  await dialog.getByRole("button", { name: "Revoke assignment" }).click();
  await expect(dialog).toBeHidden();
  expect(revokeCalls).toBe(2);
  await expect(rowLocator.getByRole("cell", { name: "Revoked", exact: true })).toBeVisible();
  await expect(rowLocator.getByRole("cell", { name: /Revoked on/ })).toBeVisible();
});
