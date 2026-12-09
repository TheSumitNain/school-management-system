import { expect, test } from "@playwright/test";

const platformPermissions = [
  "platform.admins.manage",
  "platform.schools.create",
  "platform.school_admins.create",
  "platform.permissions.delegate",
  "platform.schools.read",
  "platform.schools.update",
  "platform.audit.read",
];

async function signIn(page: import("@playwright/test").Page, email: string) {
  await page.goto("/");
  await page.getByRole("button", { name: "Platform admin" }).click();
  await page.getByLabel("Email address").fill(email);
  await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button", { name: /Continue/ }).click();
  await page.locator("button.nav-item").filter({ hasText: "Platform Admin" }).click();
}

test("Platform Admin accounts can be created and safely deactivated with recoverable failures", async ({ page }) => {
  let admins: Array<Record<string, unknown>> = [
    { principal_id: 201, email: "ops@example.com", status: "active", mfa_enrolled: true, created_at: "2026-01-01T00:00:00Z" },
  ];
  let createAttempts = 0;
  let deactivateAttempts = 0;

  await page.route("**/api/**", async route => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.replace(/^\/api/, "");
    const method = request.method();
    if (path === "/auth/refresh") { await route.fulfill({ status: 401, json: { message: "No active session" } }); return; }
    if (path === "/auth/platform-admin/login" && method === "POST") {
      await route.fulfill({ json: { access_token: "e2e-platform-admin-token", token_type: "Bearer", principal: { principal_id: 101, principal_type: "platform_admin", status: "active" } } });
      return;
    }
    if (path === "/auth/me") {
      await route.fulfill({ json: { principal_id: 101, principal_type: "platform_admin", username: "platform-operator", permissions: platformPermissions } });
      return;
    }
    if (path === "/platform/admins" && method === "GET") {
      await route.fulfill({ json: { admins } });
      return;
    }
    if (path === "/platform/admins" && method === "POST") {
      createAttempts += 1;
      const body = request.postDataJSON() as Record<string, unknown>;
      if (createAttempts === 1) {
        await route.fulfill({ status: 409, json: { status: "error", message: "Email already exists.", field_errors: { email: "This email is already used by a Platform Admin." } } });
        return;
      }
      const created = { principal_id: 202, email: String(body.email), status: "active", mfa_enrolled: false, created_at: "2026-11-21T10:00:00Z" };
      admins = [...admins, created];
      await route.fulfill({ status: 201, json: { admin: created, mfa_enrollment_required: true } });
      return;
    }
    if (path === "/platform/admins/201/deactivate" && method === "POST") {
      deactivateAttempts += 1;
      if (deactivateAttempts === 1) {
        await route.fulfill({ status: 503, json: { status: "error", message: "Temporary deactivation failure." } });
        return;
      }
      admins = admins.map(admin => admin.principal_id === 201 ? { ...admin, status: "disabled" } : admin);
      await route.fulfill({ json: { message: "Platform Admin deactivated." } });
      return;
    }
    await route.fulfill({ status: 404, json: { message: `Unmocked platform admin request: ${method} ${path}` } });
  });

  await signIn(page, "platform-operator@example.com");
  await page.getByRole("button", { name: "Create Platform Admin" }).click();
  const createDialog = page.getByRole("dialog", { name: "Create Platform Admin" });
  await createDialog.getByLabel("Email address").fill("security@example.com");
  await createDialog.locator('input[name="password"]').fill("Secure-Initial-Password-2026");
  await createDialog.getByRole("button", { name: "Create Platform Admin" }).click();
  await expect(createDialog.getByText("This email is already used by a Platform Admin.")).toBeVisible();
  await expect(createDialog.getByLabel("Email address")).toHaveValue("security@example.com");
  expect(createAttempts).toBe(1);

  await createDialog.getByRole("button", { name: "Create Platform Admin" }).click();
  await expect(page.getByRole("status").filter({ hasText: "Platform Admin security@example.com created." })).toBeVisible();
  expect(createAttempts).toBe(2);
  await expect(page.getByRole("cell", { name: "security@example.com" })).toBeVisible();

  const targetRow = page.getByRole("row").filter({ hasText: "ops@example.com" });
  await targetRow.getByRole("button", { name: "Deactivate" }).click();
  const deactivateDialog = page.getByRole("dialog", { name: "Deactivate Platform Admin?" });
  await deactivateDialog.getByRole("button", { name: "Deactivate account" }).click();
  await expect(deactivateDialog.getByText("Temporary deactivation failure.")).toBeVisible();
  expect(deactivateAttempts).toBe(1);
  await deactivateDialog.getByRole("button", { name: "Deactivate account" }).click();
  await expect(page.getByRole("status").filter({ hasText: "ops@example.com was deactivated" })).toBeVisible();
  expect(deactivateAttempts).toBe(2);
  await expect(page.getByRole("row").filter({ hasText: "ops@example.com" }).getByText("disabled")).toBeVisible();
});

