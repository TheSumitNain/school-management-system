import { expect, test } from "@playwright/test";

test("section curriculum validates optional groups, edits in place, and confirms affected students before removal", async ({ page }) => {
  const browserErrors: string[] = [];
  let saveStartedResolve!: () => void;
  let releaseSaveResolve!: () => void;
  const saveStarted = new Promise<void>(resolve => { saveStartedResolve = resolve; });
  const saveGate = new Promise<void>(resolve => { releaseSaveResolve = resolve; });
  let createPayload: Record<string, unknown> | null = null;
  let removalPreviewPayload: Record<string, unknown> | null = null;
  let removalSavePayload: Record<string, unknown> | null = null;
  let groupRemovalSavePayload: Record<string, unknown> | null = null;
  let curriculumSaved = false;
  let saveCount = 0;
  let subjectWriteCount = 0;
  let currentCurriculum: Record<string, unknown> = {
    id: 701, school_id: 10, academic_year_id: 7, class_id: 3, section_id: 44,
    version_number: 1, status: "active", created_at: "2026-11-15T00:00:00.000Z",
    optional_groups: [{ id: 801, name: "Second language", min_selections: 1, max_selections: 2 }],
    subjects: [
      { id: 901, subject_id: 91, name: "Mathematics", is_compulsory: false, is_optional: true },
      { id: 902, subject_id: 92, name: "Hindi", optional_group_id: 801, optional_group_name: "Second language", is_compulsory: false, is_optional: true },
      { id: 903, subject_id: 93, name: "Sanskrit", optional_group_id: 801, optional_group_name: "Second language", is_compulsory: false, is_optional: true },
    ],
  };

  page.on("pageerror", error => browserErrors.push(error.message));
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
        access_token: "e2e-academic-token", token_type: "Bearer",
        principal: { principal_id: 111, principal_type: "staff", status: "active", school_id: 10 },
      } });
      return;
    }
    if (path === "/auth/me") {
      await route.fulfill({ json: {
        principal_id: 111, principal_type: "staff", school_id: 10, username: "e2e-academic-admin",
        permissions: ["academic_years.read", "classes.read", "subjects.read", "subjects.manage"],
      } });
      return;
    }
    if (path === "/school/academic-years") {
      await route.fulfill({ json: { academic_years: [{ id: 7, name: "2026–2027", starts_on: "2026-04-01", ends_on: "2027-03-31", status: "active", is_current: true }] } });
      return;
    }
    if (path === "/school/classes") {
      await route.fulfill({ json: { classes: [{ id: 3, name: "Class 1", display_order: 1, is_active: true }] } });
      return;
    }
    if (path === "/school/sections") {
      await route.fulfill({ json: { sections: [{ id: 44, academic_year_id: 7, class_id: 3, name: "A", medium: "english", is_active: true }] } });
      return;
    }
    if (path === "/school/subjects" && method === "POST") {
      subjectWriteCount += 1;
      await route.fulfill({ status: 201, json: { status: "success", subject: { id: 94, name: "Art", is_active: true } } });
      return;
    }
    if (path === "/school/subjects" && method === "GET") {
      await route.fulfill({ json: { subjects: [
        { id: 91, name: "Mathematics", subject_code: "MATH", is_active: true },
        { id: 92, name: "Hindi", subject_code: "HIN", is_active: true },
        { id: 93, name: "Sanskrit", subject_code: "SAN", is_active: true },
      ] } });
      return;
    }
    if (path === "/school/class-curricula" && method === "GET") {
      await route.fulfill({ json: { curricula: curriculumSaved ? [currentCurriculum] : [] } });
      return;
    }
    if (path === "/school/class-curricula/removal-impact" && method === "POST") {
      removalPreviewPayload = request.postDataJSON() as Record<string, unknown>;
      await route.fulfill({ json: { impacts: [{ subject_id: 92, subject_name: "Hindi", affected_students: 2, students: [{ student_id: 1001, admission_number: "ADM-001", full_name: "Aarav Sharma" }, { student_id: 1002, admission_number: "ADM-002", full_name: "Diya Verma" }] }] } });
      return;
    }
    if (path === "/school/class-curricula" && method === "POST") {
      const payload = request.postDataJSON() as Record<string, unknown>;
      if (saveCount === 0) {
        createPayload = payload;
        saveStartedResolve();
        await saveGate;
        curriculumSaved = true;
      } else if (saveCount === 1) {
        removalSavePayload = payload;
        currentCurriculum = {
          ...currentCurriculum,
          subjects: [
            { id: 901, subject_id: 91, name: "Mathematics", is_compulsory: false, is_optional: true },
            { id: 903, subject_id: 93, name: "Sanskrit", optional_group_id: 801, optional_group_name: "Second language", is_compulsory: false, is_optional: true },
          ],
        };
      } else {
        groupRemovalSavePayload = payload;
        currentCurriculum = {
          ...currentCurriculum,
          optional_groups: [],
          subjects: [
            { id: 901, subject_id: 91, name: "Mathematics", is_compulsory: false, is_optional: true },
            { id: 903, subject_id: 93, name: "Sanskrit", is_compulsory: false, is_optional: true },
          ],
        };
      }
      saveCount += 1;
      await route.fulfill({ status: 200, json: { status: "success", curriculum: currentCurriculum } });
      return;
    }
    await route.fulfill({ status: 404, json: { message: `Unmocked E2E API request: ${method} ${path}` } });
  });

  await page.goto("/");
  await page.getByLabel("Username").fill("e2e-academic-admin");
  await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button", { name: /Continue/ }).click();
  await page.getByLabel("Academics").click();
  await page.getByRole("link", { name: "Subjects" }).click();
  await page.getByRole("button", { name: "Add subject" }).click();
  const subjectDialog = page.getByRole("dialog", { name: "Add subject" });
  await subjectDialog.getByLabel("Name").fill("a");
  await expect(subjectDialog.locator("form")).toHaveJSProperty("noValidate", true);
  await subjectDialog.getByRole("button", { name: "Save changes" }).click();
  const subjectNameError = subjectDialog.getByText("Subject name must contain at least 2 characters.");
  await expect(subjectNameError).toBeVisible();
  await expect(subjectNameError).toHaveCSS("color", "rgb(168, 70, 70)");
  await expect(subjectDialog.getByLabel("Name")).toHaveAttribute("aria-invalid", "true");
  expect(subjectWriteCount).toBe(0);
  await subjectDialog.getByRole("button", { name: "Cancel" }).click();
  await page.getByRole("button", { name: "Edit Mathematics" }).click();
  const editSubjectDialog = page.getByRole("dialog", { name: "Edit subject" });
  const editSubjectSave = editSubjectDialog.getByRole("button", { name: "Save changes" });
  await expect(editSubjectSave).toBeDisabled();
  await editSubjectDialog.getByLabel("Subject code").fill("MATH-2");
  await expect(editSubjectSave).toBeEnabled();
  await editSubjectDialog.getByLabel("Subject code").fill("MATH");
  await expect(editSubjectSave).toBeDisabled();
  await editSubjectDialog.locator("form").evaluate(form => form.dispatchEvent(new Event("submit", { bubbles: true, cancelable: true })));
  await expect(page.locator(".app-toast").filter({ hasText: "No change to save." })).toBeVisible();
  expect(subjectWriteCount).toBe(0);
  await editSubjectDialog.getByRole("button", { name: "Cancel" }).click();
  await page.setViewportSize({ width: 390, height: 844 });
  await page.getByRole("link", { name: "Class curriculum" }).click();
  const academicTabs = page.getByRole("tablist", { name: "Academic structure" });
  await expect.poll(() => academicTabs.evaluate(element => element.scrollWidth > element.clientWidth)).toBe(true);
  await expect(page.getByRole("link", { name: "Class curriculum" })).toBeInViewport();
  await expect.poll(() => page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);

  const yearSelect = page.getByLabel("Academic year");
  const classSelect = page.getByLabel("Class");
  const sectionSelect = page.getByLabel("Section");
  await yearSelect.click();
  await page.getByRole("option", { name: "2026–2027" }).click();
  await classSelect.click();
  await page.getByRole("option", { name: "Class 1" }).click();
  await sectionSelect.click();
  await page.getByRole("option", { name: "A · english" }).click();
  await page.getByRole("button", { name: "Add optional group" }).click();

  const newGroupCard = page.locator(".curriculum-group-editor.is-new");
  const groupName = newGroupCard.getByLabel("Group name");
  await expect(newGroupCard).toBeVisible();
  await expect(newGroupCard.getByText("New group")).toBeVisible();
  await expect(groupName).toBeFocused();
  await expect(newGroupCard).toBeInViewport();
  const minChoices = page.getByLabel("Minimum choices");
  const maxChoices = page.getByLabel("Maximum choices");
  await groupName.fill("a");
  await page.getByRole("button", { name: "Save curriculum" }).click();
  await expect(page.getByText("Optional group name must contain at least 2 characters.", { exact: true })).toBeVisible();
  await groupName.fill("Second language");

  await page.getByRole("button", { name: "Save curriculum" }).click();
  const emptyGroupError = page.getByText("Assign at least one subject to this optional group.", { exact: true });
  await expect(emptyGroupError).toBeVisible();
  await expect(emptyGroupError).toHaveCSS("color", "rgb(168, 70, 70)");
  await expect(page.locator(".curriculum-group-editor")).toHaveAttribute("aria-invalid", "true");
  const groupCard = page.locator(".curriculum-group-editor");
  const assignmentBox = groupCard.locator(".curriculum-group-subject-assignment");
  const removeGroupButton = groupCard.getByRole("button", { name: "Remove group" });
  const assignmentBounds = await assignmentBox.boundingBox();
  const removeBounds = await removeGroupButton.boundingBox();
  expect(assignmentBounds).not.toBeNull();
  expect(removeBounds).not.toBeNull();
  expect(assignmentBounds!.width).toBeGreaterThan(removeBounds!.width);
  expect(removeBounds!.x + removeBounds!.width).toBeGreaterThan(assignmentBounds!.x + assignmentBounds!.width - 8);
  await expect(page.getByRole("button", { name: "Save curriculum" })).toBeEnabled();

  await minChoices.fill("2");
  await maxChoices.fill("1");
  await page.getByRole("checkbox", { name: /Mathematics/ }).check();
  await page.getByRole("checkbox", { name: /Hindi/ }).check();
  await page.getByRole("checkbox", { name: /Sanskrit/ }).check();
  await page.getByRole("button", { name: "Save curriculum" }).click();
  await expect(page.getByText("Minimum choices cannot exceed maximum choices.", { exact: true })).toBeVisible();
  await expect(minChoices).toHaveAttribute("aria-invalid", "true");

  await minChoices.fill("1");
  await maxChoices.fill("2");
  const subjectRows = page.locator(".curriculum-subject-row");
  await subjectRows.filter({ hasText: "Mathematics" }).getByLabel("Type").selectOption("__standalone_optional__");
  await subjectRows.filter({ hasText: "Hindi" }).getByLabel("Type").selectOption("Second language");
  await subjectRows.filter({ hasText: "Sanskrit" }).getByLabel("Type").selectOption("Second language");

  await page.getByRole("button", { name: "Save curriculum" }).click();
  await saveStarted;
  await expect(yearSelect).toBeDisabled();
  await expect(classSelect).toBeDisabled();
  await expect(sectionSelect).toBeDisabled();
  await expect(groupName).toBeDisabled();
  await expect(minChoices).toBeDisabled();
  await expect(maxChoices).toBeDisabled();
  await expect(page.getByRole("checkbox", { name: /Mathematics/ })).toBeDisabled();
  await expect(page.getByRole("button", { name: "Add optional group" })).toBeDisabled();

  releaseSaveResolve();
  await expect(page.getByText("New curriculum created successfully.")).toBeVisible();
  await expect.poll(() => page.evaluate(() => window.scrollY)).toBe(0);
  await expect(page.getByRole("heading", { name: "Edit curriculum" })).toBeVisible();
  await expect(page.getByText("3 subjects · 1 optional groups", { exact: true })).toBeVisible();
  await expect(page.getByRole("button", { name: "Save curriculum changes" })).toBeDisabled();
  await expect(page.locator(".curriculum-existing").getByText("Mathematics · Optional", { exact: true })).toBeVisible();
  await expect(page.locator(".curriculum-existing").getByText("Hindi · Second language", { exact: true })).toBeVisible();
  expect(createPayload).toMatchObject({
    academic_year_id: 7,
    class_id: 3,
    section_id: 44,
    optional_groups: [{ name: "Second language", min_selections: 1, max_selections: 2 }],
    subjects: [
      { subject_id: 91, is_optional: true },
      { subject_id: 92, is_optional: true, optional_group: "Second language" },
      { subject_id: 93, is_optional: true, optional_group: "Second language" },
    ],
  });

  await page.getByRole("checkbox", { name: /Hindi/ }).uncheck();
  await maxChoices.fill("1");
  await page.getByRole("button", { name: "Save curriculum changes" }).click();
  await expect(page.getByRole("heading", { name: "Confirm subject removal" })).toBeVisible();
  await expect(page.getByRole("dialog").getByText("Hindi", { exact: true })).toBeVisible();
  await expect(page.getByText("2 affected students", { exact: true })).toBeVisible();
  await expect(page.getByText("Aarav Sharma", { exact: true })).toBeVisible();
  await expect(page.getByText("Admission no. ADM-001", { exact: false })).toBeVisible();
  await expect(page.getByText("Diya Verma", { exact: true })).toBeVisible();
  expect(removalPreviewPayload).toMatchObject({
    academic_year_id: 7, class_id: 3, section_id: 44, subject_ids: [92],
  });

  await page.getByRole("button", { name: "Cancel" }).click();
  await expect(page.getByRole("dialog", { name: "Confirm subject removal" })).toHaveCount(0);
  expect(saveCount).toBe(1);
  expect(removalSavePayload).toBeNull();

  await page.getByRole("button", { name: "Save curriculum changes" }).click();
  const refreshedRemovalDialog = page.getByRole("dialog", { name: "Confirm subject removal" });
  await expect(refreshedRemovalDialog).toBeVisible();
  await expect(refreshedRemovalDialog.getByText("2 affected students", { exact: true })).toBeVisible();

  await page.getByRole("button", { name: "Confirm and save" }).click();
  await expect(page.getByText("Curriculum updated. Confirmed subject removals and affected student choices have been applied.")).toBeVisible();
  await expect(page.locator(".curriculum-existing").getByText("Hindi", { exact: false })).toHaveCount(0);
  expect(removalSavePayload).toMatchObject({
    academic_year_id: 7, class_id: 3, section_id: 44,
    removal_confirmations: [{ subject_id: 92, affected_students: 2, student_ids: [1001, 1002] }],
    subjects: [
      { subject_id: 91, is_optional: true },
      { subject_id: 93, is_optional: true, optional_group: "Second language" },
    ],
  });

  await page.getByRole("button", { name: "Remove group" }).click();
  await page.getByRole("button", { name: "Save curriculum changes" }).click();
  await expect(page.getByRole("status").filter({ hasText: "Curriculum changes saved successfully." })).toBeVisible({ timeout: 10_000 });
  await expect(page.locator(".curriculum-existing").getByText("2 subjects · 0 optional groups", { exact: true })).toBeVisible();
  expect(groupRemovalSavePayload).toMatchObject({
    academic_year_id: 7, class_id: 3, section_id: 44,
    optional_groups: [],
    subjects: [
      { subject_id: 91, is_optional: true },
      { subject_id: 93, is_optional: true },
    ],
  });

  await page.locator(".curriculum-editor").evaluate((form: HTMLFormElement) => form.requestSubmit());
  await expect(page.getByRole("status").filter({ hasText: "No change to save." })).toBeVisible({ timeout: 10_000 });
  expect(saveCount).toBe(3);

  expect(browserErrors).toEqual([]);
});


