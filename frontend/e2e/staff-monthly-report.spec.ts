import { readFile } from "node:fs/promises";
import { expect, test } from "@playwright/test";

test("monthly staff report downloads attendance, approved leave and holidays as separate CSV rows", async ({ page }) => {
  const permissions = ["users.read", "staff.attendance.read", "staff.leave.read", "staff.holidays.read"];
  let omitAttendancePaginationForExport = false;
  let requestedMonth = "";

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
        access_token: "staff-report-token",
        token_type: "Bearer",
        principal: { principal_id: 702, principal_type: "staff", status: "active", school_id: 10 },
      } });
      return;
    }
    if (path === "/auth/me") {
      await route.fulfill({ json: {
        principal_id: 702,
        principal_type: "staff",
        school_id: 10,
        school_timezone: "Asia/Kolkata",
        school_timezone_configured: true,
        username: "staff-report-admin",
        permissions,
      } });
      return;
    }
    if (path === "/school/staff" && request.method() === "GET") {
      await route.fulfill({ json: { staff: [{
        id: 702, principal_id: 702, school_id: 10, username: "teacher.report",
        employee_code: "T-702", full_name: "=1+1 Report Teacher", designation: "Teacher",
        employment_status: "active", profile_complete: true, status: "active",
        must_change_password: false,
      }] } });
      return;
    }
    if (path === "/school/staff-attendance/month" && request.method() === "GET") {
      const month = url.searchParams.get("month") ?? "2026-11";
      requestedMonth = month;
      const limit = Number(url.searchParams.get("limit") ?? 50);
      const offset = Number(url.searchParams.get("offset") ?? 0);
      const allRows = Array.from({ length: 101 }, (_, index) => ({
        staff_principal_id: 702 + index,
        employee_code: "T-" + (702 + index),
        full_name: index === 0 ? "=1+1 Report Teacher" : index === 100 ? "Final Report Teacher" : "Report Teacher " + index,
        designation: "Teacher", present_days: index === 0 ? 2 : 1, absent_days: index === 0 ? 1 : 0,
        late_days: 0, half_days: index === 0 ? 1 : 0,
        records: index === 0 ? [
          { id: 1, date: month + "-03", status: "present", remarks: "=1+1" },
          { id: 2, date: month + "-04", status: "absent", remarks: "Approved medical leave is separate" },
          { id: 3, date: month + "-05", status: "half_day", remarks: null },
        ] : [],
      }));
      const payload = { month, data: allRows.slice(offset, offset + limit) };
      const omitPagination = url.searchParams.get("limit") === "50" && omitAttendancePaginationForExport;
      await route.fulfill({ json: omitPagination ? payload : { ...payload, pagination: { limit, offset, total: allRows.length } } });
      return;
    }
    if (path === "/school/staff-leave/types" && request.method() === "GET") {
      await route.fulfill({ json: { data: [{ id: 4, code: "CL", name: "Casual Leave", is_active: true }] } });
      return;
    }
    if (path === "/school/staff-leave/requests" && request.method() === "GET") {
      const page = Number(url.searchParams.get("page") ?? 1);
      const pageSize = Number(url.searchParams.get("page_size") ?? 100);
      await route.fulfill({ json: { data: [{
        id: 81, staff_principal_id: 702, employee_code: "T-702", staff_name: "Report Teacher",
        leave_type_id: 4, leave_type_name: "Medical Leave", start_date: "2026-11-04",
        end_date: "2026-11-04", duration_type: "full_day", reason: "Medical appointment",
        status: "approved", created_at: "2026-11-01T09:00:00Z",
      }], pagination: { page, page_size: pageSize, total: 1 } } });
      return;
    }
    if (path === "/school/holidays/academic-years" && request.method() === "GET") {
      await route.fulfill({ json: { data: [{
        id: 2026, name: "2026-2027", starts_on: "2026-04-01", ends_on: "2027-03-31",
        status: "active", is_current: true,
      }] } });
      return;
    }
    if (path === "/school/holidays" && request.method() === "GET") {
      await route.fulfill({ json: { data: [{
        id: 91, academic_year_id: 2026, holiday_date: "2026-11-14",
        start_date: "2026-11-14", end_date: "2026-11-14",
        category: "religious_festival", name: "Children's Day", description: null, is_active: true,
      }] } });
      return;
    }

    await route.fulfill({ status: 404, json: { message: `No fixture for staff monthly report: ${request.method()} ${path}` } });
  });

  await page.setViewportSize({ width: 1440, height: 900 });
  await page.goto("/");
  await page.getByLabel("Username").fill("staff-report-admin");
  await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button", { name: /Continue/ }).click();
  await page.getByRole("navigation", { name: "Main navigation" }).getByRole("button", { name: "Staff", exact: true }).click();
  await page.getByRole("button", { name: "Attendance", exact: true }).click();
  await page.getByRole("button", { name: "Switch to monthly summary", exact: true }).click();
  const monthPicker = page.getByRole("button", { name: "Attendance month" });
  await monthPicker.click();
  const monthCalendar = page.getByRole("dialog", { name: "Choose attendance month" });
  await monthCalendar.getByRole("button", { name: "Choose year" }).click();
  await monthCalendar.getByRole("button", { name: "2026", exact: true }).click();
  await monthCalendar.getByRole("button", { name: "Choose month" }).click();
  await monthCalendar.getByRole("button", { name: "Nov", exact: true }).click();

  await expect.poll(() => requestedMonth).toBe("2026-11");
  const month = requestedMonth;
  const downloadPromise = page.waitForEvent("download");
  await page.getByRole("button", { name: "Download complete monthly report" }).click();
  const download = await downloadPromise;

  expect(download.suggestedFilename()).toBe(`staff-attendance-${month}.csv`);
  const filePath = await download.path();
  expect(filePath).toBeTruthy();
  const csv = await readFile(filePath!, "utf8");
  expect(csv).toContain("Attendance summary");
  expect(csv).toContain("Report Teacher");
  expect(csv).toContain("Final Report Teacher");
  expect(csv).toContain("T-802");
  expect(csv).toContain("Attendance entry");
  expect(csv).toContain("'=1+1 Report Teacher");
  expect(csv).toContain("Approved leave");
  expect(csv).toContain("Medical Leave");
  expect(csv).toContain("School holiday");
  expect(csv).toContain("Children's Day");

  // Missing pagination metadata must never be mistaken for a complete export.
  omitAttendancePaginationForExport = true;
  const missingMetadataDownload = page.waitForEvent("download", { timeout: 1000 }).catch(() => null);
  await page.getByRole("button", { name: "Download complete monthly report" }).click();
  await expect(page.getByText("The complete monthly report could not be verified.", { exact: false })).toBeVisible();
  expect(await missingMetadataDownload).toBeNull();
});