test("school onboarding refreshes the school list and delegated permissions can be granted and revoked", async ({ page }) => {
  let schools: Array<Record<string, unknown>> = [
    { id: 1, name: "Sunrise Public School", code: "SUNRISE", status: "active", created_at: "2026-01-01T00:00:00Z", timezone: "Asia/Kolkata", timezone_configured: true, timezone_valid: true },
  ];
  let schoolListCalls = 0;
  let schoolListResponses = 0;
  let onboardAttempts = 0;
  let delegation: Record<string, unknown> | null = null;
  let grantCalls = 0;
  let revokeCalls = 0;

  await page.route("**/api/**", async route => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.replace(/^\/api/, "");
    const method = request.method();
    if (path === "/auth/refresh") { await route.fulfill({ status: 401, json: { message: "No active session" } }); return; }
    if (path === "/auth/platform-admin/login" && method === "POST") {
      await route.fulfill({ json: { access_token: "e2e-platform-school-token", token_type: "Bearer", principal: { principal_id: 102, principal_type: "platform_admin", status: "active" } } });
      return;
    }
    if (path === "/auth/me") {
      await route.fulfill({ json: { principal_id: 102, principal_type: "platform_admin", username: "platform-onboarder", permissions: platformPermissions } });
      return;
    }
    if (path === "/platform/admins" && method === "GET") { await route.fulfill({ json: { admins: [] } }); return; }
    if (path === "/platform/schools" && method === "GET") {
      schoolListCalls += 1;
      await route.fulfill({ json: { schools } });
      schoolListResponses += 1;
      return;
    }
    if (path === "/platform/permissions/delegable") {
      await route.fulfill({ json: { permissions: [{ permission_key: "students.read_basic", description: "View basic student information.", is_delegable: true }] } });
      return;
    }
    if (path === "/platform/schools" && method === "POST") {
      onboardAttempts += 1;
      if (onboardAttempts === 1) {
        await route.fulfill({ status: 409, json: { status: "error", message: "School code already exists.", field_errors: { code: "Choose a unique school code." } } });
        return;
      }
      const created = { id: 2, name: "Sunrise Academy", code: "SUNRISE02", status: "active", created_at: "2026-11-21T10:00:00Z", timezone: "Asia/Dubai", timezone_configured: true, timezone_valid: true };
      schools = [...schools, created];
      await route.fulfill({ status: 201, json: { school: created, school_admin: { principal_id: 220, username: "sunriseadmin" } } });
      return;
    }
    if (path === "/platform/schools/1/permission-delegations" && method === "GET") {
      await route.fulfill({ json: { delegations: [] } });
      return;
    }
    if (path === "/platform/schools/2/permission-delegations" && method === "GET") {
      await route.fulfill({ json: { delegations: delegation ? [delegation] : [] } });
      return;
    }
    if (path === "/platform/schools/2/permission-delegations" && method === "POST") {
      grantCalls += 1;
      const body = request.postDataJSON() as Record<string, unknown>;
      delegation = { id: 301, school_id: 2, permission_key: String(body.permission_key), can_assign_to_roles: Boolean(body.can_assign_to_roles), can_override_users: Boolean(body.can_override_users), granted_by: 102, created_at: "2026-11-21T10:00:00Z" };
      await route.fulfill({ status: 201, json: { delegation, message: "Permission delegated." } });
      return;
    }
    if (path === "/platform/permission-delegations/301/revoke" && method === "POST") {
      revokeCalls += 1;
      delegation = null;
      await route.fulfill({ json: { message: "Permission revoked." } });
      return;
    }
    await route.fulfill({ status: 404, json: { message: `Unmocked platform school request: ${method} ${path}` } });
  });

  await signIn(page, "platform-onboarder@example.com");
  await page.getByRole("tab", { name: "Onboard school" }).click();
  await page.getByRole("button", { name: "Onboard a new school" }).click();
  const schoolDialog = page.getByRole("dialog", { name: "Onboard a new school" });
  await schoolDialog.getByLabel("School name").fill("Sunrise Academy");
  await schoolDialog.getByLabel("School code").fill("SUNRISE02");
  await schoolDialog.getByLabel("School Admin username").fill("sunriseadmin");
  await schoolDialog.locator('input[name="school_admin_initial_password"]').fill("Secure-School-Admin-2026");
  await schoolDialog.getByLabel("School timezone (IANA)").fill("Asia/Dubai");
  await schoolDialog.getByRole("button", { name: "Create school and School Admin" }).click();
  await expect(schoolDialog.getByText("Choose a unique school code.")).toBeVisible();
  await expect(schoolDialog.getByLabel("School name")).toHaveValue("Sunrise Academy");
  expect(onboardAttempts).toBe(1);

  await schoolDialog.getByRole("button", { name: "Create school and School Admin" }).click();
  await expect(page.getByRole("status").filter({ hasText: "School Sunrise Academy (SUNRISE02) created." })).toBeVisible();
  expect(onboardAttempts).toBe(2);

  await page.getByRole("tab", { name: "School permissions" }).click();
  await expect.poll(() => schoolListResponses).toBeGreaterThan(1);
  const schoolSelect = page.getByRole("combobox", { name: "School" });
  await expect(schoolSelect).toBeVisible();
  await schoolSelect.selectOption("2");
  await expect(schoolSelect).toHaveValue("2");
  await page.getByRole("combobox", { name: "Permission" }).selectOption("students.read_basic");
  await page.getByRole("button", { name: "Grant permission to school" }).click();
  await expect(page.getByRole("article").getByText("students.read_basic", { exact: true })).toBeVisible();
  expect(grantCalls).toBe(1);

  await page.getByRole("button", { name: "Revoke" }).click();
  const revokeDialog = page.getByRole("dialog", { name: "Revoke school permission?" });
  await revokeDialog.getByRole("button", { name: "Cancel" }).click();
  await expect(revokeDialog).not.toBeVisible();
  expect(revokeCalls).toBe(0);

  await page.getByRole("button", { name: "Revoke" }).click();
  const confirmDialog = page.getByRole("dialog", { name: "Revoke school permission?" });
  await confirmDialog.getByRole("button", { name: "Revoke permission" }).click();
  await expect(page.getByText("No active permission delegations for this school.")).toBeVisible();
  expect(revokeCalls).toBe(1);

  schools = [
    ...schools,
    { id: 3, name: "Unresolved School", code: "UNRESOLVED", status: "active", created_at: "2026-02-01T00:00:00Z", timezone: null, timezone_configured: false, timezone_valid: false },
    { id: 4, name: "Invalid Zone School", code: "INVALID", status: "suspended", created_at: "2026-03-01T00:00:00Z", timezone: "Mars/Olympus", timezone_configured: true, timezone_valid: false },
  ];
  await page.getByRole("tab", { name: "School timezones" }).click();
  await expect(page.getByRole("heading", { name: "School timezone configuration" })).toBeVisible();
  await expect(page.getByRole("cell", { name: "Validated" }).first()).toBeVisible();
  await expect(page.getByRole("combobox", { name: "School" })).toBeVisible();
  const summary = page.getByLabel("Timezone reconciliation summary");
  await expect(summary.getByText("1", { exact: true }).first()).toBeVisible();
  await expect(summary.getByText("Unresolved")).toBeVisible();
  await expect(summary.getByText("Invalid identifier")).toBeVisible();
  await expect(summary.getByText("Active schools needing review")).toBeVisible();
  await expect(summary.getByText("Inactive / pending needing review")).toBeVisible();
  const configurationFilter = page.getByRole("combobox", { name: "Filter schools" });
  await configurationFilter.selectOption("unresolved");
  await expect(page.getByRole("row").filter({ hasText: "Unresolved School" })).toBeVisible();
  await expect(page.getByRole("row").filter({ hasText: "Sunrise Public School" })).toHaveCount(0);
  await configurationFilter.selectOption("invalid");
  await expect(page.getByRole("row").filter({ hasText: "Invalid Zone School" })).toBeVisible();
  await configurationFilter.selectOption("all");
  await configurationFilter.selectOption("validated");
  await expect(page.getByRole("row").filter({ hasText: "Sunrise Public School" })).toBeVisible();
  await configurationFilter.selectOption("all");
});