test("all academic structure tabs remain navigable across responsive viewports", async ({ page }) => {
  await page.route("**/api/**", async route => {
    const url = new URL(route.request().url());
    const path = url.pathname.replace(/^\/api/, "");
    if (path === "/auth/refresh") {
      await route.fulfill({ status: 401, json: { message: "No active session" } });
      return;
    }
    if (path === "/auth/login" && route.request().method() === "POST") {
      await route.fulfill({ json: {
        access_token: "e2e-academic-responsive-token", token_type: "Bearer",
        principal: { principal_id: 113, principal_type: "staff", status: "active", school_id: 10 },
      } });
      return;
    }
    if (path === "/auth/me") {
      await route.fulfill({ json: {
        principal_id: 113, principal_type: "staff", school_id: 10, username: "e2e-academic-responsive",
        permissions: ["academic_years.read", "classes.read", "subjects.read", "teacher_assignments.read"],
      } });
      return;
    }
    if (path === "/school/academic-years") {
      await route.fulfill({ json: { academic_years: [] } });
      return;
    }
    if (path === "/school/classes") {
      await route.fulfill({ json: { classes: [] } });
      return;
    }
    if (path === "/school/sections") {
      await route.fulfill({ json: { sections: [] } });
      return;
    }
    if (path === "/school/subjects") {
      await route.fulfill({ json: { subjects: [] } });
      return;
    }
    await route.fulfill({ status: 200, json: {} });
  });

  await page.setViewportSize({ width: 1280, height: 900 });
  await page.goto("/");
  await page.getByLabel("Username").fill("e2e-academic-responsive");
  await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button", { name: /Continue/ }).click();
  await page.getByLabel("Academics").click();
  await expect(page.getByRole("heading", { level: 1, name: "Academic structure" })).toBeVisible();

  const tabNames = ["Academic years", "Classes", "Sections", "Subjects", "Class curriculum", "Teacher assignments"];
  for (const width of [320, 360, 390, 768, 1024, 1440]) {
    await page.setViewportSize({ width, height: 844 });
    for (const name of tabNames) {
      if (width <= 520) {
        const menu = page.getByRole("button", { name: "Open navigation" });
        if (await menu.getAttribute("aria-expanded") !== "true") await menu.click();
        await expect(menu).toHaveAttribute("aria-expanded", "true");
      }
      const tab = page.getByRole("link", { name });
      await tab.click();
      await expect(tab).toHaveAttribute("aria-current", "page");
      await expect(tab).toBeInViewport();
      if (width <= 520) await expect(page.getByRole("button", { name: "Open navigation" })).toHaveAttribute("aria-expanded", "false");
      await expect.poll(
        () => page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
        { message: `Academic structure should not cause page-level horizontal overflow at ${width}px on the ${name} section` },
      ).toBe(true);
    }
  }

  await page.setViewportSize({ width: 844, height: 390 });
  for (const name of tabNames) {
    const tab = page.getByRole("link", { name });
    await tab.click();
    await expect(tab).toHaveAttribute("aria-current", "page");
    await expect(tab).toBeInViewport();
    await expect.poll(() => page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
  }
});