test("Platform Admin audit history is read-only, scoped, and paginated", async ({ page }) => {
  let auditCalls: string[] = [];
  await page.route("**/api/**", async route => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.replace(/^\/api/, "");
    if (path === "/auth/refresh") { await route.fulfill({ status: 401, json: { message: "No active session" } }); return; }
    if (path === "/auth/platform-admin/login" && request.method() === "POST") {
      await route.fulfill({ json: { access_token: "e2e-audit-token", token_type: "Bearer", principal: { principal_id: 103, principal_type: "platform_admin", status: "active" } } });
      return;
    }
    if (path === "/auth/me") {
      await route.fulfill({ json: { principal_id: 103, principal_type: "platform_admin", username: "audit-reader", permissions: platformPermissions } });
      return;
    }
    if (path === "/platform/admins" && request.method() === "GET") { await route.fulfill({ json: { admins: [] } }); return; }
    if (path === "/platform/audit-events" && request.method() === "GET") {
      auditCalls.push(url.search);
      const offset = Number(url.searchParams.get("offset") ?? 0);
      await route.fulfill({ json: {
        status: "success", limit: 50, offset, total: 51,
        events: [{
          id: offset ? 2 : 1, actor_email: "root@example.com", school_id: 7,
          school_name: "Sunrise Public School", school_code: "SUNRISE",
          action: offset ? "platform.permission_delegation.revoked" : "platform.school.timezone.updated",
          resource_type: offset ? "permission_delegation" : "school",
          resource_id: String(offset ? 301 : 7), outcome: "success",
          created_at: "2026-11-21T10:00:00Z",
          timezone_change: offset ? undefined : {
            previous_timezone: "Asia/Kolkata",
            new_timezone: "Asia/Dubai",
            reason: "Confirmed with School Admin during timezone review.",
          },
        }],
      } });
      return;
    }
    await route.fulfill({ status: 404, json: { message: `Unmocked request: ${request.method()} ${path}` } });
  });

  await signIn(page, "audit-reader@example.com");
  await page.setViewportSize({ width: 390, height: 844 });
  const menu = page.getByRole("button", { name: "Open navigation" });
  await menu.click();
  await expect(menu).toHaveAttribute("aria-expanded", "true");
  await page.locator('button.nav-item[aria-label="Platform Admin"]').click();
  await expect(menu).toHaveAttribute("aria-expanded", "false");
  await expect(page.getByRole("tab", { name: "Audit history" })).toBeVisible();
  await page.getByRole("tab", { name: "Audit history" }).click();
  await expect(page.getByRole("heading", { name: "Platform audit history" })).toBeVisible();
  await expect(page.getByRole("cell", { name: "platform.school.timezone.updated" })).toBeVisible();
  await expect(page.getByRole("cell", { name: "root@example.com" })).toBeVisible();
  await expect(page.getByRole("cell", { name: /Sunrise Public School/ })).toBeVisible();
  await expect(page.getByRole("cell", { name: /Asia\/Kolkata → Asia\/Dubai/ })).toBeVisible();
  await expect(page.getByText("Confirmed with School Admin during timezone review.")).toBeVisible();
  await expect(page.getByText("sensitive", { exact: false })).toHaveCount(0);
  await page.getByRole("button", { name: "Next" }).click();
  await expect(page.getByRole("cell", { name: "platform.permission_delegation.revoked" })).toBeVisible();
  expect(auditCalls.some(call => call.includes("offset=0"))).toBeTruthy();
  expect(auditCalls.some(call => call.includes("offset=50"))).toBeTruthy();
});
