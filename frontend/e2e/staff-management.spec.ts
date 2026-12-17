import { readFile } from "node:fs/promises";
import { expect, test, type Locator, type Page, type Route } from "@playwright/test";
import { schoolDateValue } from "../src/shared/date/schoolDate";

function schoolDateOffset(days: number) {
  const [year, month, day] = schoolDateValue().split("-").map(Number);
  const date = new Date(year, month - 1, day, 12);
  date.setDate(date.getDate() + days);
  return date;
}

function schoolDateLabel(date: Date) {
  // Match Chromium's default en-US locale; Node may use the host OS locale.
  return date.toLocaleDateString("en-US", {
    weekday: "long", month: "long", day: "numeric", year: "numeric",
  });
}

function schoolDateISO(date: Date) {
  const pad = (value: number) => String(value).padStart(2, "0");
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
}

async function chooseStaffSelect(scope: Page, ariaLabel: string, optionLabel: string) {
  if (ariaLabel.startsWith("Filter leave requests") && !(await scope.getByLabel(ariaLabel).isVisible())) {
    const advanced = scope.getByRole("button", { name: /Advanced filters/ });
    if (await advanced.getAttribute("aria-expanded") !== "true") await advanced.click();
  }
  const trigger = scope.getByRole("button", { name: ariaLabel });
  await trigger.click();
  await scope.locator(".app-select-popup").getByRole("option", { name: optionLabel, exact: true }).click();
  return trigger;
}

async function chooseStaffStatus(scope: Locator, staffName: string, statusLabel: string) {
  await scope.getByRole("button", { name: `${statusLabel} for ${staffName}` }).click();
}

async function expectTransitionedSemanticStatusColor(locator: Locator, token: "--color-success" | "--color-danger" | "--color-info") {
  const expected = await locator.evaluate((element, colorToken) => {
    const probe = document.createElement("span");
    probe.style.color = `var(${colorToken})`;
    element.append(probe);
    const value = getComputedStyle(probe).color;
    probe.remove();
    return value;
  }, token);
  // Attendance status buttons have a deliberate color transition. Wait for the final
  // semantic token instead of sampling an intermediate frame immediately after the click.
  await expect(locator).toHaveCSS("border-top-color", expected);
  await expect(locator).toHaveCSS("color", expected);
}

async function expectTokenTextColor(locator: Locator, token: "--color-text-muted" | "--color-warning") {
  // Compare computed colors inside the browser: Chromium may serialize equivalent
  // colors as color(srgb ...) rather than rgb(...), which Playwright string matching
  // treats as different even when both values are identical.
  await expect.poll(() => locator.evaluate((element, colorToken) => {
    const probe = document.createElement("span");
    probe.style.color = `var(${colorToken})`;
    element.append(probe);
    const expected = getComputedStyle(probe).color;
    probe.remove();
    return getComputedStyle(element).color === expected;
  }, token)).toBe(true);
}

async function chooseCalendarDate(calendar: Locator, date: Date) {
  const targetMonth = date.getFullYear() * 12 + date.getMonth();
  while (true) {
    const monthLabel = await calendar.getByRole("button", { name: "Choose month" }).innerText();
    const yearLabel = Number(await calendar.getByRole("button", { name: "Choose year" }).innerText());
    const visibleMonth = yearLabel * 12 + new Date(`${monthLabel} 1, ${yearLabel}`).getMonth();
    if (visibleMonth === targetMonth) break;
    await calendar.getByRole("button", { name: visibleMonth < targetMonth ? "Next month" : "Previous month" }).click();
  }
  const day = calendar.getByRole("button", { name: schoolDateLabel(date) });
  await expect(day).toBeVisible();
  await day.click();
}

async function openLeaveRequestRowMenu(page: Page, staffName: string) {
  const row = page.getByRole("row").filter({ hasText: staffName });
  await expect(row).toBeVisible();
  await row.locator(".staff-leave-row-menu > summary").click();
  return row;
}

async function openLeaveRequestDetails(page: Page, staffName: string) {
  const row = await openLeaveRequestRowMenu(page, staffName);
  await row.getByRole("button", { name: "See more details" }).click();
  return page.getByRole("dialog", { name: "Request overview" });
}

async function chooseDatePickerValue(scope: Locator, ariaLabel: string, value: string) {
  const advanced = scope.getByRole("button", { name: /Advanced filters/ });
  const modalIsOpen = await scope.locator(".app-modal-backdrop:visible").count() > 0;
  if (!modalIsOpen && await advanced.count() && await advanced.getAttribute("aria-expanded") !== "true") await advanced.click();
  const [year, month, day] = value.split("-").map(Number);
  await scope.getByRole("button", { name: ariaLabel }).click();
  const calendar = scope.getByRole("dialog", { name: `Choose ${ariaLabel.toLowerCase()}` });
  await calendar.getByRole("button", { name: "Choose year" }).click();
  while (true) {
    const range = await calendar.locator(".app-date-header strong").innerText();
    const [first, last] = range.split("–").map(Number);
    if (year < first) {
      await calendar.getByRole("button", { name: "Previous decade" }).click();
      await expect(calendar.locator(".app-date-header strong")).toHaveText(/\d{4}–\d{4}/);
    } else if (year > last) {
      await calendar.getByRole("button", { name: "Next decade" }).click();
      await expect(calendar.locator(".app-date-header strong")).toHaveText(/\d{4}–\d{4}/);
    } else break;
  }
  await calendar.locator(".app-date-year-grid button").filter({ hasText: new RegExp(`^${year}$`) }).click();
  await calendar.getByRole("button", { name: "Choose month" }).click();
  const monthDate = new Date(year, month - 1, 1, 12);
  await calendar.locator(".app-date-month-grid button").filter({ hasText: monthDate.toLocaleDateString(undefined, { month: "short" }) }).click();
  const selectedDate = new Date(year, month - 1, day, 12);
  await calendar.getByRole("button", { name: schoolDateLabel(selectedDate) }).click();
}

async function chooseMonthPickerValue(scope: Locator, ariaLabel: string, value: string) {
  const [year, month] = value.split("-").map(Number);
  await scope.getByRole("button", { name: ariaLabel }).click();
  const calendar = scope.getByRole("dialog", { name: "Choose " + ariaLabel.toLowerCase() });
  await calendar.getByRole("button", { name: "Choose year" }).click();
  while (true) {
    const range = await calendar.locator(".app-date-header strong").innerText();
    const [first, last] = range.split("–").map(Number);
    if (year < first) await calendar.getByRole("button", { name: "Previous decade" }).click();
    else if (year > last) await calendar.getByRole("button", { name: "Next decade" }).click();
    else break;
  }
  await calendar.locator(".app-date-year-grid button").filter({ hasText: new RegExp("^" + year + "$") }).click();
  await calendar.getByRole("button", { name: "Choose month" }).click();
  const monthLabel = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"][month - 1];
  await calendar.locator(".app-date-month-grid button").filter({ hasText: new RegExp("^" + monthLabel + "$") }).click();
}

const staffUser = {
  principal_id: 101,
  principal_type: "staff",
  status: "active",
  school_id: 10,
  school_timezone: "Asia/Kolkata",
  school_timezone_configured: true,
};

async function switchStaffAttendanceView(page: Page, target: "daily" | "monthly") {
  const toggle = page.locator(".staff-attendance-view-toggle button");
  const destination = target === "daily" ? "Daily register" : "Monthly summary";
  if ((await toggle.textContent())?.trim() === destination) await toggle.click();
}

async function signInAndOpenStaff(page: Page, staffRows: Array<Record<string, unknown>>, onStaffMutation?: (path: string, route: Route) => Promise<void>, permissions = ["users.read", "users.create", "users.update"], onStaffRecordMutation?: (collection: string, route: Route) => Promise<void>, leaveRequestRows?: Array<Record<string, unknown>>, staffRecordRows?: Record<"qualifications" | "certifications" | "experience", Array<Record<string, unknown>>>, onStaffCredentialDecision?: (collection: "qualifications" | "certifications", recordID: number, route: Route) => Promise<void>, timezoneConfigured = true) {
  const staffRecords: Record<string, Array<Record<string, unknown>>> = staffRecordRows ?? { qualifications: [], certifications: [], experience: [] };
  const leaveTypes: Array<Record<string, unknown>> = [
    { id: 1, code: "CL", name: "Casual Leave", is_paid: true, requires_approval: true, is_active: true },
    { id: 2, code: "SL", name: "Sick / Medical Leave", is_paid: true, requires_approval: true, is_active: true },
    { id: 3, code: "EL", name: "Earned Leave", is_paid: true, requires_approval: true, is_active: true },
    { id: 4, code: "SCL", name: "Special Casual Leave", is_paid: true, requires_approval: true, is_active: true },
    { id: 5, code: "CO", name: "Compensatory Off", is_paid: true, requires_approval: true, is_active: true },
    { id: 6, code: "ML", name: "Maternity Leave", is_paid: true, requires_approval: true, is_active: true },
    { id: 7, code: "PL", name: "Paternity Leave", is_paid: true, requires_approval: true, is_active: true },
    { id: 8, code: "CCL", name: "Child Care Leave", is_paid: true, requires_approval: true, is_active: true },
    { id: 9, code: "DL", name: "Duty Leave", is_paid: true, requires_approval: true, is_active: true },
    { id: 10, code: "OL", name: "Other Leave", is_paid: true, requires_approval: true, is_active: true },
  ];
  const leaveRequests: Array<Record<string, unknown>> = leaveRequestRows ?? [{
    id: 21, staff_principal_id: 501, employee_code: "EMP-LEAVE-01", staff_name: "Leave Teacher",
    leave_type_id: 1, leave_type_name: "Casual Leave", start_date: schoolDateValue(), end_date: schoolDateValue(),
    duration_type: "full_day", reason: "Family commitment", status: "pending", created_at: "2026-11-21T00:00:00.000Z",
  }];
  const schoolHolidays: Array<Record<string, unknown>> = [{ id: 31, academic_year_id: 2026, start_date: schoolDateOffset(2).toISOString().slice(0, 10), end_date: schoolDateOffset(2).toISOString().slice(0, 10), holiday_date: schoolDateOffset(2).toISOString().slice(0, 10), category: "school_closure_special", name: "School Foundation Day", description: "Annual school holiday", is_active: true }];
  const substitutions: Array<Record<string, unknown>> = [];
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
      await route.fulfill({ json: { access_token: "staff-e2e-token", token_type: "Bearer", principal: staffUser } });
      return;
    }
    if (path === "/auth/me") {
      await route.fulfill({
        json: {
          ...staffUser,
          school_timezone: timezoneConfigured ? staffUser.school_timezone : null,
          school_timezone_configured: timezoneConfigured,
          username: "staff-e2e-admin",
          permissions,
        },
      });
      return;
    }
    if (path === "/school/staff/summary" && method === "GET") {
      await route.fulfill({ json: { summary: {
        total: staffRows.length,
        active_employment: staffRows.filter(item => item.employment_status === "active").length,
        login_enabled: staffRows.filter(item => item.status === "active").length,
        profile_incomplete: staffRows.filter(item => item.profile_complete !== true).length,
        active_employment_disabled_login: staffRows.filter(item => item.employment_status === "active" && item.status !== "active").length,
        must_change_password: staffRows.filter(item => item.must_change_password === true).length,
        inactive_employment: staffRows.filter(item => item.employment_status === "inactive").length,
      } } });
      return;
    }
    const staffProfileMatch = path.match(/^\/school\/staff\/(\d+)$/);
    if (staffProfileMatch && method === "GET") {
      const profile = staffRows.find(item => Number(item.principal_id) === Number(staffProfileMatch[1]));
      if (!profile) {
        await route.fulfill({ status: 404, json: { message: "Staff profile not found" } });
        return;
      }
      await route.fulfill({ json: { staff: profile } });
      return;
    }
    if (path === "/school/staff" && method === "GET") {
      if (url.searchParams.has("limit")) {
        const limit = Number(url.searchParams.get("limit"));
        const offset = Number(url.searchParams.get("offset") ?? "0");
        const search = (url.searchParams.get("search") ?? "").toLowerCase();
        const staffType = url.searchParams.get("staff_type") ?? "";
        const employment = url.searchParams.get("employment_status") ?? "";
        const account = url.searchParams.get("account_status") ?? "";
        const profile = url.searchParams.get("profile_status") ?? "";
        const matching = staffRows.filter(item =>
          (!search || [item.username, item.full_name, item.employee_code, item.designation, item.mobile_number].some(value => String(value ?? "").toLowerCase().includes(search))) &&
          (!staffType || (staffType === "unclassified" ? (!item.staff_type || item.staff_type === "") : item.staff_type === staffType)) &&
          (!employment || item.employment_status === employment) &&
          (!account || (account === "enabled" ? item.status === "active" : item.status !== "active")) &&
          (!profile || (profile === "complete" ? item.profile_complete === true : item.profile_complete !== true))
        );
        await route.fulfill({ json: { staff: matching.slice(offset, offset + limit), total: matching.length, limit, offset } });
      } else {
        await route.fulfill({ json: { staff: staffRows } });
      }
      return;
    }
    if (path === "/school/staff-attendance" && method === "GET") {
      await route.fulfill({ json: { date: url.searchParams.get("date") ?? schoolDateValue(), data: [] } });
      return;
    }
    if (path === "/school/staff-attendance/month" && method === "GET") {
      const limit = Number(url.searchParams.get("limit") ?? 50);
      const offset = Number(url.searchParams.get("offset") ?? 0);
      const data = [{ staff_principal_id: 501, employee_code: "EMP-ACTIVE", full_name: "Active Teacher", designation: "Mathematics Teacher", present_days: 18, absent_days: 1, late_days: 2, half_days: 0, leave_days: 0, records: [] }];
      await route.fulfill({ json: { month: url.searchParams.get("month"), data: data.slice(offset, offset + limit), pagination: { limit, offset, total: data.length } } });
      return;
    }
    if (path === "/school/staff-leave/types" && method === "GET") {
      await route.fulfill({ json: { data: leaveTypes } });
      return;
    }
    if (path === "/school/staff-leave/types" && method === "POST") {
      const payload = request.postDataJSON() as Record<string, unknown>;
      const saved = { ...payload, id: leaveTypes.length + 1 };
      leaveTypes.push(saved);
      await route.fulfill({ json: { data: saved } });
      return;
    }
    const leaveTypeUpdate = path.match(/^\/school\/staff-leave\/types\/(\d+)$/);
    if (leaveTypeUpdate && method === "PATCH") {
      const target = leaveTypes.find(item => item.id === Number(leaveTypeUpdate[1]));
      if (!target) { await route.fulfill({ status: 404, json: { message: "Leave type not found" } }); return; }
      Object.assign(target, request.postDataJSON() as Record<string, unknown>);
      await route.fulfill({ json: { data: target } });
      return;
    }
    if (path === "/school/staff-leave/requests" && method === "GET") {
      const status = url.searchParams.get("status") ?? "";
      const staffID = Number(url.searchParams.get("staff_principal_id") ?? 0);
      const leaveTypeID = Number(url.searchParams.get("leave_type_id") ?? 0);
      const search = (url.searchParams.get("search") ?? "").trim().toLowerCase();
      const fromDate = url.searchParams.get("from_date") ?? "";
      const toDate = url.searchParams.get("to_date") ?? "";
      const matching = leaveRequests.filter(item => {
        const startsOn = String(item.start_date ?? "");
        const endsOn = String(item.end_date ?? "");
        const overlapsDateRange = (!fromDate || endsOn >= fromDate) && (!toDate || startsOn <= toDate);
        const matchesSearch = !search || [item.staff_name, item.employee_code, item.leave_type_name, item.reason]
          .some(value => String(value ?? "").toLowerCase().includes(search));
        return (!status || item.status === status) && (!staffID || item.staff_principal_id === staffID) &&
          (!leaveTypeID || item.leave_type_id === leaveTypeID) && overlapsDateRange && matchesSearch;
      }).sort((a, b) => String(b.created_at ?? "").localeCompare(String(a.created_at ?? "")) || Number(b.id) - Number(a.id));
      const page = Number(url.searchParams.get("page") ?? 1);
      const pageSize = Number(url.searchParams.get("page_size") ?? 50);
      const data = matching.slice((page - 1) * pageSize, page * pageSize);
      await route.fulfill({ json: { data, pagination: { page, page_size: pageSize, total: matching.length } } });
      return;
    }
    if (path === "/school/staff-leave/requests" && method === "POST") {
      const payload = request.postDataJSON() as Record<string, unknown>;
      const staff = staffRows.find(item => item.principal_id === payload.staff_principal_id) ?? {};
      const type = leaveTypes.find(item => item.id === payload.leave_type_id) ?? {};
      const saved = { ...payload, id: leaveRequests.length + 22, staff_name: staff.full_name, employee_code: staff.employee_code, leave_type_name: type.name, status: "pending", created_at: "2026-11-22T00:00:00.000Z" };
      leaveRequests.push(saved);
      await route.fulfill({ status: 201, json: { data: saved } });
      return;
    }
    const leaveDecision = path.match(/^\/school\/staff-leave\/requests\/(\d+)\/(approve|reject)$/);
    if (leaveDecision && method === "POST") {
      const target = leaveRequests.find(item => item.id === Number(leaveDecision[1]));
      if (!target) { await route.fulfill({ status: 404, json: { message: "Request not found" } }); return; }
      const payload = request.postDataJSON() as Record<string, unknown>;
      target.status = leaveDecision[2] === "approve" ? "approved" : "rejected";
      target.decision_comment = payload.comment ?? null;
      target.decided_by_username = "staff-e2e-admin";
      target.decided_at = "2026-12-01T10:00:00.000Z";
      await route.fulfill({ json: { message: "Decision saved" } });
      return;
    }
    const leaveCancel = path.match(/^\/school\/staff-leave\/requests\/(\d+)\/cancel$/);
    if (leaveCancel && method === "POST") {
      const target = leaveRequests.find(item => item.id === Number(leaveCancel[1]));
      if (target) target.status = "cancelled";
      await route.fulfill({ json: { message: "Request cancelled" } });
      return;
    }
    if (path === "/school/staff-substitutions/uncovered" && method === "GET") {
      const page = Number(url.searchParams.get("page") ?? 1);
      const pageSize = Number(url.searchParams.get("page_size") ?? 50);
      await route.fulfill({ json: {
        uncovered_periods: [],
        pagination: { page, page_size: pageSize, total: 0 },
      } });
      return;
    }
    if (path === "/school/staff-substitutions/eligible-candidates" && method === "GET") {
      const candidates = staffRows.filter(item => item.principal_id !== 501 && item.employment_status === "active" && item.status === "active").map(item => ({
        principal_id: item.principal_id, full_name: item.full_name, designation: item.designation ?? "Teacher",
        daily_cover_count: 0, weekly_cover_count: 1,
      }));
      await route.fulfill({ json: { candidates } });
      return;
    }
    if (path === "/school/staff-substitutions" && method === "GET") {
      const from = url.searchParams.get("from_date") ?? "";
      const to = url.searchParams.get("to_date") ?? "";
      const staffID = Number(url.searchParams.get("staff_principal_id") ?? 0);
      const matching = substitutions.filter(item => String(item.cover_date) >= from && String(item.cover_date) <= to &&
        (!staffID || item.original_teacher_principal_id === staffID || item.substitute_teacher_principal_id === staffID));
      const page = Number(url.searchParams.get("page") ?? 1);
      const pageSize = Number(url.searchParams.get("page_size") ?? 50);
      const data = matching.slice((page - 1) * pageSize, page * pageSize);
      await route.fulfill({ json: { substitutions: data, pagination: { page, page_size: pageSize, total: matching.length } } });
      return;
    }
    if (path === "/school/staff-substitutions" && method === "POST") {
      const payload = request.postDataJSON() as Record<string, unknown>;
      const original = staffRows.find(item => item.principal_id === payload.original_teacher_principal_id) ?? {};
      const substitute = staffRows.find(item => item.principal_id === payload.substitute_teacher_principal_id) ?? {};
      const saved = {
        ...payload, id: substitutions.length + 91, status: "active",
        original_teacher_name: original.full_name ?? "Original Teacher",
        substitute_teacher_name: substitute.full_name ?? "Substitute Teacher",
        section_name: "A", class_name: "Class 6", subject_name: "Mathematics",
        period_number: 2, period_name: "Period 2", starts_at: "09:40", ends_at: "10:20", room: "Room 12",
        created_by_principal_id: staffUser.principal_id, created_at: "2026-11-22T00:00:00.000Z",
      };
      substitutions.push(saved);
      await route.fulfill({ status: 201, json: { substitution: saved } });
      return;
    }
    const substitutionReplace = path.match(/^\/school\/staff-substitutions\/(\d+)\/replace$/);
    if (substitutionReplace && method === "POST") {
      const target = substitutions.find(item => item.id === Number(substitutionReplace[1]));
      if (!target) { await route.fulfill({ status: 404, json: { message: "Substitution not found" } }); return; }
      target.status = "cancelled";
      target.cancelled_by_principal_id = staffUser.principal_id;
      target.cancelled_at = "2026-11-22T00:04:00.000Z";
      const payload = request.postDataJSON() as Record<string, unknown>;
      const substitute = staffRows.find(item => item.principal_id === payload.substitute_teacher_principal_id) ?? {};
      const saved = { ...target, id: substitutions.length + 91, status: "active",
        substitute_teacher_principal_id: payload.substitute_teacher_principal_id,
        substitute_teacher_name: substitute.full_name ?? "Replacement Teacher",
        reason: payload.reason, cancelled_by_principal_id: null, cancelled_at: null };
      substitutions.push(saved);
      await route.fulfill({ status: 201, json: { substitution: saved } });
      return;
    }
    const substitutionCancel = path.match(/^\/school\/staff-substitutions\/(\d+)\/cancel$/);
    if (substitutionCancel && method === "POST") {
      const target = substitutions.find(item => item.id === Number(substitutionCancel[1]));
      if (!target) { await route.fulfill({ status: 404, json: { message: "Substitution not found" } }); return; }
      target.status = "cancelled";
      target.cancelled_by_principal_id = staffUser.principal_id;
      target.cancelled_at = "2026-11-22T00:05:00.000Z";
      await route.fulfill({ json: { message: "Substitution cancelled" } });
      return;
    }
    if (path === "/school/timetable/operational-workload-report" && method === "GET") {
      const workloads = staffRows.flatMap((item) => {
        const base = {
          teacher_principal_id: item.principal_id,
          teacher_name: item.full_name ?? item.username,
          employee_code: item.employee_code ?? "EMP",
          designation: item.principal_id === 501 ? '   =HYPERLINK("x")' : item.designation ?? "Teacher",
          employment_status: item.employment_status ?? "active",
          login_status: item.status ?? "active",
        };
        if (item.principal_id !== 501) {
          return [{ ...base, day_of_week: 0, scheduled_periods: 0, distinct_sections: 0, distinct_subjects: 0, first_period: null, last_period: null }];
        }
        return [
          { ...base, day_of_week: 1, scheduled_periods: 4, distinct_sections: 2, distinct_subjects: 2, first_period: 1, last_period: 4 },
          { ...base, day_of_week: 3, scheduled_periods: 2, distinct_sections: 1, distinct_subjects: 1, first_period: 2, last_period: 3 },
        ];
      });
      await route.fulfill({ json: { workloads } });
      return;
    }
    if (path === "/school/teacher-assignments" && method === "GET") {
      await route.fulfill({ json: { assignments: [
        { id: 71, academic_year_id: 2026, section_id: 301, section_name: "A", class_name: "Class 6", subject_id: 9, subject_name: "Mathematics", teacher_principal_id: 501, teacher_username: "teacher.active", assigned_at: "2026-04-01T00:00:00.000Z", effective_from: "2026-04-01", effective_to: null, revoked_at: null },
        { id: 72, academic_year_id: 2026, section_id: 302, section_name: "B", class_name: "Class 7", subject_id: 10, subject_name: "Science", teacher_principal_id: 501, teacher_username: "teacher.active", assigned_at: "2026-04-01T00:00:00.000Z", effective_from: "2026-04-01", effective_to: null, revoked_at: "2026-06-01T00:00:00.000Z" },
      ] } });
      return;
    }
    if (path === "/school/class-incharge-assignments" && method === "GET") {
      await route.fulfill({ json: { assignments: [
        { id: 73, academic_year_id: 2026, section_id: 301, section_name: "A", class_name: "Class 6", teacher_principal_id: 501, teacher_username: "teacher.active", assigned_at: "2026-04-01T00:00:00.000Z", effective_from: "2026-04-01", effective_to: null, revoked_at: null },
      ] } });
      return;
    }
    if (path === "/school/timetable/current-year" && method === "GET") {
      await route.fulfill({ json: { academic_year: { id: 2026, name: "2026–27", starts_on: "2026-04-01", ends_on: "2027-03-31", status: "active", is_current: true } } });
      return;
    }
    if (path === "/school/timetable/operational-week" && method === "GET") {
      const entry = {
        id: 81, school_id: 10, academic_year_id: 2026, section_id: 301, section_name: "A", class_name: "Class 6",
        subject_id: 9, subject_name: "Mathematics", teacher_principal_id: 501, teacher_username: "teacher.workload",
        teacher_subject_assignment_id: 12, period_id: 4, period_number: 2, period_name: "Period 2",
        starts_at: "09:40", ends_at: "10:20", day_of_week: 1, room: "Room 12", effective_date: "2026-12-14",
      };
      const periods = [1,2,3,4,5].map(day => ({ id: 4, school_id: 10, academic_year_id: 2026, period_number: 2, name: "Period 2", starts_at: "09:40", ends_at: "10:20", is_break: false, day_of_week: day, effective_date: "2026-12-14" }));
      await route.fulfill({ json: { timetable: { week_start: "2026-12-14", periods, entries: [entry], has_published_timetable: true } } });
      return;
    }
    if (path === "/school/timetable/periods" && method === "GET") {
      await route.fulfill({ json: { periods: [{ id: 4, school_id: 10, academic_year_id: 2026, period_number: 2, name: "Period 2", starts_at: "09:40", ends_at: "10:20", is_break: false }] } });
      return;
    }
    if (path === "/school/timetable/entries" && method === "GET") {
      const teacherFilter = url.searchParams.get("teacher_principal_id");
      if (teacherFilter && teacherFilter !== "501") {
        await route.fulfill({ status: 400, json: { message: "A teacher-specific filter is required." } });
        return;
      }
      await route.fulfill({ json: { entries: [{
        id: 81, school_id: 10, academic_year_id: 2026, section_id: 301, section_name: "A", class_name: "Class 6",
        subject_id: 9, subject_name: "Mathematics", teacher_principal_id: 501, teacher_username: "teacher.workload",
        teacher_subject_assignment_id: 12, period_id: 4, period_number: 2, period_name: "Period 2",
        starts_at: "09:40", ends_at: "10:20", day_of_week: 1, room: "Room 12",
      }] } });
      return;
    }
    if (path === "/school/timetable/substitution-lesson-options" && method === "GET") {
      const search = (url.searchParams.get("search") ?? "").toLowerCase();
      const lessons = [{
        id: 81, school_id: 10, academic_year_id: 2026, section_id: 301, section_name: "A", class_name: "Class 6",
        subject_id: 9, subject_name: "Mathematics", teacher_principal_id: 501, teacher_username: "teacher.workload",
        teacher_subject_assignment_id: 12, period_id: 4, period_number: 2, period_name: "Period 2",
        starts_at: "09:40", ends_at: "10:20", day_of_week: 1, room: "Room 12",
      }];
      const matching = lessons.filter(item => !search || [item.class_name,item.section_name,item.subject_name,item.teacher_username].join(" ").toLowerCase().includes(search));
      const pageNumber = Number(url.searchParams.get("page") ?? 1);
      const pageSize = Number(url.searchParams.get("page_size") ?? 50);
      await route.fulfill({ json: { entries: matching.slice((pageNumber-1)*pageSize,pageNumber*pageSize), pagination: { page: pageNumber, page_size: pageSize, total: matching.length } } });
      return;
    }
    if (path === "/school/holidays/academic-years" && method === "GET") {
      await route.fulfill({ json: { data: [{ id: 2026, name: "2026–27", starts_on: "2026-01-01", ends_on: "2027-12-31", status: "active", is_current: true }] } });
      return;
    }
    if (path === "/school/holidays" && method === "GET") {
      const includeInactive = url.searchParams.get("include_inactive") === "true";
      await route.fulfill({ json: { data: includeInactive ? schoolHolidays : schoolHolidays.filter(item => item.is_active === true) } });
      return;
    }
    const holidayUpdate = path.match(/^\/school\/holidays\/(\d+)$/);
    if (holidayUpdate && method === "PATCH") {
      const target = schoolHolidays.find(item => item.id === Number(holidayUpdate[1]));
      if (!target) { await route.fulfill({ status: 404, json: { message: "Holiday not found" } }); return; }
      Object.assign(target, request.postDataJSON() as Record<string, unknown>);
      await route.fulfill({ json: { data: target } });
      return;
    }
    if (path === "/school/holidays" && method === "POST") {
      const payload = request.postDataJSON() as Record<string, unknown>;
      const saved = { ...payload, id: schoolHolidays.length + 32 };
      schoolHolidays.push(saved);
      await route.fulfill({ json: { data: saved } });
      return;
    }

    const staffCredentialVerificationMatch = path.match(/^\/school\/staff\/(\d+)\/(qualifications|certifications)\/(\d+)\/verification$/);
    if (staffCredentialVerificationMatch && method === "POST") {
      const collection = staffCredentialVerificationMatch[2] as "qualifications" | "certifications";
      const recordID = Number(staffCredentialVerificationMatch[3]);
      if (onStaffCredentialDecision) {
        await onStaffCredentialDecision(collection, recordID, route);
        return;
      }
      const index = staffRecords[collection].findIndex(item => Number(item.id) === recordID);
      if (index < 0) { await route.fulfill({ status: 404, json: { message: "Credential not found" } }); return; }
      const payload = request.postDataJSON() as {status:"verified"|"rejected";note?:string};
      const saved = { ...staffRecords[collection][index], verification_status: payload.status, verification_notes: payload.note ?? "", verified_by_principal_id: 9001, verified_at: "2026-11-28T10:00:00.000Z" };
      staffRecords[collection][index] = saved;
      const singular = collection === "qualifications" ? "qualification" : "certification";
      await route.fulfill({ json: { [singular]: saved } });
      return;
    }
    const staffRecordMatch = path.match(/^\/school\/staff\/(\d+)\/(qualifications|certifications|experience)(?:\/(\d+))?$/);
    if (staffRecordMatch) {
      const principalID = Number(staffRecordMatch[1]);
      const collection = staffRecordMatch[2];
      if (method === "GET") {
        await route.fulfill({ json: { [collection]: staffRecords[collection] } });
        return;
      }
      if (method === "POST") {
        if (onStaffRecordMutation) {
          await onStaffRecordMutation(collection, route);
          return;
        }
        const payload = request.postDataJSON() as Record<string, unknown>;
        const saved = { ...payload, id: staffRecords[collection].length + 1, staff_principal_id: principalID, verification_status: "pending", created_at: "2026-11-21T00:00:00.000Z", updated_at: "2026-11-21T00:00:00.000Z" };
        staffRecords[collection].push(saved);
        const singular = collection === "qualifications" ? "qualification" : collection === "certifications" ? "certification" : "experience";
        await route.fulfill({ status: 201, json: { [singular]: saved } });
        return;
      }
      if (method === "PATCH" && staffRecordMatch[3]) {
        if (onStaffRecordMutation) {
          await onStaffRecordMutation(collection, route);
          return;
        }
        const payload = request.postDataJSON() as Record<string, unknown>;
        const recordID = Number(staffRecordMatch[3]);
        const index = staffRecords[collection].findIndex(item => item.id === recordID);
        if (index < 0) { await route.fulfill({ status: 404, json: { message: "Record not found" } }); return; }
        const saved = { ...staffRecords[collection][index], ...payload, updated_at: "2026-11-21T01:00:00.000Z" };
        staffRecords[collection][index] = saved;
        const singular = collection === "qualifications" ? "qualification" : collection === "certifications" ? "certification" : "experience";
        await route.fulfill({ status: 200, json: { [singular]: saved } });
        return;
      }
    }
    if (onStaffMutation && (path === "/school/staff" && method === "POST" || /^\/school\/staff\/\d+$/.test(path) && method === "PATCH")) {
      await onStaffMutation(path, route);
      return;
    }
    await route.fulfill({ status: 404, json: { message: `Unmocked E2E API request: ${method} ${path}` } });
  });

  await page.goto("/");
  await page.getByLabel("Username").fill("staff-e2e-admin");
  await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button", { name: /Continue/ }).click();
  await page.getByRole("navigation", { name: "Main navigation" }).getByRole("button", { name: /^(Staff|My Workload)$/ }).click();
}

test("teacher-only timetable access opens a personal My Workload workspace", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 501, school_id: 10, username: "teacher.workload",
    employee_code: "EMP-WL-01", full_name: "Workload Teacher", designation: "Science Teacher",
    staff_type: "teaching", mobile_number: "9876543218", employment_status: "active",
    profile_complete: true, status: "active", must_change_password: false,
  }];
  await signInAndOpenStaff(page, rows, undefined, ["timetable.read"]);

  await expect(page.locator("button.nav-item").filter({ hasText: /^My Workload$/ })).toBeVisible();
  await expect(page.getByRole("heading", { name: "My Workload", exact: true }).first()).toBeVisible();
  await expect(page.getByRole("heading", { name: "My Workload" })).toHaveCount(2);
  await expect(page.getByText("My weekly periods")).toBeVisible();
  await expect(page.getByText("Days with lessons")).toBeVisible();
  await expect(page.getByLabel("Search workload report staff")).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Export my workload CSV" })).toBeVisible();
  await expect(page.getByText("Staff profiles")).toHaveCount(0);
  await expect(page.getByText("Teachers with scheduled lessons")).toHaveCount(0);
});

test("staff workspace opens on a real-data overview and hides permission-gated or later-phase tabs", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [
    {
      id: 1, principal_id: 111, school_id: 10, username: "teacher.overview",
      employee_code: "EMP-OV-01", full_name: "Overview Teacher", designation: "Teacher",
      mobile_number: "9876543210", employment_status: "active", profile_complete: true,
      status: "disabled", must_change_password: true, created_at: "2026-04-01T00:00:00.000Z",
    },
    {
      id: 2, principal_id: 112, school_id: 10, username: "staff.incomplete",
      employee_code: "EMP-OV-02", full_name: "Incomplete Profile", designation: "Office Assistant",
      mobile_number: "9876543211", employment_status: "inactive", profile_complete: false,
      status: "disabled", must_change_password: false, created_at: "2026-04-02T00:00:00.000Z",
    },
  ];
  const unboundedStaffListRequests: string[] = [];
  page.on("request", request => {
    const url = new URL(request.url());
    if (url.pathname === "/api/school/staff" && request.method() === "GET" && !url.searchParams.has("limit")) {
      unboundedStaffListRequests.push(request.url());
    }
  });
  await signInAndOpenStaff(page, rows);
  await expect(page.getByRole("heading", { name: "Staff Management" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "People at a glance" })).toBeVisible();
  await expect(page.getByText("Total staff")).toBeVisible();
  const overviewCards = page.locator(".staff-overview-cards article");
  await expect(overviewCards.nth(0).locator(".staff-overview-card-icon svg")).toBeVisible();
  await expect(page.locator(".staff-overview-lower .staff-overview-panel").first()).toContainText("Account readiness");
  await expect(overviewCards.nth(0).locator("strong")).toHaveText("2");
  await expect(overviewCards.nth(1).locator("strong")).toHaveText("1");
  await expect(overviewCards.nth(2).locator("strong")).toHaveText("0");
  await expect(overviewCards.nth(3).locator("strong")).toHaveText("1");
  await expect(overviewCards.nth(0)).toHaveAttribute("data-status", "info");
  await expect(overviewCards.nth(1)).toHaveAttribute("data-status", "success");
  await expect(overviewCards.nth(2)).toHaveAttribute("data-status", "warning");
  await expect(overviewCards.nth(3)).toHaveAttribute("data-status", "warning");
  await expect(overviewCards.nth(0)).toHaveClass(/is-info/);
  await expect(overviewCards.nth(1)).toHaveClass(/is-success/);
  await expect(overviewCards.nth(2)).toHaveClass(/is-warning/);
  await expect(overviewCards.nth(3)).toHaveClass(/is-warning/);
  const readiness = page.locator(".staff-readiness-list");
  await expect(readiness).toContainText("Active employees with disabled login");
  await expect(readiness.locator("li").nth(0).locator("strong")).toHaveText("1");
  await expect(readiness.locator("li").nth(1).locator("strong")).toHaveText("1");
  await expect(readiness.locator("li").nth(2).locator("strong")).toHaveText("1");
  await expect(readiness.locator("li").nth(0).locator("strong")).toHaveAttribute("data-status", "danger");
  await expect(readiness.locator("li").nth(1).locator("strong")).toHaveAttribute("data-status", "warning");
  await expect(readiness.locator("li").nth(2).locator("strong")).toHaveAttribute("data-status", "neutral");
  await expect(page.getByRole("button", { name: /Attendance/ })).toHaveCount(0);
  await expect(page.getByRole("button", { name: /Leave/ })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Reports", exact: true })).toBeEnabled();
  expect(unboundedStaffListRequests).toEqual([]);
  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await expect(page.getByText("1–2 of 2 staff members")).toBeVisible();
  expect(unboundedStaffListRequests).toEqual([]);
});


test("staff directory filters independently narrow staff type, employment, login account and profile completeness", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [
    { id: 1, principal_id: 611, school_id: 10, staff_type: "teaching", username: "active.enabled", employee_code: "EMP-F-01", full_name: "Active Enabled", designation: "Teacher", mobile_number: "9876543210", employment_status: "active", profile_complete: true, status: "active", must_change_password: false },
    { id: 2, principal_id: 612, school_id: 10, staff_type: "teaching", username: "active.disabled", employee_code: "EMP-F-02", full_name: "Active Disabled", designation: "Teacher", mobile_number: "9876543211", employment_status: "active", profile_complete: true, status: "disabled", must_change_password: true },
    { id: 3, principal_id: 613, school_id: 10, staff_type: "non_teaching", username: "inactive.disabled", employee_code: "EMP-F-03", full_name: "Inactive Disabled", designation: "Office Assistant", mobile_number: "9876543212", employment_status: "inactive", profile_complete: true, status: "disabled", must_change_password: false },
    { id: 4, principal_id: 614, school_id: 10, username: "profile.pending", employee_code: "EMP-F-04", full_name: "Profile Pending", designation: "Staff", mobile_number: "9876543213", employment_status: "active", profile_complete: false, status: "disabled", must_change_password: false },
    { id: 5, principal_id: 615, school_id: 10, username: "profile.unknown", employee_code: "EMP-F-05", full_name: "Profile Unknown", designation: "Staff", mobile_number: "9876543214", employment_status: "active", status: "disabled", must_change_password: false },
  ];
  await signInAndOpenStaff(page, rows);
  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await expect(page.getByText("1–5 of 5 staff members")).toBeVisible();
  const directoryControls = page.locator(".staff-directory-controls");
  const directoryFilterRow = page.locator(".staff-directory-filter-row");
  await expect(directoryControls.getByRole("button", { name: "Export CSV" })).toBeVisible();
  await expect(directoryControls.getByRole("textbox", { name: "Search staff by name, code, designation, mobile or username" })).toBeVisible();
  await expect(directoryControls.getByRole("button", { name: "Advanced filters" })).toBeVisible();
  expect((await directoryControls.boundingBox())!.y).toBeLessThan((await directoryFilterRow.boundingBox())!.y);
  await expect(page.getByRole("button", { name: "Filter by staff type" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Filter by employment status" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Filter by login account status" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Filter by profile completeness" })).toHaveCount(0);
  const advancedFiltersToggle = page.getByRole("button", { name: "Advanced filters" });
  await advancedFiltersToggle.click();
  await expect(page.getByRole("button", { name: "Hide advanced filters" })).toHaveAttribute("aria-expanded", "true");

  await page.getByRole("button", { name: "Filter by staff type" }).click();
  await page.getByRole("option", { name: "Teaching", exact: true }).click();
  await expect(page.getByText("1–2 of 2 staff members")).toBeVisible();
  await expect(page.getByRole("button", { name: "View profile for active.enabled" })).toBeVisible();
  await expect(page.getByRole("button", { name: "View profile for active.disabled" })).toBeVisible();
  await expect(page.getByRole("button", { name: "View profile for inactive.disabled" })).toHaveCount(0);
  await page.getByRole("button", { name: "Filter by staff type" }).click();
  await page.getByRole("option", { name: "Non-teaching", exact: true }).click();
  await expect(page.getByText("1–1 of 1 staff members")).toBeVisible();
  await expect(page.getByRole("button", { name: "View profile for inactive.disabled" })).toBeVisible();
  await page.getByRole("button", { name: "Filter by staff type" }).click();
  await page.getByRole("option", { name: "Unclassified", exact: true }).click();
  await expect(page.getByText("1–2 of 2 staff members")).toBeVisible();
  await expect(page.getByRole("button", { name: "View profile for profile.pending" })).toBeVisible();
  await expect(page.getByRole("button", { name: "View profile for profile.unknown" })).toBeVisible();
  await page.getByRole("button", { name: "Filter by staff type" }).click();
  await page.getByRole("option", { name: "All staff types", exact: true }).click();

  await page.getByRole("button", { name: "Filter by employment status" }).click();
  await page.getByRole("option", { name: "Active", exact: true }).click();
  await expect(page.getByText("1–4 of 4 staff members")).toBeVisible();
  await expect(page.getByRole("button", { name: "View profile for active.enabled" })).toBeVisible();
  await expect(page.getByRole("button", { name: "View profile for active.disabled" })).toBeVisible();
  await expect(page.getByRole("button", { name: "View profile for profile.pending" })).toBeVisible();
  await expect(page.getByRole("button", { name: "View profile for profile.unknown" })).toBeVisible();
  await expect(page.getByRole("button", { name: "View profile for inactive.disabled" })).toHaveCount(0);

  await page.getByRole("button", { name: "Filter by login account status" }).click();
  await page.getByRole("option", { name: "Disabled", exact: true }).click();
  await expect(page.getByText("1–3 of 3 staff members")).toBeVisible();
  await expect(page.getByRole("button", { name: "View profile for active.disabled" })).toBeVisible();
  await expect(page.getByRole("button", { name: "View profile for profile.pending" })).toBeVisible();
  await expect(page.getByRole("button", { name: "View profile for profile.unknown" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Enable profile.unknown" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "View profile for active.enabled" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: /Hide advanced filters.*2/ })).toBeVisible();
  await page.getByRole("button", { name: "Hide advanced filters" }).click();
  await expect(page.getByRole("button", { name: /Advanced filters.*2/ })).toBeVisible();
  await page.getByRole("button", { name: /Advanced filters.*2/ }).click();
  await page.getByRole("button", { name: "Filter by login account status" }).click();
  await page.getByRole("option", { name: "All accounts", exact: true }).click();
  await page.getByRole("button", { name: "Filter by employment status" }).click();
  await page.getByRole("option", { name: "All employment", exact: true }).click();

  const profileCompletenessFilter = page.locator(".staff-directory-advanced-filters .app-select").nth(3).locator("button.app-select-trigger");
  await expect(profileCompletenessFilter).toBeVisible();
  await profileCompletenessFilter.click();
  await page.getByRole("option", { name: "Incomplete", exact: true }).click();
  await expect(page.getByText("1–2 of 2 staff members")).toBeVisible();
  await expect(page.getByRole("button", { name: "View profile for profile.pending" })).toBeVisible();
  await expect(page.getByRole("button", { name: "View profile for profile.unknown" })).toBeVisible();

  // Reuse the same trigger after the custom Select closes and restores focus.
  await expect(profileCompletenessFilter).toHaveAttribute("aria-expanded", "false");
  await profileCompletenessFilter.click();
  await page.getByRole("option", { name: "Complete", exact: true }).click();
  await expect(page.getByText("1–3 of 3 staff members")).toBeVisible();
  await expect(page.getByRole("button", { name: "View profile for active.enabled" })).toBeVisible();
  await expect(page.getByRole("button", { name: "View profile for profile.unknown" })).toHaveCount(0);

  // Search is tested independently of the profile filter selected above.
  await profileCompletenessFilter.click();
  await page.getByRole("option", { name: "All profiles", exact: true }).click();
  const search = page.getByRole("textbox", { name: "Search staff by name, code, designation, mobile or username" });
  await search.fill("9876543213");
  const searchContainer = page.locator(".staff-directory-toolbar .search");
  await search.focus();
  await expect(searchContainer).toHaveCSS("outline-style", "solid");
  await expect(searchContainer).toHaveCSS("outline-width", "2px");
  await expect(page.getByText("1–1 of 1 staff members")).toBeVisible();
  await expect(page.getByRole("button", { name: "View profile for profile.pending" })).toBeVisible();
  await page.getByRole("button", { name: "Clear filters" }).click();
  await expect(search).toHaveValue("");
  await expect(page.getByText("1–5 of 5 staff members")).toBeVisible();
  await expect(page.getByRole("button", { name: "Clear filters" })).toHaveCount(0);
});


test("staff directory uses debounced server-side search and stable pagination", async ({ page }) => {
  await signInAndOpenStaff(page, []);
  const requestedSearches: string[] = [];
  await page.route(url => url.pathname === "/api/school/staff" && url.searchParams.has("limit"), async route => {
    const url = new URL(route.request().url());
    const limit = Number(url.searchParams.get("limit"));
    const offset = Number(url.searchParams.get("offset"));
    const search = url.searchParams.get("search") ?? "";
    requestedSearches.push(search);
    const all = Array.from({ length: 120 }, (_, index) => ({
      id: index + 1,
      principal_id: index + 1001,
      school_id: 10,
      username: `directory.${String(index + 1).padStart(3, "0")}`,
      employee_code: `DIR-${String(index + 1).padStart(3, "0")}`,
      full_name: `Directory Employee ${String(index + 1).padStart(3, "0")}`,
      designation: "Office Staff",
      mobile_number: "9876543210",
      employment_status: "active",
      profile_complete: true,
      status: "active",
      must_change_password: false,
    }));
    const matching = search ? all.filter(item => item.full_name.toLowerCase().includes(search.toLowerCase())) : all;
    const staff = matching.slice(offset, offset + limit);
    await route.fulfill({ json: { staff, total: matching.length, limit, offset } });
  });

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await expect(page.getByText("1–50 of 120 staff members")).toBeVisible();
  await expect(page.getByRole("row").filter({ hasText: "Directory Employee 001" })).toBeVisible();
  await expect(page.getByRole("row").filter({ hasText: "Directory Employee 051" })).toHaveCount(0);
  await page.getByRole("button", { name: "Next" }).click();
  await expect(page.getByText("51–100 of 120 staff members")).toBeVisible();
  await expect(page.getByText("Page 2 of 3")).toBeVisible();
  await expect(page.getByRole("row").filter({ hasText: "Directory Employee 051" })).toBeVisible();

  const search = page.getByRole("textbox", { name: "Search staff by name, code, designation, mobile or username" });
  requestedSearches.length = 0;
  await search.fill("Directory Employee 075");
  await expect(page.getByText("1–1 of 1 staff members")).toBeVisible();
  expect(requestedSearches.filter(Boolean)).toEqual(["Directory Employee 075"]);
  await expect(page.getByRole("row").filter({ hasText: "Directory Employee 075" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Previous" })).toHaveCount(0);
});

test("staff directory returns to the last valid page after disabling the final account", async ({ page }) => {
  const all=Array.from({length:51},(_,index)=>({
    id:index+1,principal_id:index+2001,school_id:10,username:`directory.disable.${index+1}`,
    employee_code:`DIR-DIS-${index+1}`,full_name:`Directory Disable ${index+1}`,
    designation:"Office Staff",mobile_number:"9876543210",employment_status:"active",
    profile_complete:true,status:"active",must_change_password:false,
  }));
  let disabled=false;
  await signInAndOpenStaff(page,[],undefined,["users.read","users.disable"]);
  await page.route(url=>url.pathname==="/api/school/staff"&&url.searchParams.has("limit"),async route=>{
    const url=new URL(route.request().url());const limit=Number(url.searchParams.get("limit"));const offset=Number(url.searchParams.get("offset"));
    const matching=disabled?all.slice(0,50):all;
    await route.fulfill({json:{staff:matching.slice(offset,offset+limit),total:matching.length,limit,offset}});
  });
  await page.route("**/api/school/staff/2051",async route=>{
    if(route.request().method()!=="DELETE"){await route.fallback();return;}
    disabled=true;await route.fulfill({json:{message:"Staff account disabled."}});
  });
  await page.getByRole("button",{name:/Staff Directory/}).click();
  await expect(page.getByText("Page 1 of 2")).toBeVisible();
  await page.getByRole("button",{name:"Next"}).click();
  const lastRow=page.locator("tr").filter({hasText:"Directory Disable 51"});
  await expect(lastRow).toBeVisible();
  await lastRow.getByRole("button",{name:"Disable directory.disable.51"}).click();
  await page.getByRole("dialog",{name:"Disable staff account?"}).getByRole("button",{name:"Disable account"}).click();
  await expect(page.getByText("1–50 of 50 staff members")).toBeVisible();
  await expect(page.getByText("Page 1 of 1")).toHaveCount(0);
  await expect(page.getByRole("row", { name: "Directory Disable 1 DIR-DIS-1" })).toBeVisible();
  await expect(page.getByRole("button",{name:"Previous"})).toHaveCount(0);
});

test("staff directory filters stay within mobile, tablet and desktop layouts", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [
    { id: 1, principal_id: 621, school_id: 10, username: "responsive.active", employee_code: "EMP-R-01", full_name: "Responsive Active", designation: "Teacher", employment_status: "active", profile_complete: true, status: "active", must_change_password: false },
    { id: 2, principal_id: 622, school_id: 10, username: "responsive.inactive", employee_code: "EMP-R-02", full_name: "Responsive Inactive", designation: "Staff", employment_status: "inactive", profile_complete: false, status: "disabled", must_change_password: false },
  ];
  await signInAndOpenStaff(page, rows);
  await page.getByRole("button", { name: /Staff Directory/ }).click();

  const controls = page.locator(".staff-directory-controls");
  await expect(controls.getByRole("button", { name: /Advanced filters/i })).toHaveAttribute("aria-expanded", "false");
  await controls.getByRole("button", { name: /Advanced filters/i }).click();
  const filters = page.locator(".staff-directory-filter-row .staff-directory-filters");
  const labels = filters.locator("label");
  await expect(labels).toHaveCount(4);

  for (const viewport of [
    { width: 320, height: 720 },
    { width: 360, height: 800 },
    { width: 390, height: 844 },
    { width: 768, height: 900 },
    { width: 1280, height: 900 },
  ]) {
    await page.setViewportSize(viewport);
    await expect(controls).toBeVisible();
    for (let index = 0; index < 4; index += 1) {
      await expect(labels.nth(index)).toBeVisible();
      await expect(labels.nth(index).locator("button.app-select-trigger")).toBeVisible();
    }
    const geometry = await filters.evaluate((element) => {
      const bounds = element.getBoundingClientRect();
      const labelBounds = Array.from(element.querySelectorAll("label")).map((label) => {
        const rect = label.getBoundingClientRect();
        return { left: rect.left, right: rect.right };
      });
      return {
        left: bounds.left,
        right: bounds.right,
        clientWidth: element.clientWidth,
        scrollWidth: element.scrollWidth,
        labelsInside: labelBounds.every((rect) => rect.left >= bounds.left - 1 && rect.right <= bounds.right + 1),
      };
    });
    expect(geometry.scrollWidth).toBeLessThanOrEqual(geometry.clientWidth + 1);
    expect(geometry.labelsInside).toBe(true);
    expect(geometry.left).toBeGreaterThanOrEqual(0);
    expect(geometry.right).toBeLessThanOrEqual(viewport.width + 1);
  }

  await page.setViewportSize({ width: 390, height: 844 });
  await filters.locator("label").nth(1).locator("button.app-select-trigger").click();
  await page.getByRole("option", { name: "Active", exact: true }).click();
  await expect(page.getByText("1–1 of 1 staff members")).toBeVisible();
});


test("staff leave workspace reviews applications and displays configured leave types and school holidays", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 501, school_id: 10, username: "leave.teacher",
    employee_code: "EMP-LEAVE-01", full_name: "Leave Teacher", designation: "Science Teacher",
    mobile_number: "9876543215", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  const permissions = ["users.read", "users.create", "users.update", "staff.leave.read", "staff.leave.manage_types", "staff.leave.manage_requests", "staff.leave.decide", "staff.holidays.read", "staff.holidays.manage"];
  await signInAndOpenStaff(page, rows, undefined, permissions);
  await page.getByRole("button", { name: "Leave", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Leave applications" })).toBeVisible();
  const advancedFilters = page.getByRole("button", { name: /Advanced filters/ });
  await expect(advancedFilters).toHaveAttribute("aria-expanded", "false");
  await expect(page.getByLabel("Filter leave requests by type")).toBeVisible();
  await expect(page.getByLabel("Leave request status")).toBeVisible();
  await expect(page.getByRole("button", { name: "Leave request status" })).toContainText("All statuses");
  const filterToolbar = page.locator(".staff-leave-filter-toolbar");
  const desktopControlBottoms = await filterToolbar.locator(".staff-leave-search .search, .staff-leave-status-filter .app-select-trigger, .staff-leave-type-filter .app-select-trigger, .staff-leave-advanced-toggle").evaluateAll(elements =>
    elements.map(element => element.getBoundingClientRect().bottom)
  );
  expect(Math.max(...desktopControlBottoms) - Math.min(...desktopControlBottoms)).toBeLessThanOrEqual(2);

  await advancedFilters.click();
  const advancedFilterRow = page.locator("#staff-leave-advanced-filters");
  await expect(page.getByLabel("Filter leave requests by Academic Year")).toBeVisible();
  await expect(page.getByLabel("Leave requests from date")).toBeVisible();
  await expect(page.getByLabel("Leave requests to date")).toBeVisible();
  const desktopAdvancedBounds = await advancedFilterRow.locator(":scope > label").evaluateAll(labels =>
    labels.map(label => {
      const bounds = label.getBoundingClientRect();
      return { left: bounds.left, top: bounds.top, width: bounds.width, right: bounds.right };
    })
  );
  expect(desktopAdvancedBounds).toHaveLength(2);
  expect(Math.max(...desktopAdvancedBounds.map(bounds => bounds.top)) - Math.min(...desktopAdvancedBounds.map(bounds => bounds.top))).toBeLessThanOrEqual(2);

  await page.setViewportSize({ width: 390, height: 844 });
  await expect(advancedFilterRow).toBeVisible();
  const mobileAdvancedBounds = await advancedFilterRow.evaluate(element => ({
    scrollWidth: element.scrollWidth,
    clientWidth: element.clientWidth,
    right: element.getBoundingClientRect().right,
    childRights: Array.from(element.children).map(child => child.getBoundingClientRect().right),
  }));
  expect(mobileAdvancedBounds.scrollWidth).toBeLessThanOrEqual(mobileAdvancedBounds.clientWidth);
  expect(mobileAdvancedBounds.childRights.every(right => right <= mobileAdvancedBounds.right + 1)).toBe(true);
  await expect(filterToolbar.getByRole("searchbox", { name: "Search leave requests" })).toBeVisible();
  await expect(filterToolbar.getByLabel("Leave request status")).toBeVisible();
  await expect(filterToolbar.getByLabel("Filter leave requests by type")).toBeVisible();
  await expect(filterToolbar.getByRole("button", { name: /advanced filters/i })).toBeVisible();
  const mobileToolbarBounds = await filterToolbar.evaluate(element => ({
    left: element.getBoundingClientRect().left,
    right: element.getBoundingClientRect().right,
    scrollWidth: element.scrollWidth,
    clientWidth: element.clientWidth,
  }));
  expect(mobileToolbarBounds.scrollWidth).toBeLessThanOrEqual(mobileToolbarBounds.clientWidth);
  await page.setViewportSize({ width: 1280, height: 720 });
  await expect(page.getByRole("button", { name: "Leave applications", exact: true })).toHaveCount(0);
  const leaveTable = page.getByRole("table", { name: "Staff leave applications" });
  await expect(leaveTable).toBeVisible();
  await expect(leaveTable.locator("thead th")).toHaveText(["Staff member", "Leave", "Dates", "Days", "Balance (sample)", "Status", "Actions"]);
  await expect(leaveTable.getByText("Leave Teacher")).toBeVisible();
  await expect(leaveTable.getByText("CL", { exact: true })).toBeVisible();
  await expect(leaveTable.getByText(/^pending$/i)).toBeVisible();
  // One page of results should not render pagination controls.
  await expect(page.locator(".staff-leave-pagination")).toHaveCount(0);
  await page.setViewportSize({ width: 390, height: 844 });
  const leaveTableGeometry = await page.locator(".staff-leave-table-wrap").evaluate(element => ({
    clientWidth: element.clientWidth,
    scrollWidth: element.scrollWidth,
    right: element.getBoundingClientRect().right,
  }));
  expect(leaveTableGeometry.scrollWidth).toBeLessThanOrEqual(leaveTableGeometry.clientWidth + 1);
  expect(leaveTableGeometry.right).toBeLessThanOrEqual(391);
  await expect(leaveTable.locator("tbody tr").first()).toBeVisible();
  await page.setViewportSize({ width: 1280, height: 720 });
  const rowActions = leaveTable.getByRole("group", { name: "Leave request actions" });
  const rowMenuTrigger = leaveTable.locator(".staff-leave-row-menu > summary");
  await rowMenuTrigger.click();
  await expect(rowActions).toBeVisible();
  await expect(rowMenuTrigger.locator("svg")).toHaveClass(/ellipsis-vertical/);
  await page.getByRole("heading", { name: "Leave applications" }).click();
  await expect(rowActions).toBeHidden();
  await rowMenuTrigger.click();
  await expect(rowActions).toBeVisible();
  await expect(rowActions.getByRole("button", { name: "Approve" })).toBeVisible();
  await expect(rowActions.getByRole("button", { name: "Reject" })).toBeVisible();
  await expect(rowActions.getByRole("button", { name: "Cancel request" })).toBeVisible();
  const originalScrollStyles = await page.evaluate(() => ({
    root: document.documentElement.style.overflow,
    body: document.body.style.overflow,
    paddingRight: document.body.style.paddingRight,
  }));
  await rowActions.getByRole("button", { name: "See more details" }).click();
  const detailDrawer = page.getByRole("dialog", { name: "Request overview" });
  await expect(detailDrawer).toContainText("Leave Teacher");
  await expect.poll(() => page.evaluate(() => ({
    root: getComputedStyle(document.documentElement).overflow,
    body: getComputedStyle(document.body).overflow,
    drawer: getComputedStyle(document.querySelector(".staff-leave-detail-content")!).overflowY,
  }))).toEqual({ root: "hidden", body: "hidden", drawer: "auto" });
  await expect(detailDrawer).toContainText("Casual Leave");
  await expect(detailDrawer).toContainText("Family commitment");
  await expect(detailDrawer).toContainText("Full day");
  await expect(detailDrawer).toContainText("Awaiting decision");
  await expect(detailDrawer.getByRole("button", { name: "Approve" })).toBeVisible();
  await expect(detailDrawer.getByRole("button", { name: "Reject" })).toBeVisible();
  await expect(detailDrawer.getByRole("button", { name: "Cancel request" })).toBeVisible();
  await detailDrawer.getByRole("button", { name: "Close leave request details" }).click();
  await expect(detailDrawer).toHaveCount(0);
  await expect.poll(() => page.evaluate(() => ({
    root: document.documentElement.style.overflow,
    body: document.body.style.overflow,
    paddingRight: document.body.style.paddingRight,
  }))).toEqual(originalScrollStyles);
  await expect(page.getByText("Leave Teacher")).toBeVisible();
  await leaveTable.locator(".staff-leave-row-menu > summary").click();
  const pendingActions = leaveTable.getByRole("group", { name: "Leave request actions" });
  await expect(pendingActions.getByRole("button", { name: "Cancel request" })).toBeVisible();
  await pendingActions.getByRole("button", { name: "Approve" }).click();
  const decision = page.getByRole("dialog", { name: "Approve leave request" });
  await expect(decision).toBeVisible();
  await decision.getByRole("button", { name: "Confirm approval" }).click();
  const approvedRow = page.getByRole("row").filter({ hasText: "Leave Teacher" });
  await expect(approvedRow).toContainText(/approved/i);
  const approvedDetails = await openLeaveRequestDetails(page, "Leave Teacher");
  await expect(approvedDetails).toContainText("Decision by");
  await expect(approvedDetails).toContainText("staff-e2e-admin");
  await expect(approvedDetails).toContainText("Decision date");
  await expect(approvedDetails.getByRole("button", { name: "Approve", exact: true })).toHaveCount(0);
  await expect(approvedDetails.getByRole("button", { name: "Reject", exact: true })).toHaveCount(0);
  await expect(approvedDetails.getByRole("button", { name: "Cancel request" })).toHaveCount(0);
  await expect(approvedDetails.getByRole("button", { name: "Cancel approved leave" })).toBeVisible();
  await approvedDetails.getByRole("button", { name: "Close leave request details" }).click();
  await page.getByRole("button", { name: "Leave", exact: true }).click();
  await page.getByRole("button", { name: "Holidays", exact: true }).click();
  await expect(page.getByText("School Foundation Day")).toBeVisible();
  await expect(page.getByRole("button", { name: "Leave types", exact: true })).toHaveCount(0);
  await page.getByRole("button", { name: "Leave", exact: true }).click();
  await page.getByRole("button", { name: "New request on behalf of staff", exact: true }).click();
  const requestDialog = page.getByRole("dialog", { name: "New request on behalf of staff" });
  const staffCombobox = requestDialog.getByRole("combobox", { name: "Staff member" });
  await staffCombobox.click();
  await requestDialog.getByRole("option", { name: "Leave Teacher · EMP-LEAVE-01", exact: true }).click();
  await expect(staffCombobox).toHaveValue("Leave Teacher · EMP-LEAVE-01");
  await expect(requestDialog.getByText("No matching staff members found.")).toHaveCount(0);

  await requestDialog.getByRole("button", { name: "Leave end date" }).click();
  const endDateCalendar = requestDialog.getByRole("dialog", { name: "Choose leave end date" });
  await expect(endDateCalendar).toBeVisible();
  const calendarBounds = await endDateCalendar.evaluate(element => {
    const bounds = element.getBoundingClientRect();
    const modal = element.closest(".app-modal")!.getBoundingClientRect();
    return { top: bounds.top, bottom: bounds.bottom, left: bounds.left, right: bounds.right, modalTop: modal.top, modalBottom: modal.bottom, modalLeft: modal.left, modalRight: modal.right };
  });
  expect(calendarBounds.top).toBeGreaterThanOrEqual(calendarBounds.modalTop - 1);
  expect(calendarBounds.bottom).toBeLessThanOrEqual(calendarBounds.modalBottom + 1);
  expect(calendarBounds.left).toBeGreaterThanOrEqual(calendarBounds.modalLeft - 1);
  expect(calendarBounds.right).toBeLessThanOrEqual(calendarBounds.modalRight + 1);
  await page.keyboard.press("Escape");

  await requestDialog.getByLabel("Leave type").click();
  await expect(page.getByRole("option", { name: "Casual Leave", exact: true })).toBeVisible();
  await expect(page.getByRole("option", { name: "Sick / Medical Leave", exact: true })).toBeVisible();
  await expect(page.getByRole("option", { name: "Earned Leave", exact: true })).toBeVisible();
});

test("staff leave decisions refresh the employee audit history when the profile is reopened", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 501, school_id: 10, username: "leave.teacher",
    employee_code: "EMP-LEAVE-01", full_name: "Leave Teacher", designation: "Science Teacher",
    mobile_number: "9876543215", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  let auditReads = 0;
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.leave.read", "staff.leave.decide", "school.audit.read"]);
  await page.route("**/api/school/staff/501/audit-events**", async route => {
    auditReads += 1;
    await route.fulfill({ json: { events: [] } });
  });

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for leave.teacher" }).click();
  const profile = page.getByRole("dialog", { name: "Leave Teacher" });
  await profile.getByRole("button", { name: "History & Activity" }).click();
  await expect(profile.getByText("No audited activity is recorded for this employee yet.")).toBeVisible();
  const historyRefresh = profile.getByRole("button", { name: "Refresh" });
  await expect(historyRefresh.locator("svg")).toBeVisible();
  await expect(historyRefresh).toHaveAttribute("aria-busy", "false");
  const firstAuditReadCount = auditReads;
  await page.keyboard.press("Escape");

  await page.getByRole("button", { name: "Leave", exact: true }).click();
  const leaveDetails = await openLeaveRequestDetails(page, "Leave Teacher");
  await leaveDetails.getByRole("button", { name: "Approve" }).click();
  const decision = page.getByRole("dialog", { name: "Approve leave request" });
  await decision.getByRole("button", { name: "Confirm approval" }).click();
  const approvedLeaveRow = page.getByRole("row").filter({ hasText: "Leave Teacher" });
  await expect(approvedLeaveRow).toContainText(/approved/i);

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for leave.teacher" }).click();
  const reopenedProfile = page.getByRole("dialog", { name: "Leave Teacher" });
  await reopenedProfile.getByRole("button", { name: "History & Activity" }).click();
  await expect.poll(() => auditReads).toBeGreaterThan(firstAuditReadCount);
});

test("staff history uses compact semantic audit cards and shared compact modal typography", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 501, school_id: 10, username: "history.teacher",
    employee_code: "EMP-HISTORY-01", full_name: "History Teacher", designation: "Science Teacher",
    mobile_number: "9876543217", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "school.audit.read"]);
  await page.route("**/api/school/staff/501/audit-events**", async route => {
    await route.fulfill({ json: { events: [
      { id: 1, action: "staff.account.enabled", resource_type: "staff", outcome: "success", actor_username: "school.admin", created_at: "2026-12-03T08:30:00.000Z" },
      { id: 2, action: "staff.account.disabled", resource_type: "staff", outcome: "failure", actor_username: "school.admin", created_at: "2026-12-02T08:30:00.000Z" },
    ], limit: 50, offset: 0, has_more: false } });
  });
  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for history.teacher" }).click();
  const profile = page.getByRole("dialog", { name: "History Teacher" });
  await expect(profile.locator(".app-modal-header h2")).toHaveCSS("font-size", "15px");
  await profile.getByRole("button", { name: "History & Activity" }).click();
  const events = profile.locator(".staff-history-item");
  await expect(events).toHaveCount(2);
  await expect(events.nth(0)).toHaveAttribute("data-outcome", "success");
  await expect(events.nth(1)).toHaveAttribute("data-outcome", "danger");
  await expect(events.nth(0).locator(".staff-history-event-main > strong")).toHaveCSS("font-size", "12px");
  await expect(events.nth(0).locator(".staff-history-event-main > p")).toHaveCSS("font-size", "10px");
  await expect(events.nth(0).locator(".staff-record-status")).toHaveCSS("font-size", "9px");
  const surface = await events.nth(0).evaluate(element => ({
    background: getComputedStyle(element).backgroundColor,
    border: getComputedStyle(element).borderLeftColor,
    title: getComputedStyle(element.querySelector(".staff-history-event-main > strong")!).color,
  }));
  expect(surface.background).not.toBe("rgba(0, 0, 0, 0)");
  expect(surface.border).not.toBe("rgba(0, 0, 0, 0)");
  expect(surface.title).not.toBe(surface.background);
});

test("staff leave creation and cancellation refresh employee audit history", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 501, school_id: 10, username: "leave.teacher",
    employee_code: "EMP-LEAVE-01", full_name: "Leave Teacher", designation: "Science Teacher",
    mobile_number: "9876543215", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  let auditReads = 0;
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.leave.read", "staff.leave.manage_requests", "school.audit.read"], undefined, []);
  await page.route("**/api/school/staff/501/audit-events**", async route => {
    auditReads += 1;
    await route.fulfill({ json: { events: [] } });
  });

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for leave.teacher" }).click();
  let profile = page.getByRole("dialog", { name: "Leave Teacher" });
  await profile.getByRole("button", { name: "History & Activity" }).click();
  await expect(profile.getByText("No audited activity is recorded for this employee yet.")).toBeVisible();
  const firstAuditReadCount = auditReads;
  await page.keyboard.press("Escape");

  await page.getByRole("button", { name: "Leave", exact: true }).click();
  await page.getByRole("button", { name: "New request on behalf of staff", exact: true }).click();
  const employeeSearch = page.getByRole("combobox", { name: "Staff member" });
  await employeeSearch.fill("Leave Teacher");
  await page.getByRole("listbox", { name: "Staff members" }).getByRole("option", { name: /Leave Teacher/ }).click();
  await page.getByLabel("Leave type").click();
  await page.getByRole("option", { name: "Casual Leave", exact: true }).click();
  const todayLabel = schoolDateLabel(schoolDateOffset(0));
  await page.getByLabel("Leave start date").click();
  await page.getByRole("dialog", { name: "Choose leave start date" }).getByRole("button", { name: todayLabel }).click();
  await page.getByLabel("Leave end date").click();
  await page.getByRole("dialog", { name: "Choose leave end date" }).getByRole("button", { name: todayLabel }).click();
  await page.getByLabel("Reason").fill("Audit history create and cancel");
  await page.getByRole("button", { name: "Submit request" }).click();
  await page.getByRole("dialog", { name: "Submit leave request?" }).getByRole("button", { name: "Submit request", exact: true }).click();
  const createdRequest = page.getByRole("row").filter({ hasText: "EMP-LEAVE-01" }).first();
  await expect(createdRequest).toBeVisible();
  await expect(createdRequest).toContainText(/pending/i);

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for leave.teacher" }).click();
  profile = page.getByRole("dialog", { name: "Leave Teacher" });
  await profile.getByRole("button", { name: "History & Activity" }).click();
  await expect.poll(() => auditReads).toBeGreaterThan(firstAuditReadCount);
  const afterCreateAuditReadCount = auditReads;
  await page.keyboard.press("Escape");

  await page.getByRole("button", { name: "Leave", exact: true }).click();
  await createdRequest.locator(".staff-leave-row-menu > summary").click();
  await createdRequest.getByRole("button", { name: "Cancel request" }).click();
  const confirmation = page.getByRole("dialog", { name: "Cancel leave request?" });
  await confirmation.getByRole("button", { name: "Cancel request", exact: true }).click();
  await expect(createdRequest).toBeVisible();
  await expect(createdRequest).toContainText(/cancelled/i);

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for leave.teacher" }).click();
  profile = page.getByRole("dialog", { name: "Leave Teacher" });
  await profile.getByRole("button", { name: "History & Activity" }).click();
  await expect.poll(() => auditReads).toBeGreaterThan(afterCreateAuditReadCount);
});

test("staff leave request filters send status and search matches staff members", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [
    {
      id: 1, principal_id: 501, school_id: 10, username: "leave.teacher",
      employee_code: "EMP-LEAVE-01", full_name: "Leave Teacher", designation: "Science Teacher",
      mobile_number: "9876543215", employment_status: "active", profile_complete: true,
      status: "active", must_change_password: false,
    },
    {
      id: 2, principal_id: 502, school_id: 10, username: "second.teacher",
      employee_code: "EMP-LEAVE-02", full_name: "Second Teacher", designation: "Math Teacher",
      mobile_number: "9876543216", employment_status: "inactive", profile_complete: false,
      status: "disabled", must_change_password: false,
    },
  ];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.leave.read"]);
  await page.getByRole("button", { name: "Leave", exact: true }).click();
  const approvedRequest = page.waitForRequest(request => {
    const url = new URL(request.url());
    return request.method() === "GET" && url.pathname.endsWith("/school/staff-leave/requests") &&
      url.searchParams.get("status") === "approved";
  });
  await page.getByRole("button", { name: "Leave request status" }).click();
  await page.getByRole("option", { name: "Approved" }).click();
  const approvedURL = new URL((await approvedRequest).url());
  expect(approvedURL.searchParams.get("status")).toBe("approved");
  await expect(page.getByText("No leave requests match these filters.")).toBeVisible();

  await expect(page.getByRole("button", { name: "Filter by staff" })).toHaveCount(0);
  const staffSearchRequest = page.waitForRequest(request => {
    const url = new URL(request.url());
    return request.method() === "GET" && url.pathname.endsWith("/school/staff-leave/requests") &&
      url.searchParams.get("status") === "approved" && url.searchParams.get("search") === "Second Teacher";
  });
  await page.getByRole("searchbox", { name: "Search leave requests" }).fill("Second Teacher");
  const searchURL = new URL((await staffSearchRequest).url());
  expect(searchURL.searchParams.get("status")).toBe("approved");
  expect(searchURL.searchParams.get("search")).toBe("Second Teacher");
  expect(searchURL.searchParams.has("staff_principal_id")).toBe(false);
});

test("staff leave search is debounced and academic-year options load with the main filters", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 501, school_id: 10, username: "leave.search",
    employee_code: "EMP-LEAVE-SEARCH", full_name: "Search Teacher", designation: "Teacher",
    employment_status: "active", profile_complete: true, status: "active", must_change_password: false,
  }];
  const leaveRequests: string[] = [];
  const academicYearRequests: string[] = [];
  const holidayRequests: string[] = [];
  const staffDirectoryRequests: string[] = [];
  page.on("request", request => {
    if (request.method() !== "GET") return;
    const url = new URL(request.url());
    if (url.pathname.endsWith("/school/staff")) staffDirectoryRequests.push(url.toString());
    if (url.pathname.endsWith("/school/staff-leave/requests")) leaveRequests.push(url.toString());
    if (url.pathname.endsWith("/school/holidays/academic-years")) academicYearRequests.push(url.toString());
    if (url.pathname.endsWith("/school/holidays")) holidayRequests.push(url.toString());
  });

  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.leave.read"]);
  await page.getByRole("button", { name: "Leave", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Leave applications" })).toBeVisible();
  await expect(page.getByRole("row").filter({ hasText: "Leave Teacher" })).toBeVisible();
  await expect(page.getByText("Loading Academic Year filter options…")).toHaveCount(0);
  await expect(page.getByLabel("Filter leave requests by Academic Year")).toBeVisible();
  await expect.poll(() => leaveRequests.length).toBeGreaterThan(0);
  const initialLeaveRequestCount = leaveRequests.length;
  expect(staffDirectoryRequests).toHaveLength(0);
  await expect.poll(() => academicYearRequests.length).toBeGreaterThan(0);
  const initialAcademicYearRequestCount = academicYearRequests.length;
  expect(holidayRequests).toHaveLength(0);

  await page.getByRole("button", { name: /Advanced filters/ }).click();
  await expect(page.getByLabel("Leave requests from date")).toBeVisible();
  expect(academicYearRequests).toHaveLength(initialAcademicYearRequestCount);
  expect(leaveRequests).toHaveLength(initialLeaveRequestCount);
  expect(holidayRequests).toHaveLength(0);

  const search = page.getByRole("searchbox", { name: "Search leave requests" });
  await search.pressSequentially("Leave", { delay: 60 });
  await expect.poll(() => leaveRequests.filter(url => new URL(url).searchParams.get("search") === "Leave").length).toBe(1);
  const searchedLeaveRequests = leaveRequests.filter(url => new URL(url).searchParams.get("search") === "Leave");
  expect(searchedLeaveRequests).toHaveLength(1);
  await page.waitForTimeout(400);
  expect(leaveRequests).toHaveLength(initialLeaveRequestCount + 1);
  expect(leaveRequests.filter(url => new URL(url).searchParams.has("search"))).toHaveLength(1);
  expect(holidayRequests).toHaveLength(0);
});

test("staff leave request date filters return only overlapping requests and can be cleared together", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 501, school_id: 10, username: "leave.dates",
    employee_code: "EMP-LEAVE-DATE-01", full_name: "Date Filter Teacher", designation: "Teacher",
    employment_status: "active", profile_complete: true, status: "active", must_change_password: false,
  }];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.leave.read"]);
  await page.getByRole("button", { name: "Leave", exact: true }).click();
  const today = schoolDateValue();
  const tomorrow = schoolDateOffset(1).toISOString().slice(0, 10);
  const dateRequest = page.waitForRequest(request => {
    const url = new URL(request.url());
    return request.method() === "GET" && url.pathname.endsWith("/school/staff-leave/requests") &&
      url.searchParams.get("from_date") === today &&
      url.searchParams.get("to_date") === tomorrow;
  });
  await chooseDatePickerValue(page, "Leave requests from date", today);
  await chooseDatePickerValue(page, "Leave requests to date", tomorrow);
  const filteredURL = new URL((await dateRequest).url());
  expect(filteredURL.searchParams.get("from_date")).toBe(today);
  expect(filteredURL.searchParams.get("to_date")).toBe(tomorrow);
  await expect(page.getByText("Leave Teacher")).toBeVisible();

  const narrowedRequest = page.waitForRequest(request => {
    const url = new URL(request.url());
    return request.method() === "GET" && url.pathname.endsWith("/school/staff-leave/requests") &&
      url.searchParams.get("from_date") === tomorrow &&
      url.searchParams.get("to_date") === tomorrow;
  });
  await chooseDatePickerValue(page, "Leave requests from date", tomorrow);
  const narrowedURL = new URL((await narrowedRequest).url());
  expect(narrowedURL.searchParams.get("from_date")).toBe(tomorrow);
  expect(narrowedURL.searchParams.get("to_date")).toBe(tomorrow);
  await expect(page.getByText("No leave requests match these filters.")).toBeVisible();
  await expect(page.getByText("Leave Teacher")).toHaveCount(0);

  await page.getByRole("button", { name: "Clear filters" }).click();
  await expect(page.getByLabel("Leave requests from date")).toContainText("Any start date");
  await expect(page.getByLabel("Leave requests to date")).toContainText("Any end date");
  await expect(page.getByRole("button", { name: "Clear filters" })).toHaveCount(0);
  await expect(page.getByText("Leave Teacher")).toBeVisible();
});

test("staff leave request search is debounced and resets pagination; type and Academic Year filters reach the server", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 501, school_id: 10, username: "leave.search",
    employee_code: "EMP-LEAVE-SEARCH-01", full_name: "Search Teacher", designation: "Teacher",
    employment_status: "active", profile_complete: true, status: "active", must_change_password: false,
  }];
  const requests = Array.from({ length: 51 }, (_, index) => ({
    id: index + 1, staff_principal_id: 501, employee_code: "EMP-LEAVE-SEARCH-01",
    staff_name: "Search Teacher", leave_type_id: index === 50 ? 2 : 1,
    leave_type_name: index === 50 ? "Sick / Medical Leave" : "Casual Leave",
    start_date: schoolDateValue(), end_date: schoolDateValue(), duration_type: "full_day",
    reason: index === 50 ? "Specific keyword request" : "Routine request " + (index + 1),
    status: "pending", decision_comment: null, decided_by_username: null, decided_at: null,
    created_at: "2026-12-01T10:00:00.000Z",
  }));
  const searchTerms: string[] = [];
  page.on("request", request => {
    const url = new URL(request.url());
    if (request.method() === "GET" && url.pathname.endsWith("/school/staff-leave/requests")) {
      const term = url.searchParams.get("search") ?? "";
      if (term) searchTerms.push(term);
    }
  });
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.leave.read"], undefined, requests);
  await page.getByRole("button", { name: "Leave", exact: true }).click();
  await expect(page.getByText("Showing 1–50 of 51")).toBeVisible();
  await page.getByRole("button", { name: "Next" }).click();
  await expect(page.getByText("Showing 51–51 of 51")).toBeVisible();

  const searchRequest = page.waitForRequest(request => {
    const url = new URL(request.url());
    return request.method() === "GET" && url.pathname.endsWith("/school/staff-leave/requests") &&
      url.searchParams.get("search") === "Specific" && url.searchParams.get("page") === "1";
  });
  await page.getByRole("searchbox", { name: "Search leave requests" }).pressSequentially("Specific");
  const searchURL = new URL((await searchRequest).url());
  expect(searchURL.searchParams.get("search")).toBe("Specific");
  expect(searchURL.searchParams.get("page")).toBe("1");
  const specificRequestRow = page.getByRole("row").filter({ hasText: "Search Teacher" });
  await expect(specificRequestRow).toBeVisible();
  const specificDetails = await openLeaveRequestDetails(page, "Search Teacher");
  await expect(specificDetails.getByText("Specific keyword request")).toBeVisible();
  await page.getByRole("button", { name: "Close leave request details" }).click();
  await page.waitForTimeout(400);
  expect(searchTerms).toEqual(["Specific"]);

  const typeRequest = page.waitForRequest(request => {
    const url = new URL(request.url());
    return request.method() === "GET" && url.pathname.endsWith("/school/staff-leave/requests") &&
      url.searchParams.get("leave_type_id") === "2";
  });
  await chooseStaffSelect(page, "Filter leave requests by type", "Sick / Medical Leave");
  const typeURL = new URL((await typeRequest).url());
  expect(typeURL.searchParams.get("leave_type_id")).toBe("2");
  const filteredDetails = await openLeaveRequestDetails(page, "Search Teacher");
  await expect(filteredDetails.getByText("Specific keyword request")).toBeVisible();
  await page.getByRole("button", { name: "Close leave request details" }).click();

  const yearRequest = page.waitForRequest(request => {
    const url = new URL(request.url());
    return request.method() === "GET" && url.pathname.endsWith("/school/staff-leave/requests") &&
      url.searchParams.get("leave_type_id") === "2" &&
      url.searchParams.get("from_date") === "2026-01-01" &&
      url.searchParams.get("to_date") === "2027-12-31";
  });
  await chooseStaffSelect(page, "Filter leave requests by Academic Year", "2026–27 · 2026-01-01 to 2027-12-31");
  const yearURL = new URL((await yearRequest).url());
  expect(yearURL.searchParams.get("from_date")).toBe("2026-01-01");
  expect(yearURL.searchParams.get("to_date")).toBe("2027-12-31");

  await page.getByRole("button", { name: "Clear filters" }).click();
  await expect(page.getByRole("searchbox", { name: "Search leave requests" })).toHaveValue("");
  await expect(page.getByText("Showing 1–50 of 51")).toBeVisible();
});

test("staff leave request pagination remains stable and resets when filters reduce the result set", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 501, school_id: 10, username: "leave.pagination",
    employee_code: "EMP-LEAVE-PAGE-01", full_name: "Pagination Teacher", designation: "Teacher",
    employment_status: "active", profile_complete: true, status: "active", must_change_password: false,
  }];
  const requests = Array.from({ length: 101 }, (_, index) => ({
    id: index + 1, staff_principal_id: 501, employee_code: "EMP-LEAVE-PAGE-" + (index + 1),
    staff_name: "Pagination Teacher " + (index + 1), leave_type_id: 1, leave_type_name: "Casual Leave",
    start_date: schoolDateOffset(30 + index).toISOString().slice(0, 10),
    end_date: schoolDateOffset(30 + index).toISOString().slice(0, 10),
    duration_type: "full_day", half_day_session: null, reason: "Pagination request " + (index + 1),
    status: index === 100 ? "approved" : "pending", decision_comment: null,
    decided_by_username: null, decided_at: null, created_at: "2026-12-01T10:00:00.000Z",
  }));
  const requestedPages: Array<{ page: number; status: string }> = [];
  page.on("request", request => {
    const url = new URL(request.url());
    if (request.method() === "GET" && url.pathname.endsWith("/school/staff-leave/requests")) {
      requestedPages.push({
        page: Number(url.searchParams.get("page") ?? 1),
        status: url.searchParams.get("status") ?? "",
      });
    }
  });
  // Use the shared API fixture so its catch-all route returns this 101-row dataset.
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.leave.read"], undefined, requests);

  await page.getByRole("button", { name: "Leave", exact: true }).click();
  // The workspace defaults to All statuses so completed decisions remain visible.
  await expect(page.getByText("Showing 1–50 of 101")).toBeVisible();
  await expect(page.getByText("Pagination Teacher 101")).toBeVisible();
  await page.getByRole("button", { name: "Next" }).click();
  await expect(page.getByText("Showing 51–100 of 101")).toBeVisible();
  await expect(page.getByText("Pagination Teacher 51")).toBeVisible();
  await expect(page.getByText("Pagination Teacher 101")).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Next" })).toBeEnabled();

  const approvedRequest = page.waitForRequest(request => {
    const url = new URL(request.url());
    return request.method() === "GET" && url.pathname.endsWith("/school/staff-leave/requests") &&
      url.searchParams.get("status") === "approved";
  });
  await page.getByRole("button", { name: "Leave request status" }).click();
  await page.getByRole("option", { name: "Approved" }).click();
  const approvedURL = new URL((await approvedRequest).url());
  expect(approvedURL.searchParams.get("page")).toBe("1");
  await expect(page.getByText("Pagination Teacher 101")).toBeVisible();
  await expect(page.locator(".staff-leave-pagination")).toHaveCount(0);
  expect(requestedPages.some(item => item.page === 1 && item.status === "approved")).toBe(true);
});

test("staff leave incomplete date range shows a non-shifting hint and reversed dates block requests", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 501, school_id: 10, username: "leave.filter.validation",
    employee_code: "EMP-LEAVE-FILTER-01", full_name: "Filter Validation Teacher", designation: "Teacher",
    employment_status: "active", profile_complete: true, status: "active", must_change_password: false,
  }];
  let requestCount = 0;
  page.on("request", request => {
    const url = new URL(request.url());
    if (request.method() === "GET" && url.pathname.endsWith("/school/staff-leave/requests")) requestCount += 1;
  });
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.leave.read"]);
  await page.getByRole("button", { name: "Leave", exact: true }).click();
  await expect.poll(() => requestCount).toBeGreaterThan(0);
  await page.waitForLoadState("networkidle");
  const initialRequestCount = requestCount;

  const today = schoolDateOffset(0);
  const tomorrow = schoolDateOffset(1);
  await page.getByRole("button", { name: /Advanced filters/ }).click();
  const fromField = page.getByLabel("Leave requests from date");
  const toField = page.getByLabel("Leave requests to date");
  const fromBoxBefore = await fromField.boundingBox();
  const toBoxBefore = await toField.boundingBox();
  await fromField.click();
  await chooseCalendarDate(page.getByRole("dialog", { name: "Choose leave requests from date" }), today);
  await expect(page.getByText("Select both a From date and a To date to filter by date range.")).toBeVisible();
  await expect(fromField).not.toHaveAttribute("aria-invalid", "true");
  await expect(toField).not.toHaveAttribute("aria-invalid", "true");
  const fromBoxAfter = await fromField.boundingBox();
  const toBoxAfter = await toField.boundingBox();
  expect(Math.abs((fromBoxAfter?.y ?? 0) - (fromBoxBefore?.y ?? 0))).toBeLessThanOrEqual(1);
  expect(Math.abs((toBoxAfter?.y ?? 0) - (toBoxBefore?.y ?? 0))).toBeLessThanOrEqual(1);
  await page.waitForLoadState("networkidle");
  expect(requestCount).toBe(initialRequestCount);
  await expect(page.getByRole("button", { name: "Refresh", exact: true })).toBeDisabled();

  const validRangeRequest = page.waitForRequest(request => {
    const url = new URL(request.url());
    return request.method() === "GET" && url.pathname.endsWith("/school/staff-leave/requests") &&
      url.searchParams.get("from_date") === schoolDateISO(today) && url.searchParams.get("to_date") === schoolDateISO(tomorrow);
  });
  await toField.click();
  await chooseCalendarDate(page.getByRole("dialog", { name: "Choose leave requests to date" }), tomorrow);
  await validRangeRequest;

  await toField.click();
  await chooseCalendarDate(page.getByRole("dialog", { name: "Choose leave requests to date" }), schoolDateOffset(-1));
  await expect(toField).toHaveAttribute("aria-invalid", "true");
  await expect(toField).toHaveAttribute("aria-describedby", "leave-filter-to-date-error");
  await expect(page.getByText("The To date must be on or after the From date.")).toBeVisible();
});

test("staff leave catalogue is fixed and cannot be edited or deactivated by a school", async ({ page }) => {
  await signInAndOpenStaff(page, [{ id: 1, principal_id: 501, school_id: 10, username: "catalogue.teacher", employee_code: "EMP-CATALOGUE-01", full_name: "Catalogue Teacher", designation: "Teacher", employment_status: "active", profile_complete: true, status: "active", must_change_password: false }], undefined, ["users.read", "staff.leave.read", "staff.leave.manage_requests", "staff.leave.manage_types"]);
  await page.getByRole("button", { name: "Leave", exact: true }).click();
  await expect(page.getByRole("button", { name: "Leave types", exact: true })).toHaveCount(0);
  await page.getByRole("button", { name: "New request on behalf of staff", exact: true }).click();
  await page.getByLabel("Leave type").click();
  for (const name of ["Casual Leave", "Sick / Medical Leave", "Earned Leave", "Special Casual Leave", "Compensatory Off"]) {
    await expect(page.getByRole("option", { name, exact: true })).toBeVisible();
  }
  await expect(page.getByRole("button", { name: "Add leave type" })).toHaveCount(0);
});

test("staff directory opens the eight-tab employee profile and shows saved profile details", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 411, school_id: 10, username: "teacher.profile",
    employee_code: "EMP-PRO-01", full_name: "Profile Teacher", designation: "English Teacher",
    mobile_number: "9876543212", email: "profile.teacher@example.com",
    joining_date: "2026-04-01", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false, created_at: "2026-04-01T00:00:00.000Z",
  }];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "users.create", "users.update", "teacher_assignments.read"]);
  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.profile" }).click();
  const dialog = page.getByRole("dialog", { name: "Profile Teacher" });
  await expect(dialog.getByRole("navigation", { name: "Staff profile sections" }).getByRole("button")).toHaveCount(8);
  await expect(dialog.getByText("EMP-PRO-01").first()).toBeVisible();
  await expect(dialog.locator(".staff-profile-tabs button").first()).toHaveCSS("font-size", "12px");
  const overviewEdit = dialog.getByRole("button", { name: "Edit employee details" });
  await expect(overviewEdit.locator("svg")).toHaveCount(1);
  await expect(overviewEdit).toHaveCSS("font-size", "12px");
  // Capture while Overview is mounted; profile tabs replace their panel content.
  const overviewEditWidth = await overviewEdit.evaluate(element => element.getBoundingClientRect().width);
  const overviewEditMetrics = await overviewEdit.evaluate(element => {
    const style = getComputedStyle(element);
    return { fontSize: style.fontSize, minHeight: style.minHeight, padding: style.padding, borderRadius: style.borderRadius };
  });
  await expect(dialog.locator(".staff-profile-overview > div").first().locator("span")).toHaveCSS("font-size", "10px");
  await expect(dialog.locator(".staff-profile-overview > div").first().locator("strong")).toHaveCSS("font-size", "13px");
  await expect(dialog.locator(".staff-profile-overview > div").filter({ has: page.getByText("Employment", { exact: true }) }).locator("strong")).toHaveClass(/is-success/);
  await expect(dialog.locator(".staff-profile-overview > div").filter({ has: page.getByText("Login", { exact: true }) }).locator("strong")).toHaveClass(/is-success/);
  await dialog.getByRole("button", { name: "Personal Details" }).click();
  await expect(dialog.getByText("profile.teacher@example.com")).toBeVisible();
  await expect(dialog.locator(".staff-profile-section h3")).toHaveCSS("font-size", "14px");
  const personalEdit = dialog.getByRole("button", { name: "Edit personal details" });
  await expect(personalEdit).toHaveCSS("font-size", "12px");
  await expect(dialog.locator(".staff-profile-section dl > div").first().locator("dt")).toHaveCSS("font-size", "10px");
  await expect(dialog.locator(".staff-profile-section dl > div").first().locator("dd")).toHaveCSS("font-size", "13px");
  await expect(personalEdit.locator("svg")).toHaveCount(1);
  expect(Math.abs(await personalEdit.evaluate(element => element.getBoundingClientRect().width) - overviewEditWidth)).toBeLessThanOrEqual(1);
  const personalEditMetrics = await personalEdit.evaluate(element => {
    const style = getComputedStyle(element);
    return { fontSize: style.fontSize, minHeight: style.minHeight, padding: style.padding, borderRadius: style.borderRadius };
  });
  await personalEdit.hover();
  await expect.poll(() => personalEdit.evaluate(element => getComputedStyle(element).transform)).not.toBe("none");
  await dialog.getByRole("button", { name: "Employment" }).click();
  const employmentEdit = dialog.getByRole("button", { name: "Edit employment details" });
  await expect(employmentEdit.locator("svg")).toHaveCount(1);
  await expect(dialog.locator(".staff-profile-section h3")).toHaveCSS("font-size", "14px");
  await expect(employmentEdit).toHaveCSS("font-size", "12px");
  await expect(employmentEdit).toHaveClass(/staff-profile-employment-edit-button/);
  await expect(employmentEdit).toHaveCSS("white-space", "nowrap");
  expect(Math.abs(await employmentEdit.evaluate(element => element.getBoundingClientRect().width) - overviewEditWidth)).toBeLessThanOrEqual(1);
  const employmentEditMetrics = await employmentEdit.evaluate(element => {
    const style = getComputedStyle(element);
    return { fontSize: style.fontSize, minHeight: style.minHeight, padding: style.padding, borderRadius: style.borderRadius };
  });
  expect(personalEditMetrics).toEqual(overviewEditMetrics);
  expect(employmentEditMetrics).toEqual(overviewEditMetrics);
  await dialog.getByRole("button", { name: "Qualifications & Experience" }).click();
  await expect(dialog.getByText("No education records added yet.")).toBeVisible();
  await expect(dialog.getByText("No certifications added yet.")).toBeVisible();
  const addCertification = dialog.getByRole("button", { name: "Add certification" });
  const addExperience = dialog.getByRole("button", { name: "Add experience" });
  await expect(addCertification.locator("svg")).toHaveCount(1);
  await expect(addExperience.locator("svg")).toHaveCount(1);
  await dialog.getByRole("button", { name: "Academic Assignments" }).click();
  const assignmentNavigation = dialog.getByRole("button", { name: "Open assignments workspace" });
  await expect(assignmentNavigation).toBeVisible();
  await expect(assignmentNavigation.locator("svg")).toHaveCount(1);
  await expect(assignmentNavigation).toHaveCSS("font-size", "11px");
  expect(await assignmentNavigation.evaluate(element => getComputedStyle(element).backgroundColor)).not.toBe("rgba(0, 0, 0, 0)");
  expect(await assignmentNavigation.evaluate(element => getComputedStyle(element).borderTopWidth)).toBe("1px");
  await dialog.getByRole("button", { name: "Documents" }).click();
  await expect(dialog.getByText(/private file storage/)).toBeVisible();
});

test("staff profile edit blocks unchanged saves and validates personal email before updating", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 451, school_id: 10, username: "teacher.editflow",
    employee_code: "EMP-EDIT-01", full_name: "Edit Flow Teacher", designation: "English Teacher",
    staff_type: "teaching", mobile_number: "9876543211", email: "edit.flow@example.com",
    joining_date: "2025-04-01", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  let updateCalls = 0;
  let savedPayload: Record<string, unknown> | null = null;
  await signInAndOpenStaff(page, rows, async (_path, route) => {
    updateCalls += 1;
    savedPayload = route.request().postDataJSON() as Record<string, unknown>;
    await route.fulfill({ status: 200, json: { staff: { ...rows[0], ...savedPayload } } });
  });

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.editflow" }).click();
  const profile = page.getByRole("dialog", { name: "Edit Flow Teacher" });
  await profile.getByRole("button", { name: "Personal Details" }).click();
  await profile.getByRole("button", { name: "Edit personal details" }).click();

  const editDialog = page.getByRole("dialog", { name: "Edit employee profile" });
  const save = editDialog.getByRole("button", { name: "Save changes" });
  await save.click();
  await expect(page.getByText("No changes to save.")).toBeVisible();
  expect(updateCalls).toBe(0);

  const email = editDialog.getByLabel("Email address");
  await email.fill("invalid@");
  await save.click();
  await expect(editDialog.getByText("Enter a valid email address.")).toBeVisible();
  expect(updateCalls).toBe(0);

  await email.fill("updated.profile@example.com");
  await save.click();
  await expect(editDialog).toHaveCount(0);
  await expect(page.getByText("Employee profile and login details updated.")).toBeVisible();
  expect(updateCalls).toBe(1);
  expect(savedPayload?.email).toBe("updated.profile@example.com");
  expect(savedPayload?.principalID).toBeUndefined();
});

test("staff employment edit validates exit details and requires confirmation before saving a final working date", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 452, school_id: 10, username: "teacher.employmentflow",
    employee_code: "EMP-EMP-01", full_name: "Employment Flow Teacher", designation: "English Teacher",
    staff_type: "teaching", mobile_number: "9876543210", email: "employment.flow@example.com",
    joining_date: "2025-04-01", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  const finalDate = schoolDateOffset(30);
  const finalDateValue = [
    finalDate.getFullYear(),
    String(finalDate.getMonth() + 1).padStart(2, "0"),
    String(finalDate.getDate()).padStart(2, "0"),
  ].join("-");
  let updateCalls = 0;
  let savedPayload: Record<string, unknown> | null = null;
  await signInAndOpenStaff(page, rows, async (_path, route) => {
    updateCalls += 1;
    savedPayload = route.request().postDataJSON() as Record<string, unknown>;
    await route.fulfill({ status: 200, json: { staff: { ...rows[0], ...savedPayload } } });
  });

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.employmentflow" }).click();
  const profile = page.getByRole("dialog", { name: "Employment Flow Teacher" });
  await profile.getByRole("button", { name: "Employment" }).click();
  await profile.getByRole("button", { name: "Edit employment details" }).click();

  const editDialog = page.getByRole("dialog", { name: "Edit employee profile" });
  await chooseDatePickerValue(editDialog, "Employment end date", finalDateValue);
  const save = editDialog.getByRole("button", { name: "Save changes" });

  await save.click();
  await expect(editDialog.getByText("Choose Relieved or Terminated.")).toBeVisible();
  expect(updateCalls).toBe(0);
  await expect(page.getByRole("dialog", { name: "Confirm final working date" })).toHaveCount(0);

  await chooseStaffSelect(page, "Employment end reason", "Relieved");
  await save.click();
  const confirmation = page.getByRole("dialog", { name: "Confirm final working date" });
  await expect(confirmation.getByText(finalDateValue)).toBeVisible();
  await confirmation.getByRole("button", { name: "Cancel" }).click();
  await expect(confirmation).toHaveCount(0);
  expect(updateCalls).toBe(0);
  await expect(editDialog).toBeVisible();

  await save.click();
  const renewedConfirmation = page.getByRole("dialog", { name: "Confirm final working date" });
  await renewedConfirmation.getByRole("button", { name: "Confirm and save" }).click();
  await expect(editDialog).toHaveCount(0);
  await expect(page.getByText("Employee profile and login details updated.")).toBeVisible();
  expect(updateCalls).toBe(1);
  expect(savedPayload?.employment_end_date).toBe(finalDateValue);
  expect(savedPayload?.employment_end_reason).toBe("relieved");
  expect(savedPayload?.employment_status).toBe("active");
});

test("staff employment end date cannot be earlier than the joining date", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 453, school_id: 10, username: "teacher.employment-boundary",
    employee_code: "EMP-EMP-02", full_name: "Employment Boundary Teacher", designation: "Science Teacher",
    staff_type: "teaching", mobile_number: "9876543211", joining_date: "2025-04-01",
    employment_status: "active", profile_complete: true, status: "active", must_change_password: false,
  }];
  let updateCalls = 0;
  await signInAndOpenStaff(page, rows, async (_path, route) => {
    updateCalls += 1;
    await route.fulfill({ status: 200, json: { staff: rows[0] } });
  });

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.employment-boundary" }).click();
  const profile = page.getByRole("dialog", { name: "Employment Boundary Teacher" });
  await profile.getByRole("button", { name: "Employment" }).click();
  await profile.getByRole("button", { name: "Edit employment details" }).click();

  const editDialog = page.getByRole("dialog", { name: "Edit employee profile" });
  await editDialog.getByRole("button", { name: "Employment end date" }).click();
  const calendar = page.getByRole("dialog", { name: "Choose employment end date" });
  await calendar.getByRole("button", { name: "Choose year" }).click();
  await calendar.locator(".app-date-year-grid button").filter({ hasText: /^2025$/ }).click();
  await calendar.getByRole("button", { name: "Choose month" }).click();
  await calendar.locator(".app-date-month-grid button").filter({ hasText: /^Apr$/ }).click();

  await expect(calendar.getByRole("button", { name: "Previous month" })).toBeDisabled();
  const joiningDay = calendar.locator('[role="gridcell"] button').filter({ hasText: /^1$/ });
  await expect(joiningDay).toBeEnabled();
  await page.keyboard.press("Escape");
  await expect(calendar).toHaveCount(0);
  expect(updateCalls).toBe(0);
});

test("read-only staff profile hides every employee edit action", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 431, school_id: 10, username: "teacher.readonly",
    employee_code: "EMP-RO-01", full_name: "Read Only Teacher", designation: "Science Teacher",
    mobile_number: "9876543218", email: "readonly.teacher@example.com",
    joining_date: "2025-04-01", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  await signInAndOpenStaff(page, rows, undefined, ["users.read"]);
  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await expect(page.getByRole("button", { name: /Edit employee profile for teacher.readonly/ })).toHaveCount(0);
  await page.getByRole("button", { name: "View profile for teacher.readonly" }).click();

  const dialog = page.getByRole("dialog", { name: "Read Only Teacher" });
  await expect(dialog.getByRole("button", { name: "Edit employee details" })).toHaveCount(0);
  await dialog.getByRole("button", { name: "Personal Details" }).click();
  await expect(dialog.getByRole("button", { name: "Edit personal details" })).toHaveCount(0);
  await dialog.getByRole("button", { name: "Employment" }).click();
  await expect(dialog.getByRole("button", { name: "Edit employment details" })).toHaveCount(0);
  await dialog.getByRole("button", { name: "Academic Assignments" }).click();
  await expect(dialog.getByRole("button", { name: "Open assignments workspace" })).toHaveCount(0);
  await expect(dialog.getByText("You do not have permission to view academic assignments.")).toBeVisible();
});


test("add staff wizard validates each step before allowing progress", async ({ page }) => {
  await signInAndOpenStaff(page, []);
  await page.getByRole("button", { name: "Add staff", exact: true }).click();
  const dialog = page.getByRole("dialog", { name: "Add employee" });
  await expect(dialog.getByText("New Teaching employees receive the standard Teacher role automatically and require roles.assign. Non-teaching employees receive no default role; grant any additional access from Account & Access after creation.")).toBeVisible();
  await dialog.getByRole("button", { name: "Continue" }).click();
  await expect(dialog.getByText("Enter the employee full name (up to 160 characters).")).toBeVisible();
  await expect(dialog.getByText("Use 1–32 letters, numbers, dots, underscores or hyphens.")).toBeVisible();
  await expect(dialog.getByText("Enter one mobile number with 10–15 digits.")).toBeVisible();

  await dialog.getByLabel("Full name").fill("Validation Teacher");
  await dialog.getByLabel("Employee code").fill("EMP-VAL-01");
  await dialog.getByLabel("Mobile number").fill("9876543219");
  await dialog.getByRole("button", { name: "Continue" }).click();
  await expect(dialog.getByText("Choose Teaching or Non-teaching staff.")).toBeVisible();
  await dialog.getByRole("button", { name: "Staff type" }).click();
  await page.locator(".app-select-popup").getByRole("option", { name: "Teaching", exact: true }).click();
  await dialog.getByRole("button", { name: "Continue" }).click();
  await dialog.getByRole("button", { name: "Continue" }).click();
  await expect(dialog.getByText("Enter a designation (up to 100 characters).")).toBeVisible();

  await dialog.getByLabel("Designation").fill("Class Teacher");
  await dialog.getByRole("button", { name: "Continue" }).click();
  await dialog.getByRole("button", { name: "Continue" }).click();
  await expect(dialog.getByText("Use 3–32 lowercase letters, numbers, dots, underscores or hyphens; start with a letter or number.")).toBeVisible();
  await expect(dialog.getByText("Password must contain at least 12 characters.")).toBeVisible();

  await dialog.getByLabel("Login username").fill(".validation");
  await dialog.getByLabel("Initial password").fill("E2E-Strong-Password-2026");
  await dialog.getByRole("button", { name: "Continue" }).click();
  await expect(dialog.getByText("Use 3–32 lowercase letters, numbers, dots, underscores or hyphens; start with a letter or number.")).toBeVisible();
  await expect(dialog.getByRole("heading", { name: "Review & create" })).toHaveCount(0);

  await dialog.getByLabel("Login username").fill("validation.teacher");
  await dialog.getByLabel("Initial password").fill("short");
  await dialog.getByRole("button", { name: "Continue" }).click();
  await expect(dialog.getByText("Password must contain at least 12 characters.")).toBeVisible();
  await expect(dialog.getByRole("heading", { name: "Review & create" })).toHaveCount(0);

  await dialog.getByLabel("Initial password").fill("E2E-Strong-Password-2026");
  await dialog.getByRole("button", { name: "Continue" }).click();
  await expect(dialog.getByRole("heading", { name: "Review & create" })).toBeVisible();
});


test("staff modal traps focus from its dialog container and restores focus to its trigger", async ({ page }) => {
  await signInAndOpenStaff(page, [], undefined, ["users.read", "users.create"]);
  const trigger = page.getByRole("button", { name: "Add staff", exact: true });
  await trigger.focus();
  await trigger.click();

  const dialog = page.getByRole("dialog", { name: "Add employee" });
  const close = dialog.getByRole("button", { name: "Close dialog" });
  const continueButton = dialog.getByRole("button", { name: "Continue" });
  await expect(dialog).toBeFocused();

  // Initial focus is on the dialog container; reverse tab must wrap to the
  // last visible control rather than escaping the modal or landing on hidden fields.
  await page.keyboard.press("Shift+Tab");
  await expect(continueButton).toBeFocused();
  await page.keyboard.press("Tab");
  await expect(close).toBeFocused();

  await page.keyboard.press("Escape");
  await expect(dialog).toHaveCount(0);
  await expect(trigger).toBeFocused();
});


test("staff profile email validation rejects malformed address components", async ({ page }) => {
  await signInAndOpenStaff(page, [], async (_path, route) => {
    await route.fulfill({ status: 201, json: { staff: { id: 93, principal_id: 293, school_id: 10, username: "email.teacher", employee_code: "EMP-EMAIL", full_name: "Email Teacher", designation: "Class Teacher", mobile_number: "9876543210", employment_status: "active", profile_complete: true, status: "active", must_change_password: true } } });
  });
  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "Add staff" }).click();
  const dialog = page.getByRole("dialog", { name: "Add employee" });
  await dialog.getByLabel("Full name").fill("Email Teacher");
  await dialog.getByLabel("Employee code").fill("EMP-EMAIL");
  await dialog.getByLabel("Mobile number").fill("9876543210");
  const email = dialog.getByLabel("Email address");
  for (const invalid of ["teacher@domain..com", "teacher..name@domain.com", "teacher@domain.com.", "teacher@-domain.com"]) {
    await email.fill(invalid);
    await dialog.getByRole("button", { name: "Continue" }).click();
    await expect(dialog.getByText("Enter a valid email address.")).toBeVisible();
  }
  await email.fill("a@b.c");
  await dialog.getByRole("button", { name: "Staff type" }).click();
  await page.locator(".app-select-popup").getByRole("option", { name: "Teaching", exact: true }).click();
  await dialog.getByRole("button", { name: "Continue" }).click();
  await expect(dialog.getByText("Enter a valid email address.")).toHaveCount(0);
  await expect(dialog.getByLabel("Designation")).toBeVisible();
  await dialog.getByRole("button", { name: "Back" }).click();
  await email.fill("é@例子.测试");
  await dialog.getByRole("button", { name: "Continue" }).click();
  await expect(dialog.getByText("Enter a valid email address.")).toHaveCount(0);
  await expect(dialog.getByLabel("Designation")).toBeVisible();
  await dialog.getByRole("button", { name: "Back" }).click();
  const tooLongUnicodeEmail = "é".repeat(251) + "@x.y";
  await email.fill(tooLongUnicodeEmail);
  await expect(email).toHaveValue("é".repeat(251) + "@x.");
  const maxLengthUnicodeEmail = "é".repeat(250) + "@x.y";
  await email.fill(maxLengthUnicodeEmail);
  await expect(email).toHaveValue(maxLengthUnicodeEmail);
  await dialog.getByRole("button", { name: "Continue" }).click();
  await expect(dialog.getByText("Enter a valid email address.")).toHaveCount(0);
  await expect(dialog.getByLabel("Designation")).toBeVisible();
});

test("staff profile creation accepts Unicode names and designations at database character limits", async ({ page }) => {
  const created: Array<Record<string, unknown>> = [];
  await signInAndOpenStaff(page, [], async (_path, route) => {
    created.push(route.request().postDataJSON() as Record<string, unknown>);
    await route.fulfill({ status: 201, json: { staff: {
      id: 91, principal_id: 291, school_id: 10, username: "unicode.teacher",
      employee_code: "EMP-UNICODE", full_name: created[0].full_name,
      designation: created[0].designation, mobile_number: "9876543210",
      employment_status: "active", profile_complete: true, status: "active",
      must_change_password: true,
    } } });
  });

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "Add staff" }).click();
  const dialog = page.getByRole("dialog", { name: "Add employee" });
  const fullName = "🔤".repeat(160);
  const designation = "📚".repeat(100);
  const fullNameInput = dialog.getByLabel("Full name");
  await fullNameInput.fill("🔤".repeat(161));
  await expect(fullNameInput).toHaveValue(fullName);
  await fullNameInput.fill(fullName);
  await dialog.getByLabel("Employee code").fill("EMP-UNICODE");
  await dialog.getByLabel("Mobile number").fill("9876543210");
  await dialog.getByRole("button", { name: "Staff type" }).click();
  await page.locator(".app-select-popup").getByRole("option", { name: "Teaching", exact: true }).click();
  await dialog.getByRole("button", { name: "Continue" }).click();
  const designationInput = dialog.getByLabel("Designation");
  await designationInput.fill("📚".repeat(101));
  await expect(designationInput).toHaveValue(designation);
  await designationInput.fill(designation);
  await dialog.getByRole("button", { name: "Continue" }).click();
  await dialog.getByLabel("Login username").fill("unicode.teacher");
  await dialog.getByLabel("Initial password").fill("E2E-Strong-Password-2026");
  await dialog.getByRole("button", { name: "Continue" }).click();

  await expect(dialog.getByRole("heading", { name: "Review & create" })).toBeVisible();
  await dialog.getByRole("button", { name: "Create employee" }).click();
  await expect.poll(() => created.length).toBe(1);
  expect(Array.from(String(created[0].full_name)).length).toBe(160);
  expect(Array.from(String(created[0].designation)).length).toBe(100);
  expect(created[0].staff_type).toBe("teaching");
  expect(created[0].full_name).toBe(fullName);
  expect(created[0].designation).toBe(designation);
  await expect(page.getByRole("dialog", { name: "Share staff login credentials" })).toBeVisible();
});

test("shared date picker preserves years below 100 and navigates across month boundaries", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 710, school_id: 10, username: "teacher.early-date",
    employee_code: "EMP-EARLY-DATE", full_name: "Early Date Teacher", designation: "History Teacher",
    mobile_number: "9876543210", joining_date: "0001-02-28", employment_status: "active",
    profile_complete: true, status: "active", must_change_password: false,
  }];
  await signInAndOpenStaff(page, rows);
  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "Edit employee profile for teacher.early-date" }).click();
  const dialog = page.getByRole("dialog", { name: "Edit employee profile" });
  await dialog.getByRole("button", { name: "Joining date" }).click();
  const calendar = dialog.getByRole("dialog", { name: "Choose joining date" });
  await expect(calendar.getByRole("button", { name: "Choose year" })).toHaveText("1");
  const activeDate = calendar.locator(".app-date-day[tabindex='0']");
  await expect(activeDate).toHaveText("28");
  await activeDate.press("ArrowRight");
  await expect(calendar.getByRole("button", { name: "Choose month" })).toHaveText("March");
  const nextDate = calendar.locator(".app-date-day[tabindex='0']");
  await expect(nextDate).toHaveText("1");
  await nextDate.click();
  await expect(dialog.locator('input[name="joining_date"]')).toHaveValue("0001-03-01");
});

test("staff creation uses the shared school-timezone date picker and clears the credential handoff after copying", async ({ page }) => {
  await page.context().grantPermissions(["clipboard-read", "clipboard-write"]);
  const created: Array<Record<string, unknown>> = [];
  const rows: Array<Record<string, unknown>> = [];
  await signInAndOpenStaff(page, rows, async (_path, route) => {
    const payload = route.request().postDataJSON() as Record<string, unknown>;
    created.push(payload);
    rows.push({
      id: 1, principal_id: 201, school_id: 10, username: payload.username,
      employee_code: payload.employee_code, full_name: payload.full_name,
      designation: payload.designation, mobile_number: payload.mobile_number,
      joining_date: payload.joining_date, employment_status: "active",
      profile_complete: true, status: "active", must_change_password: true,
      created_at: "2026-11-21T00:00:00.000Z",
    });
    await route.fulfill({ json: { staff: rows[0] } });
  });

  await expect(page.getByRole("heading", { name: "Staff Management" })).toBeVisible();
  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await expect(page.getByRole("textbox", { name: "Search staff by name, code, designation, mobile or username" })).toBeVisible();
  await page.getByRole("button", { name: "Add staff" }).click();
  const dialog = page.getByRole("dialog", { name: "Add employee" });
  await dialog.getByLabel("Full name").fill("Teacher One");
  await dialog.getByLabel("Employee code").fill("EMP-001");
  await dialog.getByLabel("Mobile number").fill("9876543210");
  await dialog.getByRole("button", { name: "Staff type" }).click();
  await page.locator(".app-select-popup").getByRole("option", { name: "Teaching", exact: true }).click();
  await dialog.getByRole("button", { name: "Continue" }).click();

  await dialog.getByLabel("Designation").fill("Class Teacher");
  await dialog.getByRole("button", { name: "Joining date" }).click();
  const calendar = dialog.getByRole("dialog", { name: "Choose joining date" });
  await expect(calendar.locator(".app-date-day[tabindex='0']")).toBeFocused();
  await calendar.getByRole("button", { name: "Choose year" }).click();
  await expect(calendar.locator(".app-date-header strong")).toHaveText(/\d{4}–\d{4}/);
  await expect(calendar.locator(".app-date-year-grid button", { hasText: "2028" })).toBeDisabled();
  await calendar.locator(".app-date-year-grid button[aria-pressed='true']").click();
  await calendar.locator(".app-date-day[tabindex='0']").press("ArrowRight");
  await expect(calendar.locator(".app-date-day[tabindex='0']")).toBeFocused();
  await calendar.getByRole("button", { name: "Choose month" }).click();
  await expect(calendar.locator(".app-date-month-grid button[aria-pressed='true']")).toBeFocused();
  await calendar.locator(".app-date-month-grid button[aria-pressed='true']").click();
  await expect(calendar.locator(".app-date-day[tabindex='0']")).toBeFocused();
  await calendar.getByRole("button", { name: "Choose year" }).click();
  await calendar.locator(".app-date-year-grid button[aria-pressed='true']").click();
  await expect(calendar.locator(".app-date-day[tabindex='0']")).toBeFocused();
  await dialog.getByRole("button", { name: "Today", exact: true }).click();
  await dialog.getByRole("button", { name: "Continue" }).click();

  await dialog.getByLabel("Login username").fill("teacher.one");
  await dialog.getByLabel("Initial password").fill("E2E-Strong-Password-2026");
  await dialog.getByRole("button", { name: "Continue" }).click();
  await expect(dialog.getByRole("heading", { name: "Review & create" })).toBeVisible();
  await expect(dialog.getByText("Teacher One", { exact: true })).toBeVisible();
  await expect(dialog.getByText("EMP-001", { exact: true })).toBeVisible();
  await expect(dialog.getByText("teacher.one", { exact: true })).toBeVisible();
  await dialog.getByRole("button", { name: "Create employee" }).click();

  await expect.poll(() => created.length).toBe(1);
  expect(created[0].joining_date).toBe(schoolDateValue());
  await expect(dialog).toHaveCount(0);
  const handoff = page.getByRole("dialog", { name: "Share staff login credentials" });
  await expect(handoff).toBeVisible();
  await expect(handoff.getByText("teacher.one")).toBeVisible();
  await expect(handoff.getByRole("button", { name: "Copy credentials" })).toBeVisible();
  await handoff.getByRole("button", { name: "Copy credentials" }).click();
  await expect.poll(() => page.evaluate(() => navigator.clipboard.readText())).toContain("Temporary password: E2E-Strong-Password-2026");
  await expect(handoff).toHaveCount(0);

  // A second successful creation can explicitly defer sharing; the one-time
  // password handoff must be cleared just as it is after a successful copy.
  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "Add staff" }).click();
  const secondDialog = page.getByRole("dialog", { name: "Add employee" });
  await secondDialog.getByLabel("Full name").fill("Teacher Two");
  await secondDialog.getByLabel("Employee code").fill("EMP-002");
  await secondDialog.getByLabel("Mobile number").fill("9876543212");
  await secondDialog.getByRole("button", { name: "Staff type" }).click();
  await page.locator(".app-select-popup").getByRole("option", { name: "Non-teaching", exact: true }).click();
  await secondDialog.getByRole("button", { name: "Continue" }).click();
  await secondDialog.getByLabel("Designation").fill("Science Teacher");
  await secondDialog.getByRole("button", { name: "Continue" }).click();
  await secondDialog.getByLabel("Login username").fill("teacher.two");
  await secondDialog.getByLabel("Initial password").fill("E2E-Strong-Password-2027");
  await secondDialog.getByRole("button", { name: "Continue" }).click();
  await secondDialog.getByRole("button", { name: "Create employee" }).click();
  await expect.poll(() => created.length).toBe(2);
  expect(created[1].staff_type).toBe("non_teaching");
  const deferredHandoff = page.getByRole("dialog", { name: "Share staff login credentials" });
  await expect(deferredHandoff).toBeVisible();
  await deferredHandoff.getByRole("button", { name: "Do this later" }).click();
  await expect(deferredHandoff).toHaveCount(0);

  // A clipboard denial must not falsely report success or discard the one-time handoff.
  await page.getByRole("button", { name: "Add staff" }).click();
  const thirdDialog = page.getByRole("dialog", { name: "Add employee" });
  await thirdDialog.getByLabel("Full name").fill("Teacher Three");
  await thirdDialog.getByLabel("Employee code").fill("EMP-003");
  await thirdDialog.getByLabel("Mobile number").fill("9876543213");
  await thirdDialog.getByRole("button", { name: "Staff type" }).click();
  await page.locator(".app-select-popup").getByRole("option", { name: "Teaching", exact: true }).click();
  await thirdDialog.getByRole("button", { name: "Continue" }).click();
  await thirdDialog.getByLabel("Designation").fill("Science Teacher");
  await thirdDialog.getByRole("button", { name: "Continue" }).click();
  await thirdDialog.getByLabel("Login username").fill("teacher.three");
  await thirdDialog.getByLabel("Initial password").fill("E2E-Strong-Password-2028");
  await thirdDialog.getByRole("button", { name: "Continue" }).click();
  await thirdDialog.getByRole("button", { name: "Create employee" }).click();
  await expect.poll(() => created.length).toBe(3);
  const failedCopyHandoff = page.getByRole("dialog", { name: "Share staff login credentials" });
  await page.evaluate(() => Object.defineProperty(navigator, "clipboard", {
    configurable: true,
    value: { writeText: async () => { throw new Error("Clipboard permission denied"); } },
  }));
  await failedCopyHandoff.getByRole("button", { name: "Copy credentials" }).click();
  await expect(page.getByText("Clipboard access is unavailable. Use the password-reset flow if needed.")).toBeVisible();
  await expect(failedCopyHandoff).toBeVisible();
  await expect(failedCopyHandoff.getByText("teacher.three")).toBeVisible();
  await failedCopyHandoff.getByRole("button", { name: "Do this later" }).click();
  await expect(failedCopyHandoff).toHaveCount(0);
  await expect(page.locator('input[type="date"]')).toHaveCount(0);
});

test("staff creation keeps entered details after failure and blocks concurrent duplicate submits", async ({ page }) => {
  let attempts = 0;
  let releaseCreate: (() => void) | undefined;
  await signInAndOpenStaff(page, [], async (_path, route) => {
    attempts += 1;
    if (attempts === 1) {
      await route.fulfill({ status: 503, json: { message: "Staff account creation is temporarily unavailable." } });
      return;
    }
    const payload = route.request().postDataJSON() as Record<string, unknown>;
    await new Promise<void>(resolve => { releaseCreate = resolve; });
    await route.fulfill({ status: 201, json: { staff: {
      id: 1, principal_id: 601, school_id: 10, username: payload.username,
      employee_code: payload.employee_code, full_name: payload.full_name,
      designation: payload.designation, mobile_number: payload.mobile_number,
      employment_status: "active", profile_complete: true, status: "active",
      must_change_password: true,
    } } });
  });

  await page.getByRole("button", { name: "Add staff", exact: true }).click();
  const dialog = page.getByRole("dialog", { name: "Add employee" });
  await dialog.getByLabel("Full name").fill("Retry Teacher");
  await dialog.getByLabel("Employee code").fill("EMP-RETRY-01");
  await dialog.getByLabel("Mobile number").fill("9876543211");
  await dialog.getByRole("button", { name: "Staff type" }).click();
  await page.locator(".app-select-popup").getByRole("option", { name: "Teaching", exact: true }).click();
  await dialog.getByRole("button", { name: "Continue" }).click();
  await dialog.getByLabel("Designation").fill("English Teacher");
  await dialog.getByRole("button", { name: "Continue" }).click();
  await dialog.getByLabel("Login username").fill("retry.teacher");
  await dialog.getByLabel("Initial password").fill("E2E-Strong-Password-2028");
  await dialog.getByRole("button", { name: "Continue" }).click();

  await dialog.getByRole("button", { name: "Create employee" }).click();
  await expect(dialog.getByText("Staff account creation is temporarily unavailable.")).toBeVisible();
  await expect(dialog.getByLabel("Full name")).toHaveValue("Retry Teacher");
  await expect(dialog.getByLabel("Employee code")).toHaveValue("EMP-RETRY-01");
  await expect(dialog.getByLabel("Login username")).toHaveValue("retry.teacher");
  await expect(dialog.getByLabel("Initial password")).toHaveValue("E2E-Strong-Password-2028");

  await dialog.getByRole("button", { name: "Create employee" }).click();
  await expect.poll(() => attempts).toBe(2);
  const createButton = dialog.getByRole("button", { name: "Creating…" });
  await expect(createButton).toBeDisabled();
  await dialog.locator("form").evaluate(form => (form as HTMLFormElement).requestSubmit());
  expect(attempts).toBe(2);
  releaseCreate?.();
  await expect(dialog).toHaveCount(0);
  await expect(page.getByRole("dialog", { name: "Share staff login credentials" })).toBeVisible();
});

test("staff creation returns server field conflicts to the correct wizard step", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [];
  const attempts: Array<Record<string, unknown>> = [];
  await signInAndOpenStaff(page, rows, async (_path, route) => {
    const payload = route.request().postDataJSON() as Record<string, unknown>;
    attempts.push(payload);
    if (attempts.length === 1) {
      await route.fulfill({ status: 409, json: {
        status: "error", code: "employee_code_taken",
        message: "This employee code is already used in this school",
      } });
      return;
    }
    if (attempts.length === 2) {
      await route.fulfill({ status: 409, json: { status: "error", message: "This username is already in use" } });
      return;
    }
    if (attempts.length === 3) {
      await route.fulfill({ status: 400, json: { status: "error", message: "This password has appeared in known data breaches. Choose a different password." } });
      return;
    }
    if (attempts.length === 4) {
      await route.fulfill({ status: 503, json: { status: "error", message: "Password safety verification is temporarily unavailable. Try again shortly." } });
      return;
    }
    const saved = {
      id: 1, principal_id: 611, school_id: 10, username: payload.username,
      employee_code: payload.employee_code, full_name: payload.full_name,
      designation: payload.designation, mobile_number: payload.mobile_number,
      staff_type: payload.staff_type, employment_status: "active",
      profile_complete: true, status: "active", must_change_password: true,
    };
    rows.push(saved);
    await route.fulfill({ status: 201, json: { staff: saved } });
  });

  await page.getByRole("button", { name: "Add staff", exact: true }).click();
  const dialog = page.getByRole("dialog", { name: "Add employee" });
  await dialog.getByLabel("Full name").fill("Conflict Teacher");
  await dialog.getByLabel("Employee code").fill("EMP-DUP-01");
  await dialog.getByLabel("Mobile number").fill("9876543218");
  await dialog.getByRole("button", { name: "Staff type" }).click();
  await page.locator(".app-select-popup").getByRole("option", { name: "Teaching", exact: true }).click();
  await dialog.getByRole("button", { name: "Continue" }).click();
  await dialog.getByLabel("Designation").fill("Class Teacher");
  await dialog.getByRole("button", { name: "Continue" }).click();
  await dialog.getByLabel("Login username").fill("conflict.teacher");
  await dialog.getByLabel("Initial password").fill("E2E-Strong-Password-2026");
  await dialog.getByRole("button", { name: "Continue" }).click();
  await dialog.getByRole("button", { name: "Create employee" }).click();

  await expect.poll(() => attempts.length).toBe(1);
  await expect(dialog.getByLabel("Employee code")).toBeVisible();
  await expect(dialog.getByText("This employee code is already used in this school.")).toBeVisible();
  await expect(dialog.getByLabel("Full name")).toHaveValue("Conflict Teacher");
  await expect(dialog.getByLabel("Employee code")).toHaveValue("EMP-DUP-01");
  await expect(dialog.getByLabel("Mobile number")).toHaveValue("9876543218");
  await expect(dialog.getByLabel("Designation")).toHaveValue("Class Teacher");
  await expect(dialog.getByLabel("Login username")).toHaveValue("conflict.teacher");

  await dialog.getByLabel("Employee code").fill("EMP-UNIQUE-01");
  await expect(dialog.getByText("This employee code is already used in this school.")).toHaveCount(0);
  await dialog.getByRole("button", { name: "Continue" }).click();
  await dialog.getByRole("button", { name: "Continue" }).click();
  await dialog.getByRole("button", { name: "Continue" }).click();
  await dialog.getByRole("button", { name: "Create employee" }).click();

  await expect.poll(() => attempts.length).toBe(2);
  await expect(dialog.getByLabel("Login username")).toBeVisible();
  await expect(dialog.getByText("This username is already in use.")).toBeVisible();
  await expect(dialog.getByLabel("Login username")).toHaveValue("conflict.teacher");
  await dialog.getByLabel("Login username").fill("unique.teacher");
  await dialog.getByRole("button", { name: "Continue" }).click();
  await dialog.getByRole("button", { name: "Create employee" }).click();

  await expect.poll(() => attempts.length).toBe(3);
  await expect(dialog.getByLabel("Initial password")).toBeVisible();
  await expect(dialog.getByText("This password has appeared in known data breaches. Choose a different password.")).toBeVisible();
  await dialog.getByLabel("Initial password").fill("E2E-Another-Strong-Password-2026");
  await dialog.getByRole("button", { name: "Continue" }).click();
  await dialog.getByRole("button", { name: "Create employee" }).click();

  await expect.poll(() => attempts.length).toBe(4);
  await expect(dialog.getByLabel("Initial password")).toBeVisible();
  await expect(dialog.getByText("Password safety verification is temporarily unavailable. Try again shortly.")).toBeVisible();
  await expect(dialog.getByLabel("Initial password")).toHaveValue("E2E-Another-Strong-Password-2026");
  // A server-side field error returns the wizard to Login & Access (step 3).
  // Revalidate that step before proceeding to the final review screen.
  await dialog.getByRole("button", { name: "Continue" }).click();
  await dialog.getByRole("button", { name: "Create employee" }).click();

  await expect.poll(() => attempts.length).toBe(5);
  expect(attempts[1].employee_code).toBe("EMP-UNIQUE-01");
  expect(attempts[2].username).toBe("unique.teacher");
  expect(attempts[3].initial_password).toBe("E2E-Another-Strong-Password-2026");
  expect(attempts[4].initial_password).toBe("E2E-Another-Strong-Password-2026");
  await expect(dialog).toHaveCount(0);
  await expect(page.getByRole("dialog", { name: "Share staff login credentials" })).toBeVisible();
});


test("disabling a staff account requires explicit confirmation and refreshes its status", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 516, school_id: 10, username: "disable.teacher",
    employee_code: "EMP-DISABLE-01", full_name: "Disable Teacher", designation: "Teacher",
    mobile_number: "9876543214", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  let disableCalls = 0;
  let holdDisable = false;
  let releaseDisable!: () => void;
  const pendingDisable = new Promise<void>(resolve => { releaseDisable = resolve; });
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "users.disable", "users.update"]);
  await page.route("**/api/school/staff/516", async route => {
    if (route.request().method() === "DELETE") {
      disableCalls += 1;
      if (holdDisable) await pendingDisable;
      rows[0].status = "disabled";
      await route.fulfill({ json: { message: "Staff account disabled." } });
      return;
    }
    await route.fallback();
  });

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  const staffRow = page.locator("tr").filter({ hasText: "EMP-DISABLE-01" });
  await expect(staffRow).toBeVisible();
  await staffRow.getByRole("button", { name: "Disable disable.teacher" }).click();
  const cancelled = page.getByRole("dialog", { name: "Disable staff account?" });
  await expect(cancelled).toContainText("active sessions will be revoked");
  await cancelled.getByRole("button", { name: "Cancel", exact: true }).click();
  expect(disableCalls).toBe(0);
  await expect(staffRow).toContainText("Active");

  await staffRow.getByRole("button", { name: "Disable disable.teacher" }).click();
  const confirmation = page.getByRole("dialog", { name: "Disable staff account?" });
  holdDisable = true;
  const confirmButton = confirmation.locator("button.app-modal-confirm");
  await confirmButton.click();
  await expect(confirmButton).toBeDisabled();
  await expect(confirmation.getByRole("button", { name: "Close dialog" })).toBeDisabled();
  await expect(confirmation.getByRole("button", { name: "Cancel", exact: true })).toBeDisabled();
  await page.keyboard.press("Escape");
  await expect(confirmation).toBeVisible();
  await page.locator(".app-modal-backdrop").last().click({ position: { x: 4, y: 4 } });
  await expect(confirmation).toBeVisible();
  await confirmButton.evaluate((element: HTMLButtonElement) => {
    element.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true }));
  });
  await expect.poll(() => disableCalls).toBe(1);
  releaseDisable();
  await expect(page.getByText("disable.teacher has been disabled and active sessions revoked.")).toBeVisible();
  expect(disableCalls).toBe(1);
  await expect(staffRow.getByRole("button", { name: "Enable disable.teacher" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Disable disable.teacher" })).toHaveCount(0);
});

test("staff password reset validates a strong temporary password and offers a one-time credential handoff", async ({ page }) => {
  await page.context().grantPermissions(["clipboard-read", "clipboard-write"]);
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 517, school_id: 10, username: "reset.teacher",
    employee_code: "EMP-RESET-01", full_name: "Reset Teacher", designation: "Teacher",
    mobile_number: "9876543216", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  let resetCalls = 0;
  let submittedPayload: Record<string, unknown> | null = null;
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "users.password_reset"]);
  await page.route("**/api/school/staff/517/password/reset", async route => {
    if (route.request().method() !== "POST") { await route.fallback(); return; }
    resetCalls += 1;
    submittedPayload = route.request().postDataJSON() as Record<string, unknown>;
    await route.fulfill({ json: { message: "Password reset." } });
  });

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "Reset password for reset.teacher" }).click();
  const resetDialog = page.getByRole("dialog", { name: "Reset staff password" });
  const password = resetDialog.getByLabel("New temporary password");
  await password.fill("short");
  await resetDialog.getByRole("button", { name: "Reset password", exact: true }).click();
  await expect(resetDialog.getByText("Password must contain at least 12 characters.")).toBeVisible();
  expect(resetCalls).toBe(0);

  await password.fill("StrongTempPass!2026");
  await expect(resetDialog.getByText("Password must contain at least 12 characters.")).toHaveCount(0);
  await resetDialog.getByRole("button", { name: "Reset password", exact: true }).click();
  await expect(page.getByText("Password reset. The staff member must change it at next sign-in.")).toBeVisible();
  expect(resetCalls).toBe(1);
  expect(submittedPayload).toEqual({ new_password: "StrongTempPass!2026" });
  await expect(resetDialog).toHaveCount(0);
  const handoff = page.getByRole("dialog", { name: "Share staff login credentials" });
  await expect(handoff).toBeVisible();
  await expect(handoff.getByText("Reset Teacher")).toBeVisible();
  await expect(handoff.getByText("reset.teacher")).toBeVisible();
  await expect(handoff.getByText("StrongTempPass!2026")).toBeVisible();
  await handoff.getByRole("button", { name: "Copy credentials" }).click();
  await expect.poll(() => page.evaluate(() => navigator.clipboard.readText())).toContain("Temporary password: StrongTempPass!2026");
  await expect(handoff).toHaveCount(0);
});

test("staff password reset ignores a second submit while the request is pending", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 520, school_id: 10, username: "reset.double",
    employee_code: "EMP-RESET-DOUBLE", full_name: "Reset Double", designation: "Teacher",
    mobile_number: "9876543219", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  let resetCalls = 0;
  let releaseReset!: () => void;
  const pendingReset = new Promise<void>(resolve => { releaseReset = resolve; });
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "users.password_reset"]);
  await page.route("**/api/school/staff/520/password/reset", async route => {
    if (route.request().method() !== "POST") { await route.fallback(); return; }
    resetCalls += 1;
    await pendingReset;
    await route.fulfill({ json: { message: "Password reset." } });
  });

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "Reset password for reset.double" }).click();
  const dialog = page.getByRole("dialog", { name: "Reset staff password" });
  await dialog.getByLabel("New temporary password").fill("StrongTempPass!2026");
  const submit = dialog.getByRole("button", { name: "Reset password", exact: true });
  await submit.click();
  await expect(dialog.getByRole("button", { name: "Saving…" })).toBeDisabled();
  await expect(dialog.getByRole("button", { name: "Close dialog" })).toBeDisabled();
  await page.keyboard.press("Escape");
  await expect(dialog).toBeVisible();
  await page.locator(".app-modal-backdrop").last().click({ position: { x: 4, y: 4 } });
  await expect(dialog).toBeVisible();
  await dialog.locator("form").evaluate((form: HTMLFormElement) => form.requestSubmit());
  await page.waitForTimeout(150);
  expect(resetCalls).toBe(1);
  releaseReset();
  await expect(page.getByText("Password reset. The staff member must change it at next sign-in.")).toBeVisible();
  expect(resetCalls).toBe(1);
  const handoff = page.getByRole("dialog", { name: "Share staff login credentials" });
  await expect(handoff).toBeVisible();
  await handoff.getByRole("button", { name: "Do this later" }).click();
  await expect(handoff).toHaveCount(0);
});

test("enabling a disabled staff account validates a temporary password and enforces next sign-in change", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 518, school_id: 10, username: "enable.teacher",
    employee_code: "EMP-ENABLE-01", full_name: "Enable Teacher", designation: "Teacher",
    mobile_number: "9876543217", employment_status: "active", profile_complete: true,
    status: "disabled", must_change_password: false,
  }];
  let enableCalls = 0;
  let submittedPayload: Record<string, unknown> | null = null;
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "users.update", "users.disable"]);
  await page.route("**/api/school/staff/518/enable", async route => {
    if (route.request().method() !== "POST") { await route.fallback(); return; }
    enableCalls += 1;
    submittedPayload = route.request().postDataJSON() as Record<string, unknown>;
    rows[0].status = "active";
    rows[0].must_change_password = true;
    await route.fulfill({ json: { message: "Staff account enabled." } });
  });

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  const staffRow = page.locator("tr").filter({ hasText: "EMP-ENABLE-01" });
  await expect(staffRow).toBeVisible();
  await staffRow.getByRole("button", { name: "Enable enable.teacher" }).click();
  const enableDialog = page.getByRole("dialog", { name: "Enable staff account" });
  const password = enableDialog.getByLabel("Temporary password");
  await password.fill("short");
  await enableDialog.getByRole("button", { name: "Enable account", exact: true }).click();
  await expect(enableDialog.getByText("Password must contain at least 12 characters.")).toBeVisible();
  expect(enableCalls).toBe(0);

  await password.fill("EnableTempPass!2026");
  await enableDialog.getByRole("button", { name: "Enable account", exact: true }).click();
  await expect(page.getByText("Staff account enabled. A password change is required at next sign-in.")).toBeVisible();
  expect(enableCalls).toBe(1);
  expect(submittedPayload).toEqual({ temporary_password: "EnableTempPass!2026" });
  await expect(staffRow.getByRole("button", { name: "Disable enable.teacher" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Enable enable.teacher" })).toHaveCount(0);
});

test("enabling a staff account ignores a second submit while the request is pending", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 521, school_id: 10, username: "enable.double",
    employee_code: "EMP-ENABLE-DOUBLE", full_name: "Enable Double", designation: "Teacher",
    mobile_number: "9876543220", employment_status: "active", profile_complete: true,
    status: "disabled", must_change_password: false,
  }];
  let enableCalls = 0;
  let releaseEnable!: () => void;
  const pendingEnable = new Promise<void>(resolve => { releaseEnable = resolve; });
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "users.update"]);
  await page.route("**/api/school/staff/521/enable", async route => {
    if (route.request().method() !== "POST") { await route.fallback(); return; }
    enableCalls += 1;
    await pendingEnable;
    rows[0].status = "active";
    rows[0].must_change_password = true;
    await route.fulfill({ json: { message: "Staff account enabled." } });
  });

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  const staffRow = page.locator("tr").filter({ hasText: "EMP-ENABLE-DOUBLE" });
  await expect(staffRow).toBeVisible();
  await staffRow.getByRole("button", { name: "Enable enable.double" }).click();
  const dialog = page.getByRole("dialog", { name: "Enable staff account" });
  await dialog.getByLabel("Temporary password").fill("EnableTempPass!2026");
  const submit = dialog.getByRole("button", { name: "Enable account", exact: true });
  await submit.click();
  await expect(dialog.getByRole("button", { name: "Saving…" })).toBeDisabled();
  await expect(dialog.getByRole("button", { name: "Close dialog" })).toBeDisabled();
  await page.keyboard.press("Escape");
  await expect(dialog).toBeVisible();
  await page.locator(".app-modal-backdrop").last().click({ position: { x: 4, y: 4 } });
  await expect(dialog).toBeVisible();
  await dialog.locator("form").evaluate((form: HTMLFormElement) => form.requestSubmit());
  await page.waitForTimeout(150);
  expect(enableCalls).toBe(1);
  releaseEnable();
  await expect(page.getByText("Staff account enabled. A password change is required at next sign-in.")).toBeVisible();
  expect(enableCalls).toBe(1);
});

test("staff account re-enable keeps the dialog open and explains an inactive employee conflict", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 519, school_id: 10, username: "inactive.enable",
    employee_code: "EMP-INACTIVE-ENABLE", full_name: "Inactive Enable", designation: "Teacher",
    mobile_number: "9876543218", employment_status: "active", profile_complete: true,
    status: "disabled", must_change_password: false,
  }];
  let enableCalls = 0;
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "users.update"]);
  await page.route("**/api/school/staff/519/enable", async route => {
    if (route.request().method() !== "POST") { await route.fallback(); return; }
    enableCalls += 1;
    await route.fulfill({
      status: 409,
      contentType: "application/json",
      body: JSON.stringify({
        status: "error",
        message: "Reactivate the employee profile before enabling this login account",
      }),
    });
  });

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  const staffRow = page.locator("tr").filter({ hasText: "EMP-INACTIVE-ENABLE" });
  await expect(staffRow).toBeVisible();
  await staffRow.getByRole("button", { name: "Enable inactive.enable" }).click();
  const enableDialog = page.getByRole("dialog", { name: "Enable staff account" });
  await enableDialog.getByLabel("Temporary password").fill("EnableTempPass!2026");
  await enableDialog.getByRole("button", { name: "Enable account", exact: true }).click();

  await expect(enableDialog).toBeVisible();
  await expect(enableDialog.getByText("Reactivate the employee profile before enabling this login account")).toBeVisible();
  expect(enableCalls).toBe(1);
  await expect(staffRow.getByRole("button", { name: "Enable inactive.enable" })).toBeVisible();
  await expect(page.getByText("Staff account enabled. A password change is required at next sign-in.")).toHaveCount(0);
});

test("staff profile edit uses the shared employment-status select and sends the selected value", async ({ page }) => {
  const updates: Array<Record<string, unknown>> = [];
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 301, school_id: 10, username: "teacher.two",
    employee_code: "EMP-002", full_name: "Teacher Two", designation: "Science Teacher",
    mobile_number: "9876543211", email: "teacher.two@example.com", joining_date: "2026-04-01",
    employment_status: "active", staff_type: "teaching", profile_complete: true, status: "active",
    must_change_password: false, created_at: "2026-04-01T00:00:00.000Z",
  }];
  const browser = page.context().browser();
  if (!browser) throw new Error("Browser context is unavailable.");
  const timezoneContext = await browser.newContext({ baseURL: "http://127.0.0.1:4173", timezoneId: "America/Los_Angeles" });
  const timezonePage = await timezoneContext.newPage();
  await signInAndOpenStaff(timezonePage, rows, async (_path, route) => {
    updates.push(route.request().postDataJSON() as Record<string, unknown>);
    await route.fulfill({ json: { staff: { ...rows[0], ...(updates[0] ?? {}) }, message: "Updated" } });
  });

  await timezonePage.getByRole("button", { name: /Staff Directory/ }).click();
  const teacherRow = timezonePage.locator(".staff-directory-table tbody tr").filter({ hasText: "EMP-002" });
  await expect(teacherRow).toBeVisible();
  await teacherRow.getByRole("button", { name: "View profile for teacher.two" }).click();
  const profileDialog = timezonePage.getByRole("dialog", { name: "Teacher Two" });
  await profileDialog.getByRole("button", { name: "Employment" }).click();
  await expect(profileDialog.getByText("1 Apr 2026")).toBeVisible();
  await profileDialog.getByRole("button", { name: "Close dialog" }).click();
  await timezonePage.getByRole("button", { name: "Edit employee profile for teacher.two" }).click();
  const dialog = timezonePage.getByRole("dialog", { name: "Edit employee profile" });
  await expect(dialog.getByText("Changing Staff Type does not automatically change roles. Assign Teacher in Account & Access after changing to Teaching; revoke Teacher there before changing away from Teaching.")).toBeVisible();
  await expect(dialog.getByRole("button", { name: "Joining date" })).toContainText("01 Apr 2026");
  await dialog.getByRole("button", { name: "Joining date" }).click();
  const joiningCalendar = dialog.getByRole("dialog", { name: "Choose joining date" });
  await joiningCalendar.getByRole("button", { name: "Today", exact: true }).click();
  await expect(dialog.locator('input[name="joining_date"]')).toHaveValue(schoolDateValue());
  await dialog.getByLabel(/Email address/).fill("");
  await dialog.getByRole("button", { name: "Employment status" }).click();
  await timezonePage.locator(".app-select-popup").getByRole("listbox", { name: "Employment status" }).getByRole("option", { name: "Inactive" }).click();
  await dialog.getByRole("button", { name: "Save changes" }).click();

  await expect.poll(() => updates.length).toBe(1);
  expect(updates[0].employment_status).toBe("inactive");
  expect(updates[0].joining_date).toBe(schoolDateValue());
  expect(updates[0].email).toBe("");
  await expect(dialog).toHaveCount(0);
  await expect(timezonePage.locator("select")).toHaveCount(0);
  await timezoneContext.close();
});


test("staff final working date requires explicit confirmation before saving", async ({ page }) => {
  const updates: Array<Record<string, unknown>> = [];
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 305, school_id: 10, username: "teacher.final-date",
    employee_code: "EMP-FINAL-01", full_name: "Final Date Teacher", designation: "Science Teacher",
    mobile_number: "9876543215", email: "final.date@example.com", joining_date: "2024-04-01",
    employment_status: "active", staff_type: "teaching", profile_complete: true, status: "active",
    must_change_password: false,
  }];
  await signInAndOpenStaff(page, rows, async (_path, route) => {
    updates.push(route.request().postDataJSON() as Record<string, unknown>);
    await route.fulfill({ json: { staff: { ...rows[0], ...(updates[0] ?? {}) }, message: "Updated" } });
  }, ["users.read", "users.update"]);

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "Edit employee profile for teacher.final-date" }).click();
  const editDialog = page.getByRole("dialog", { name: "Edit employee profile" });
  const employmentFieldStyles = await editDialog.locator(".staff-employment-end-field").evaluateAll(fields => fields.map(field => {
    const label = field.querySelector<HTMLElement>(".app-field-label, .staff-employment-end-label");
    const control = field.querySelector<HTMLElement>(".app-date-trigger, .app-select-trigger");
    return {
      labelFontSize: label ? getComputedStyle(label).fontSize : "",
      labelGap: getComputedStyle(field).rowGap,
      controlFontSize: control ? getComputedStyle(control).fontSize : "",
    };
  }));
  const standardField = editDialog.locator("form > label").filter({ hasText: "Email address" });
  const standardLabelFontSize = await standardField.locator(".app-field-label").evaluate(element => getComputedStyle(element).fontSize);
  const standardLabelGap = await standardField.evaluate(element => getComputedStyle(element).rowGap);
  const standardControlFontSize = await standardField.locator("input").evaluate(element => getComputedStyle(element).fontSize);
  expect(employmentFieldStyles).toHaveLength(4);
  for (const field of employmentFieldStyles) {
    expect(field.labelFontSize).toBe(standardLabelFontSize);
    expect(field.labelGap).toBe(standardLabelGap);
    expect(field.controlFontSize).toBe(standardControlFontSize);
  }

  await editDialog.locator(".staff-employment-end-field .app-field-label").filter({ hasText: "Joining date" }).click();
  await expect(page.getByRole("dialog", { name: "Choose joining date" })).toHaveCount(0);
  await editDialog.locator(".staff-employment-end-label").filter({ hasText: "Employment status" }).click();
  await expect(page.locator(".app-select-popup")).toHaveCount(0);
  await editDialog.locator(".staff-employment-end-help").filter({ hasText: "Final working date is inclusive" }).click();
  await expect(page.getByRole("dialog", { name: "Choose employment end date" })).toHaveCount(0);
  await expect(page.locator(".app-select-popup")).toHaveCount(0);
  await chooseDatePickerValue(editDialog, "Employment end date", "2026-11-30");
  await editDialog.getByRole("button", { name: "Employment end reason" }).click();
  await page.locator(".app-select-popup").getByRole("listbox", { name: "Employment end reason" }).getByRole("option", { name: "Relieved" }).click();
  await editDialog.getByRole("button", { name: "Save changes" }).click();

  const confirmation = page.getByRole("dialog", { name: "Confirm final working date" });
  await expect(confirmation).toContainText("Final Date Teacher");
  await expect(confirmation).toContainText("2026-11-30");
  await expect(confirmation).toContainText("Relieved");
  await confirmation.getByRole("button", { name: "Cancel" }).click();
  await expect(editDialog).toBeVisible();
  expect(updates).toHaveLength(0);

  await editDialog.getByRole("button", { name: "Save changes" }).click();
  const secondConfirmation = page.getByRole("dialog", { name: "Confirm final working date" });
  await secondConfirmation.getByRole("button", { name: "Confirm and save" }).click();

  await expect.poll(() => updates.length).toBe(1);
  expect(updates[0].employment_end_date).toBe("2026-11-30");
  expect(updates[0].employment_end_reason).toBe("relieved");
  await expect(editDialog).toHaveCount(0);
});


test("staff profile explains that Teacher role must be revoked before changing staff type", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 304, school_id: 10, username: "teacher.guard",
    employee_code: "EMP-GUARD-01", full_name: "Guard Teacher", designation: "Science Teacher",
    mobile_number: "9876543214", email: "guard.teacher@example.com", joining_date: "2025-04-01",
    employment_status: "active", staff_type: "teaching", profile_complete: true, status: "active",
    must_change_password: false,
  }];
  const message = "Remove the Teacher role in Staff Directory → Employee Profile → Account & Access before changing Staff Type away from Teaching.";
  let attempts = 0;
  await signInAndOpenStaff(page, rows, async (_path, route) => {
    attempts += 1;
    await route.fulfill({ status: 409, json: { status: "error", code: "staff_teacher_role_assigned", message } });
  }, ["users.read", "users.update"]);

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "Edit employee profile for teacher.guard" }).click();
  const dialog = page.getByRole("dialog", { name: "Edit employee profile" });
  await dialog.getByRole("button", { name: "Staff type" }).click();
  await page.locator(".app-select-popup").getByRole("listbox", { name: "Staff type" }).getByRole("option", { name: "Non-teaching" }).click();
  await dialog.getByRole("button", { name: "Save changes" }).click();

  await expect(dialog).toBeVisible();
  await expect(dialog.getByText(message)).toBeVisible();
  expect(attempts).toBe(1);
  await expect(page.locator(".app-select-popup").getByRole("listbox", { name: "Staff type" })).toHaveCount(0);
});

test("staff profile edit preserves entered values after a server failure and succeeds on retry", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 302, school_id: 10, username: "teacher.retry",
    employee_code: "EMP-RETRY-01", full_name: "Retry Teacher", designation: "Science Teacher",
    mobile_number: "9876543212", email: "retry.teacher@example.com", joining_date: "2025-04-01",
    employment_status: "active", staff_type: "teaching", profile_complete: true, status: "active",
    must_change_password: false,
  }];
  let attempts = 0;
  const payloads: Array<Record<string, unknown>> = [];
  await signInAndOpenStaff(page, rows, async (_path, route) => {
    attempts += 1;
    payloads.push(route.request().postDataJSON() as Record<string, unknown>);
    if (attempts === 1) {
      await route.fulfill({ status: 503, json: { message: "Staff profile is temporarily unavailable. Please try again." } });
      return;
    }
    Object.assign(rows[0], payloads[1]);
    await route.fulfill({ json: { staff: rows[0], message: "Updated" } });
  });

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "Edit employee profile for teacher.retry" }).click();
  const dialog = page.getByRole("dialog", { name: "Edit employee profile" });
  await dialog.getByLabel(/Full name/).fill("Retry Teacher Updated");
  await dialog.getByLabel(/Mobile number/).fill("9876543299");
  await dialog.getByRole("button", { name: "Save changes" }).click();

  await expect(dialog).toBeVisible();
  await expect(dialog.getByText("Staff profile is temporarily unavailable. Please try again.")).toBeVisible();
  await expect(dialog.getByLabel(/Full name/)).toHaveValue("Retry Teacher Updated");
  await expect(dialog.getByLabel(/Mobile number/)).toHaveValue("9876543299");
  expect(attempts).toBe(1);

  await dialog.getByRole("button", { name: "Save changes" }).click();
  await expect(dialog).toHaveCount(0);
  const updatedTeacherRow = page.locator(".staff-directory-table tbody tr").filter({ hasText: "EMP-RETRY-01" });
  await expect(updatedTeacherRow).toContainText("Retry Teacher Updated");
  expect(attempts).toBe(2);
  expect(payloads[0]).toMatchObject({ full_name: "Retry Teacher Updated", mobile_number: "9876543299" });
  expect(payloads[1]).toMatchObject({ full_name: "Retry Teacher Updated", mobile_number: "9876543299" });
});

test("staff profile edit skips the API and shows a no-changes toast when values are unchanged", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 303, school_id: 10, username: "teacher.unchanged",
    employee_code: "EMP-UNCHANGED", full_name: "Unchanged Teacher", designation: "English Teacher",
    mobile_number: "9876543213", email: "unchanged.teacher@example.com", joining_date: "2025-04-01",
    employment_status: "active", staff_type: "teaching", profile_complete: true, status: "active",
    must_change_password: false,
  }];
  let updateRequests = 0;
  await signInAndOpenStaff(page, rows, async (_path, route) => {
    updateRequests += 1;
    await route.fulfill({ json: { staff: rows[0], message: "Unexpected update" } });
  });

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "Edit employee profile for teacher.unchanged" }).click();
  const dialog = page.getByRole("dialog", { name: "Edit employee profile" });
  await dialog.getByRole("button", { name: "Save changes" }).click();

  await expect(dialog).toBeVisible();
  await expect(page.getByText("No changes to save.", { exact: true })).toBeVisible();
  expect(updateRequests).toBe(0);
});

test("unchanged qualification, certification and experience edits skip API requests", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 620, school_id: 10, username: "teacher.record-unchanged",
    employee_code: "EMP-RECORD-UNCHANGED", full_name: "Unchanged Records Teacher",
    designation: "Teacher", mobile_number: "9876543222", employment_status: "active",
    profile_complete: true, status: "active", must_change_password: false,
  }];
  const savedRecords: Record<"qualifications" | "certifications" | "experience", Array<Record<string, unknown>>> = {
    qualifications: [{
      id: 921, staff_principal_id: 620, qualification_type: "undergraduate",
      qualification_name: "B.Ed.", specialization: "", institution: "State University",
      board_university: "", completion_year: null, score: null, score_scale: null,
      credential_reference: "", verification_status: "pending",
    }],
    certifications: [{
      id: 922, staff_principal_id: 620, certificate_name: "First Aid",
      issuing_organization: "State Board", issue_date: null, expiry_date: null,
      credential_id: "", verification_status: "pending",
    }],
    experience: [{
      id: 923, staff_principal_id: 620, employer_name: "Previous School",
      designation: "Teacher", employment_type: "permanent", start_date: "2019-04-01",
      end_date: null, is_current: false, description: "", verification_status: "pending",
    }],
  };
  let mutationRequests = 0;
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "users.create", "users.update"], async (_collection, route) => {
    mutationRequests += 1;
    await route.fulfill({ status: 500, json: { message: "An unchanged record must not be submitted." } });
  }, undefined, savedRecords);

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.record-unchanged" }).click();
  const dialog = page.getByRole("dialog", { name: "Unchanged Records Teacher" });
  await dialog.getByRole("button", { name: "Qualifications & Experience" }).click();

  for (const [collection, recordLabel] of [
    ["qualifications", "B.Ed."],
    ["certifications", "First Aid"],
    ["experience", "Previous School"],
  ] as const) {
    const recordCard = dialog.locator(".staff-record-card").filter({ hasText: recordLabel });
    await recordCard.getByRole("button", { name: "Edit" }).click();
    await dialog.getByRole("button", { name: "Save changes" }).click();
    await expect(page.getByText("No changes to save.", { exact: true })).toBeVisible();
    expect(mutationRequests, collection).toBe(0);
    await expect(recordCard).toBeVisible();
  }
});

test("staff record save prevents duplicate submissions while the request is pending", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 621, school_id: 10, username: "teacher.record-pending",
    employee_code: "EMP-RECORD-PENDING", full_name: "Pending Record Teacher",
    designation: "Teacher", mobile_number: "9876543223", employment_status: "active",
    profile_complete: true, status: "active", must_change_password: false,
  }];
  const recordRows: Record<"qualifications" | "certifications" | "experience", Array<Record<string, unknown>>> = {
    qualifications: [], certifications: [], experience: [],
  };
  let mutationRequests = 0;
  let releaseRequest!: () => void;
  const requestGate = new Promise<void>(resolve => { releaseRequest = resolve; });
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "users.create", "users.update"], async (collection, route) => {
    mutationRequests += 1;
    expect(collection).toBe("qualifications");
    const payload = route.request().postDataJSON() as Record<string, unknown>;
    await requestGate;
    const saved = {
      ...payload, id: 924, staff_principal_id: 621, verification_status: "pending",
      created_at: "2026-11-21T00:00:00.000Z", updated_at: "2026-11-21T00:00:00.000Z",
    };
    recordRows.qualifications.push(saved);
    await route.fulfill({ status: 201, json: { qualification: saved } });
  }, undefined, recordRows);

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.record-pending" }).click();
  const dialog = page.getByRole("dialog", { name: "Pending Record Teacher" });
  await dialog.getByRole("button", { name: "Qualifications & Experience" }).click();
  const addQualificationButton = dialog.getByRole("button", { name: "Add qualification" });
  expect(await addQualificationButton.evaluate(element => element.getBoundingClientRect().width / element.parentElement!.getBoundingClientRect().width)).toBeLessThan(0.5);
  await addQualificationButton.click();
  await dialog.locator('input[name="qualification_name"]').fill("B.Ed.");
  await dialog.locator('input[name="institution"]').fill("State University");

  const saveButton = dialog.getByRole("button", { name: "Save record" });
  await saveButton.click();
  await expect(dialog.getByRole("button", { name: "Saving…" })).toBeDisabled();
  expect(mutationRequests).toBe(1);
  await expect(dialog.getByRole("button", { name: "Close dialog" })).toBeDisabled();
  await expect(dialog.locator(".staff-record-form-heading").getByRole("button", { name: "Cancel" })).toBeDisabled();
  await expect(dialog.locator(".staff-record-form-actions").getByRole("button", { name: "Cancel" })).toBeDisabled();
  await expect(dialog.locator("form.staff-record-form")).toHaveAttribute("inert", "");
  await page.keyboard.press("Escape");
  await expect(dialog).toBeVisible();
  await page.locator(".app-modal-backdrop").last().click({ position: { x: 4, y: 4 } });
  await expect(dialog).toBeVisible();

  await dialog.locator("form.staff-record-form").evaluate(form => (form as HTMLFormElement).requestSubmit());
  expect(mutationRequests).toBe(1);

  releaseRequest();
  await expect(dialog.getByText("B.Ed.")).toBeVisible();
  await expect(dialog.getByRole("button", { name: "Close dialog" })).toBeEnabled();
  expect(mutationRequests).toBe(1);
});

test("staff record server field errors render under the matching field and preserve entered values", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 612, school_id: 10, username: "teacher.record-validation",
    employee_code: "EMP-REC-02", full_name: "Record Validation Teacher", designation: "Science Teacher",
    mobile_number: "9876543214", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "users.update"], async (collection, route) => {
    expect(collection).toBe("qualifications");
    await route.fulfill({
      status: 400,
      json: {
        status: "error",
        message: "Check the highlighted staff record fields",
        field_errors: { qualification_name: "The qualification name needs a valid value." },
      },
    });
  });
  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await expect(page.getByText("1–1 of 1 staff members")).toBeVisible();
  await page.getByRole("button", { name: "View profile for teacher.record-validation" }).click();
  const dialog = page.getByRole("dialog", { name: "Record Validation Teacher" });
  await dialog.getByRole("button", { name: "Qualifications & Experience" }).click();
  const addQualification = dialog.getByRole("button", { name: "Add qualification" });
  await expect(addQualification.locator("svg")).toHaveCount(1);
  const addQualificationBackground = await addQualification.evaluate(element => getComputedStyle(element).backgroundColor);
  await addQualification.hover();
  await expect.poll(() => addQualification.evaluate(element => getComputedStyle(element).backgroundColor)).not.toBe(addQualificationBackground);
  await addQualification.click();
  await dialog.locator('input[name="qualification_name"]').fill("M.Sc. Physics");
  await dialog.locator('input[name="institution"]').fill("State University");
  await dialog.getByRole("button", { name: "Save record" }).click();
  await expect(dialog.getByText("The qualification name needs a valid value.")).toBeVisible();
  await expect(dialog.locator('input[name="qualification_name"]')).toHaveValue("M.Sc. Physics");
  await expect(dialog.locator('input[name="qualification_name"]')).toHaveAttribute("aria-invalid", "true");
  await expect(dialog.locator(".staff-record-form").getByText("Check the highlighted staff record fields")).toHaveCount(0);
  await dialog.locator('input[name="qualification_name"]').fill("M.Sc. Corrected Physics");
  await expect(dialog.getByText("The qualification name needs a valid value.")).toHaveCount(0);
  await expect(dialog.locator('input[name="qualification_name"]')).not.toHaveAttribute("aria-invalid", "true");
});

test("staff profile creates education, certification and experience records", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 611, school_id: 10, username: "teacher.records",
    employee_code: "EMP-REC-01", full_name: "Records Teacher", designation: "Science Teacher",
    mobile_number: "9876543213", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false, created_at: "2026-04-01T00:00:00.000Z",
  }];
  await signInAndOpenStaff(page, rows);
  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.records" }).click();
  const dialog = page.getByRole("dialog", { name: "Records Teacher" });
  await dialog.getByRole("button", { name: "Qualifications & Experience" }).click();

  await dialog.getByRole("button", { name: "Add qualification" }).click();
  await dialog.getByRole("button", { name: "Save record" }).click();
  await expect(dialog.getByText("Enter qualification name.")).toBeVisible();
  await expect(dialog.getByText("Enter institution.")).toBeVisible();
  const qualificationNameInput = dialog.locator('input[name="qualification_name"]');
  await qualificationNameInput.fill("Q".repeat(161));
  await expect(qualificationNameInput).toHaveValue("Q".repeat(160));
  await qualificationNameInput.fill("M.Sc. Mathematics");
  const specializationInput = dialog.locator('input[name="specialization"]');
  await specializationInput.fill("🔐".repeat(161));
  await expect(specializationInput).toHaveValue("🔐".repeat(160));
  await dialog.locator('input[name="institution"]').fill("State University");
  const unicodeCredential = "🔐".repeat(120);
  await expect(dialog.locator('input[name="credential_reference"]')).not.toHaveAttribute("maxLength");
  await dialog.locator('input[name="credential_reference"]').fill("🔐".repeat(121));
  await expect(dialog.locator('input[name="credential_reference"]')).toHaveValue(unicodeCredential);
  await dialog.locator('input[name="completion_year"]').fill("1899");
  await dialog.locator('input[name="score"]').fill("8.5");
  await dialog.getByRole("button", { name: "Save record" }).click();
  await expect(dialog.getByText("Enter a year between 1900 and 2200.")).toBeVisible();
  await expect(dialog.getByText("Choose a score scale when a score is entered.")).toBeVisible();
  await dialog.locator('input[name="completion_year"]').fill("2021");
  await dialog.locator('select[name="score_scale"]').selectOption("percentage");
  await dialog.locator('input[name="score"]').fill("100.001");
  await dialog.getByRole("button", { name: "Save record" }).click();
  await expect(dialog.getByText("Percentage cannot exceed 100.")).toBeVisible();
  await dialog.locator('input[name="score"]').fill("8.5");
  await dialog.locator('select[name="score_scale"]').selectOption("cgpa");
  await dialog.getByRole("button", { name: "Save record" }).click();
  await expect(dialog.getByText("M.Sc. Mathematics")).toBeVisible();
  const qualificationCard = dialog.locator(".staff-record-card").filter({ hasText: "M.Sc. Mathematics" });
  const pendingVerification = qualificationCard.locator(".staff-record-status.is-pending");
  await expect(pendingVerification).toHaveText("pending");
  await expect(pendingVerification).toHaveCSS("font-size", "9px");
  await expectTokenTextColor(pendingVerification, "--color-warning");
  await expect(qualificationCard.locator("strong")).toHaveCSS("font-size", "11px");
  await expect(qualificationCard).toHaveCSS("background-color", /rgb/);
  const editQualificationButton = qualificationCard.getByRole("button", { name: "Edit" });
  expect(await editQualificationButton.evaluate(element => element.getBoundingClientRect().width)).toBeLessThan(100);
  await editQualificationButton.click();
  await expect(dialog.locator('input[name="qualification_name"]')).toHaveValue("M.Sc. Mathematics");
  await dialog.locator('input[name="qualification_name"]').fill("M.Sc. Applied Mathematics");
  await dialog.getByRole("button", { name: "Save changes" }).click();
  await expect(dialog.getByText("M.Sc. Applied Mathematics")).toBeVisible();

  await dialog.getByRole("button", { name: "Add certification" }).click();
  const certificateNameInput = dialog.locator('input[name="certificate_name"]');
  await certificateNameInput.fill("C".repeat(181));
  await expect(certificateNameInput).toHaveValue("C".repeat(180));
  await certificateNameInput.fill("Teacher Training");
  await dialog.locator('input[name="issuing_organization"]').fill("State Board");
  await expect(dialog.locator('input[name="credential_id"]')).not.toHaveAttribute("maxLength");
  await dialog.locator('input[name="credential_id"]').fill("🔐".repeat(121));
  await expect(dialog.locator('input[name="credential_id"]')).toHaveValue(unicodeCredential);
  await dialog.getByRole("button", { name: "Save record" }).click();
  await expect(dialog.getByText("Teacher Training")).toBeVisible();
  const certificationCard = dialog.locator(".staff-record-card").filter({ hasText: "Teacher Training" });
  await certificationCard.getByRole("button", { name: "Edit" }).click();
  await dialog.locator('input[name="certificate_name"]').fill("Advanced Teacher Training");
  await dialog.getByRole("button", { name: "Save changes" }).click();
  await expect(dialog.getByText("Advanced Teacher Training")).toBeVisible();

  await dialog.getByRole("button", { name: "Add experience" }).click();
  const employerNameInput = dialog.locator('input[name="employer_name"]');
  await employerNameInput.fill("E".repeat(201));
  await expect(employerNameInput).toHaveValue("E".repeat(200));
  await employerNameInput.fill("Previous School");
  const recordDesignationInput = dialog.locator('input[name="record_designation"]');
  await recordDesignationInput.fill("D".repeat(121));
  await expect(recordDesignationInput).toHaveValue("D".repeat(120));
  await recordDesignationInput.fill("Science Teacher");
  const experienceDescription = dialog.locator('textarea[name="description"]');
  await experienceDescription.fill("X".repeat(2001));
  await expect(experienceDescription).toHaveValue("X".repeat(2000));
  await chooseDatePickerValue(dialog, "Previous employment start date", "2012-04-01");
  await dialog.getByRole("button", { name: "Previous employment end date" }).click();
  const experienceEndCalendar = dialog.getByRole("dialog", { name: "Choose previous employment end date" });
  await experienceEndCalendar.getByRole("button", { name: "Choose year" }).click();
  await expect(experienceEndCalendar.locator(".app-date-year-grid button")).toHaveCount(10);
  await page.keyboard.press("Escape");
  await chooseDatePickerValue(dialog, "Previous employment end date", "2022-03-31");
  await dialog.getByRole("button", { name: "Save record" }).click();
  await expect(dialog.getByText("Previous School")).toBeVisible();
  const experienceCard = dialog.locator(".staff-record-card").filter({ hasText: "Previous School" });
  await experienceCard.getByRole("button", { name: "Edit" }).click();
  await dialog.locator('input[name="record_designation"]').fill("Senior Science Teacher");
  await dialog.getByRole("button", { name: "Save changes" }).click();
  await expect(dialog.getByText("Senior Science Teacher")).toBeVisible();
});

test("staff credential verification controls require the dedicated permission", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 622, school_id: 10, username: "teacher.credential-no-permission",
    employee_code: "EMP-CRED-01", full_name: "Credential Teacher", designation: "Science Teacher",
    mobile_number: "9876543213", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  const records: Record<"qualifications" | "certifications" | "experience", Array<Record<string, unknown>>> = {
    qualifications: [{ id: 951, staff_principal_id: 622, qualification_type: "postgraduate", qualification_name: "M.Sc. Physics", institution: "State University", verification_status: "pending" }],
    certifications: [{ id: 952, staff_principal_id: 622, certificate_name: "First Aid", issuing_organization: "State Board", verification_status: "pending" }],
    experience: [],
  };
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "users.update"], undefined, undefined, records);
  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.credential-no-permission" }).click();
  const dialog = page.getByRole("dialog", { name: "Credential Teacher" });
  await dialog.getByRole("button", { name: "Qualifications & Experience" }).click();
  const qualification = dialog.locator(".staff-record-card").filter({ hasText: "M.Sc. Physics" });
  const certification = dialog.locator(".staff-record-card").filter({ hasText: "First Aid" });
  await expect(qualification.getByRole("button", { name: "Edit" })).toBeVisible();
  await expect(qualification.getByRole("button", { name: "Verify" })).toHaveCount(0);
  await expect(qualification.getByRole("button", { name: "Reject" })).toHaveCount(0);
  await expect(certification.getByRole("button", { name: "Verify" })).toHaveCount(0);
  await expect(certification.getByRole("button", { name: "Reject" })).toHaveCount(0);
});

test("staff qualification and certification verification decisions are audited and displayed", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 623, school_id: 10, username: "teacher.credential-review",
    employee_code: "EMP-CRED-02", full_name: "Credential Review Teacher", designation: "Science Teacher",
    mobile_number: "9876543214", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  const records: Record<"qualifications" | "certifications" | "experience", Array<Record<string, unknown>>> = {
    qualifications: [{ id: 961, staff_principal_id: 623, qualification_type: "postgraduate", qualification_name: "M.Sc. Physics", institution: "State University", verification_status: "pending" }],
    certifications: [{ id: 962, staff_principal_id: 623, certificate_name: "First Aid", issuing_organization: "State Board", verification_status: "pending" }],
    experience: [],
  };
  const decisions: Array<{collection:string;recordID:number;payload:Record<string,unknown>}> = [];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "users.update", "staff.credentials.verify"], undefined, undefined, records,
    async (collection, recordID, route) => {
      const payload = route.request().postDataJSON() as Record<string, unknown>;
      decisions.push({collection,recordID,payload});
      const index = records[collection].findIndex(item => Number(item.id) === recordID);
      expect(index).toBeGreaterThanOrEqual(0);
      const saved = { ...records[collection][index], verification_status: payload.status, verification_notes: payload.note ?? "", verified_by_principal_id: 9001, verified_at: "2026-11-28T10:00:00.000Z" };
      records[collection][index] = saved;
      const singular = collection === "qualifications" ? "qualification" : "certification";
      await route.fulfill({ json: { [singular]: saved } });
    });
  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.credential-review" }).click();
  const dialog = page.getByRole("dialog", { name: "Credential Review Teacher" });
  await dialog.getByRole("button", { name: "Qualifications & Experience" }).click();

  const qualification = dialog.locator(".staff-record-card").filter({ hasText: "M.Sc. Physics" });
  const actionButtons = [
    qualification.getByRole("button", { name: "Verify", exact: true }),
    qualification.getByRole("button", { name: "Reject", exact: true }),
    qualification.getByRole("button", { name: "Edit", exact: true }),
  ];
  const actionMetrics = await Promise.all(actionButtons.map(async button => button.evaluate(element => {
    const style = window.getComputedStyle(element);
    const rect = element.getBoundingClientRect();
    return { height: rect.height, top: rect.top, fontSize: style.fontSize, lineHeight: style.lineHeight, fontWeight: style.fontWeight };
  })));
  for (const metrics of actionMetrics.slice(1)) {
    expect(metrics.height).toBe(actionMetrics[0].height);
    expect(metrics.fontSize).toBe(actionMetrics[0].fontSize);
    expect(metrics.lineHeight).toBe(actionMetrics[0].lineHeight);
    expect(metrics.fontWeight).toBe(actionMetrics[0].fontWeight);
  }
  // Verify and Reject must remain siblings in the same centered action row.
  // Edit is a separate card child, so only its typography and dimensions are compared.
  const actionRow = qualification.locator(".staff-record-verification-actions");
  await expect(actionRow.getByRole("button", { name: "Verify", exact: true })).toHaveCount(1);
  await expect(actionRow.getByRole("button", { name: "Reject", exact: true })).toHaveCount(1);
  const rowLayout = await actionRow.evaluate(element => {
    const style = window.getComputedStyle(element);
    return { display: style.display, flexDirection: style.flexDirection, alignItems: style.alignItems };
  });
  expect(rowLayout).toEqual({ display: "flex", flexDirection: "row", alignItems: "center" });
  await qualification.getByRole("button", { name: "Verify" }).click();
  await expect(qualification.getByText("verified")).toBeVisible();
  await expect(qualification.getByText(/Reviewed by account #9001/)).toBeVisible();
  await expect(qualification.getByRole("button", { name: "Verify" })).toHaveCount(0);

  const certification = dialog.locator(".staff-record-card").filter({ hasText: "First Aid" });
  await certification.getByRole("button", { name: "Reject" }).click();
  await certification.getByLabel("Reason for rejection").fill("Certificate number could not be confirmed.");
  await certification.getByRole("button", { name: "Confirm rejection" }).click();
  await expect(certification.getByText("rejected")).toBeVisible();
  await expect(certification.getByText("Note: Certificate number could not be confirmed.")).toBeVisible();
  await expect(certification.getByText(/Reviewed by account #9001/)).toBeVisible();
  expect(decisions).toEqual([
    {collection:"qualifications",recordID:961,payload:{status:"verified",note:""}},
    {collection:"certifications",recordID:962,payload:{status:"rejected",note:"Certificate number could not be confirmed."}},
  ]);
});

test("staff qualification, certification and experience edits preserve values after failure and retry", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 619, school_id: 10, username: "teacher.record-edit-retry",
    employee_code: "EMP-RECORD-EDIT", full_name: "Record Edit Retry Teacher",
    designation: "Teacher", mobile_number: "9876543221", employment_status: "active",
    profile_complete: true, status: "active", must_change_password: false,
  }];
  const savedRecords: Record<"qualifications" | "certifications" | "experience", Array<Record<string, unknown>>> = {
    qualifications: [{ id: 911, staff_principal_id: 619, qualification_type: "undergraduate", qualification_name: "B.Ed.", institution: "Old University", verification_status: "pending" }],
    certifications: [{ id: 912, staff_principal_id: 619, certificate_name: "First Aid", issuing_organization: "Old Board", verification_status: "pending" }],
    experience: [{ id: 913, staff_principal_id: 619, employer_name: "Old School", designation: "Teacher", employment_type: "permanent", start_date: "2019-04-01", end_date: "2022-03-31", is_current: false, verification_status: "pending" }],
  };
  const attempts: Record<string, number> = { qualifications: 0, certifications: 0, experience: 0 };
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "users.create", "users.update"], async (collection, route) => {
    expect(route.request().method()).toBe("PATCH");
    attempts[collection] += 1;
    const payload = route.request().postDataJSON() as Record<string, unknown>;
    if (attempts[collection] === 1) {
      await route.fulfill({ status: 503, json: { message: "Record update is temporarily unavailable. Please retry." } });
      return;
    }
    const recordID = Number(new URL(route.request().url()).pathname.split("/").pop());
    const target = savedRecords[collection as keyof typeof savedRecords].find(item => item.id === recordID);
    expect(target).toBeTruthy();
    Object.assign(target!, payload);
    await route.fulfill({ status: 200, json: {
      [collection === "qualifications" ? "qualification" : collection === "certifications" ? "certification" : "experience"]: target,
    } });
  }, undefined, savedRecords);

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.record-edit-retry" }).click();
  const dialog = page.getByRole("dialog", { name: "Record Edit Retry Teacher" });
  await dialog.getByRole("button", { name: "Qualifications & Experience" }).click();

  const qualification = dialog.locator(".staff-record-card").filter({ hasText: "B.Ed." });
  await qualification.getByRole("button", { name: "Edit" }).click();
  await dialog.locator('input[name="institution"]').fill("Updated University");
  await dialog.getByRole("button", { name: "Save changes" }).click();
  await expect(dialog.getByText("Record update is temporarily unavailable. Please retry.")).toBeVisible();
  await expect(dialog.locator('input[name="institution"]')).toHaveValue("Updated University");
  await dialog.getByRole("button", { name: "Save changes" }).click();
  await expect(dialog.getByText("Updated University")).toBeVisible();

  const certification = dialog.locator(".staff-record-card").filter({ hasText: "First Aid" });
  await certification.getByRole("button", { name: "Edit" }).click();
  await dialog.locator('input[name="issuing_organization"]').fill("Updated Board");
  await dialog.getByRole("button", { name: "Save changes" }).click();
  await expect(dialog.getByText("Record update is temporarily unavailable. Please retry.")).toBeVisible();
  await expect(dialog.locator('input[name="issuing_organization"]')).toHaveValue("Updated Board");
  await dialog.getByRole("button", { name: "Save changes" }).click();
  await expect(dialog.getByText("Updated Board")).toBeVisible();

  const experience = dialog.locator(".staff-record-card").filter({ hasText: "Old School" });
  await experience.getByRole("button", { name: "Edit" }).click();
  await dialog.locator('input[name="record_designation"]').fill("Senior Teacher");
  await dialog.getByRole("button", { name: "Save changes" }).click();
  await expect(dialog.getByText("Record update is temporarily unavailable. Please retry.")).toBeVisible();
  await expect(dialog.locator('input[name="record_designation"]')).toHaveValue("Senior Teacher");
  await dialog.getByRole("button", { name: "Save changes" }).click();
  await expect(dialog.getByText("Senior Teacher")).toBeVisible();

  expect(attempts).toEqual({ qualifications: 2, certifications: 2, experience: 2 });
});

test("staff qualification form preserves values after a failed save and succeeds on retry", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 616, school_id: 10, username: "teacher.qualification-retry",
    employee_code: "EMP-QUAL-RETRY", full_name: "Qualification Retry Teacher",
    designation: "Teacher", mobile_number: "9876543218", employment_status: "active",
    profile_complete: true, status: "active", must_change_password: false,
  }];
  let attempts = 0;
  const payloads: Array<Record<string, unknown>> = [];
  const savedRecords: Record<"qualifications" | "certifications" | "experience", Array<Record<string, unknown>>> = { qualifications: [], certifications: [], experience: [] };
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "users.create", "users.update"], async (collection, route) => {
    expect(collection).toBe("qualifications");
    attempts += 1;
    payloads.push(route.request().postDataJSON() as Record<string, unknown>);
    if (attempts === 1) {
      await route.fulfill({ status: 503, json: { message: "Qualification service is temporarily unavailable. Please retry." } });
      return;
    }
    const saved = { id: 901, staff_principal_id: rows[0].principal_id, ...payloads[1], verification_status: "pending", created_at: "2026-11-27T00:00:00.000Z", updated_at: "2026-11-27T00:00:00.000Z" };
    savedRecords.qualifications.push(saved);
    await route.fulfill({ status: 201, json: { qualification: saved } });
  }, undefined, savedRecords);

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.qualification-retry" }).click();
  const dialog = page.getByRole("dialog", { name: "Qualification Retry Teacher" });
  await dialog.getByRole("button", { name: "Qualifications & Experience" }).click();
  await dialog.getByRole("button", { name: "Add qualification" }).click();
  await dialog.locator('input[name="qualification_name"]').fill("B.Ed. Retry");
  await dialog.locator('input[name="institution"]').fill("State University");
  await dialog.getByRole("button", { name: "Save record" }).click();

  await expect(dialog.getByText("Qualification service is temporarily unavailable. Please retry.")).toBeVisible();
  await expect(dialog.locator('input[name="qualification_name"]')).toHaveValue("B.Ed. Retry");
  await expect(dialog.locator('input[name="institution"]')).toHaveValue("State University");
  expect(attempts).toBe(1);

  await dialog.getByRole("button", { name: "Save record" }).click();
  await expect(dialog.getByText("B.Ed. Retry")).toBeVisible();
  expect(attempts).toBe(2);
  expect(payloads[0]).toMatchObject({ qualification_name: "B.Ed. Retry", institution: "State University" });
  expect(payloads[1]).toMatchObject({ qualification_name: "B.Ed. Retry", institution: "State University" });
});

test("staff certification form preserves values after a failed save and succeeds on retry", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 617, school_id: 10, username: "teacher.certification-retry",
    employee_code: "EMP-CERT-RETRY", full_name: "Certification Retry Teacher",
    designation: "Teacher", mobile_number: "9876543219", employment_status: "active",
    profile_complete: true, status: "active", must_change_password: false,
  }];
  let attempts = 0;
  const payloads: Array<Record<string, unknown>> = [];
  const savedRecords: Record<"qualifications" | "certifications" | "experience", Array<Record<string, unknown>>> = { qualifications: [], certifications: [], experience: [] };
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "users.create", "users.update"], async (collection, route) => {
    expect(collection).toBe("certifications");
    attempts += 1;
    payloads.push(route.request().postDataJSON() as Record<string, unknown>);
    if (attempts === 1) {
      await route.fulfill({ status: 503, json: { message: "Certification service is temporarily unavailable. Please retry." } });
      return;
    }
    const saved = { id: 902, staff_principal_id: rows[0].principal_id, ...payloads[1], verification_status: "pending", created_at: "2026-11-27T00:00:00.000Z", updated_at: "2026-11-27T00:00:00.000Z" };
    savedRecords.certifications.push(saved);
    await route.fulfill({ status: 201, json: { certification: saved } });
  }, undefined, savedRecords);

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.certification-retry" }).click();
  const dialog = page.getByRole("dialog", { name: "Certification Retry Teacher" });
  await dialog.getByRole("button", { name: "Qualifications & Experience" }).click();
  await dialog.getByRole("button", { name: "Add certification" }).click();
  await dialog.locator('input[name="certificate_name"]').fill("Child Safety Training");
  await dialog.locator('input[name="issuing_organization"]').fill("State Board");
  await dialog.getByRole("button", { name: "Save record" }).click();

  await expect(dialog.getByText("Certification service is temporarily unavailable. Please retry.")).toBeVisible();
  await expect(dialog.locator('input[name="certificate_name"]')).toHaveValue("Child Safety Training");
  await expect(dialog.locator('input[name="issuing_organization"]')).toHaveValue("State Board");
  expect(attempts).toBe(1);

  await dialog.getByRole("button", { name: "Save record" }).click();
  await expect(dialog.getByText("Child Safety Training")).toBeVisible();
  expect(attempts).toBe(2);
  expect(payloads[0]).toMatchObject({ certificate_name: "Child Safety Training", issuing_organization: "State Board" });
  expect(payloads[1]).toMatchObject({ certificate_name: "Child Safety Training", issuing_organization: "State Board" });
});

test("staff experience form preserves values after a failed save and succeeds on retry", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 618, school_id: 10, username: "teacher.experience-retry",
    employee_code: "EMP-EXP-RETRY", full_name: "Experience Retry Teacher",
    designation: "Teacher", mobile_number: "9876543220", employment_status: "active",
    profile_complete: true, status: "active", must_change_password: false,
  }];
  let attempts = 0;
  const payloads: Array<Record<string, unknown>> = [];
  const savedRecords: Record<"qualifications" | "certifications" | "experience", Array<Record<string, unknown>>> = { qualifications: [], certifications: [], experience: [] };
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "users.create", "users.update"], async (collection, route) => {
    expect(collection).toBe("experience");
    attempts += 1;
    payloads.push(route.request().postDataJSON() as Record<string, unknown>);
    if (attempts === 1) {
      await route.fulfill({ status: 503, json: { message: "Experience service is temporarily unavailable. Please retry." } });
      return;
    }
    const saved = { id: 903, staff_principal_id: rows[0].principal_id, ...payloads[1], verification_status: "pending", created_at: "2026-11-27T00:00:00.000Z", updated_at: "2026-11-27T00:00:00.000Z" };
    savedRecords.experience.push(saved);
    await route.fulfill({ status: 201, json: { experience: saved } });
  }, undefined, savedRecords);

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.experience-retry" }).click();
  const dialog = page.getByRole("dialog", { name: "Experience Retry Teacher" });
  await dialog.getByRole("button", { name: "Qualifications & Experience" }).click();
  await dialog.getByRole("button", { name: "Add experience" }).click();
  await dialog.locator('input[name="employer_name"]').fill("Previous School");
  await dialog.locator('input[name="record_designation"]').fill("Science Teacher");
  await chooseDatePickerValue(dialog, "Previous employment start date", "2019-04-01");
  await dialog.getByRole("button", { name: "Save record" }).click();

  await expect(dialog.getByText("Experience service is temporarily unavailable. Please retry.")).toBeVisible();
  await expect(dialog.locator('input[name="employer_name"]')).toHaveValue("Previous School");
  await expect(dialog.locator('input[name="record_designation"]')).toHaveValue("Science Teacher");
  await expect(dialog.locator('input[name="start_date"]')).toHaveValue("2019-04-01");
  expect(attempts).toBe(1);

  await dialog.getByRole("button", { name: "Save record" }).click();
  await expect(dialog.getByText("Previous School")).toBeVisible();
  expect(attempts).toBe(2);
  expect(payloads[0]).toMatchObject({ employer_name: "Previous School", designation: "Science Teacher", start_date: "2019-04-01" });
  expect(payloads[1]).toMatchObject({ employer_name: "Previous School", designation: "Science Teacher", start_date: "2019-04-01" });
});

test("staff certification rejects impossible calendar dates before saving", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 612, school_id: 10, username: "teacher.date-check",
    employee_code: "EMP-DATE-01", full_name: "Date Check Teacher", designation: "Teacher",
    mobile_number: "9876543214", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false, created_at: "2026-04-01T00:00:00.000Z",
  }];
  await signInAndOpenStaff(page, rows);
  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.date-check" }).click();
  const dialog = page.getByRole("dialog", { name: "Date Check Teacher" });
  await dialog.getByRole("button", { name: "Qualifications & Experience" }).click();
  await dialog.getByRole("button", { name: "Add certification" }).click();
  await dialog.locator('input[name="certificate_name"]').fill("Impossible Date Certificate");
  await dialog.locator('input[name="issuing_organization"]').fill("State Board");
  await dialog.locator('input[name="issue_date"]').evaluate((element: HTMLInputElement) => {
    element.value = "2026-02-30";
  });
  await dialog.getByRole("button", { name: "Save record" }).click();
  await expect(dialog.getByText("Enter a real calendar issue date.")).toBeVisible();
  await expect(dialog.locator('input[name="certificate_name"]')).toHaveValue("Impossible Date Certificate");
});


test("staff certification saves valid issue and expiry dates selected from the date pickers", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 613, school_id: 10, username: "teacher.valid-date",
    employee_code: "EMP-DATE-02", full_name: "Valid Date Teacher", designation: "Teacher",
    mobile_number: "9876543215", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false, created_at: "2026-04-01T00:00:00.000Z",
  }];
  await signInAndOpenStaff(page, rows);
  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.valid-date" }).click();
  const dialog = page.getByRole("dialog", { name: "Valid Date Teacher" });
  await dialog.getByRole("button", { name: "Qualifications & Experience" }).click();
  await dialog.getByRole("button", { name: "Add certification" }).click();
  await dialog.locator('input[name="certificate_name"]').fill("Valid Calendar Certificate");
  await dialog.locator('input[name="issuing_organization"]').fill("State Board");
  await chooseDatePickerValue(dialog, "Certification issue date", "2020-01-15");
  await chooseDatePickerValue(dialog, "Certification expiry date", "2025-01-15");
  await expect(dialog.locator('input[name="issue_date"]')).toHaveValue("2020-01-15");
  await expect(dialog.locator('input[name="expiry_date"]')).toHaveValue("2025-01-15");
  await dialog.getByRole("button", { name: "Save record" }).click();
  await expect(dialog.getByText("Valid Calendar Certificate")).toBeVisible();
  const card = dialog.locator(".staff-record-card").filter({ hasText: "Valid Calendar Certificate" });
  await expect(card).toContainText("2020-01-15");
  await expect(card).toContainText("2025-01-15");
});


test("staff certification rejects expiry dates earlier than issue dates without an API request", async ({ page }) => {
  let mutationCalls = 0;
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 614, school_id: 10, username: "teacher.date-order",
    employee_code: "EMP-DATE-03", full_name: "Date Order Teacher", designation: "Teacher",
    mobile_number: "9876543216", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false, created_at: "2026-04-01T00:00:00.000Z",
  }];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "users.create", "users.update"], async (_collection, route) => {
    mutationCalls += 1;
    await route.fulfill({ status: 201, json: { certification: { id: 1 } } });
  });
  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.date-order" }).click();
  const dialog = page.getByRole("dialog", { name: "Date Order Teacher" });
  await dialog.getByRole("button", { name: "Qualifications & Experience" }).click();
  await dialog.getByRole("button", { name: "Add certification" }).click();
  await dialog.locator('input[name="certificate_name"]').fill("Chronology Check Certificate");
  await dialog.locator('input[name="issuing_organization"]').fill("State Board");
  await dialog.locator('input[name="issue_date"]').evaluate((element: HTMLInputElement) => { element.value = "2025-06-01"; });
  await dialog.locator('input[name="expiry_date"]').evaluate((element: HTMLInputElement) => { element.value = "2025-05-31"; });
  await dialog.getByRole("button", { name: "Save record" }).click();
  await expect(dialog.getByText("Expiry date cannot be before the issue date.")).toBeVisible();
  expect(mutationCalls).toBe(0);
  await expect(dialog.locator('input[name="certificate_name"]')).toHaveValue("Chronology Check Certificate");
});

test("staff experience rejects end dates before start dates without an API request", async ({ page }) => {
  let mutationCalls = 0;
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 615, school_id: 10, username: "teacher.experience-order",
    employee_code: "EMP-EXP-01", full_name: "Experience Order Teacher", designation: "Teacher",
    mobile_number: "9876543217", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false, created_at: "2026-04-01T00:00:00.000Z",
  }];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "users.create", "users.update"], async (_collection, route) => {
    mutationCalls += 1;
    await route.fulfill({ status: 201, json: { experience: { id: 1 } } });
  });
  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.experience-order" }).click();
  const dialog = page.getByRole("dialog", { name: "Experience Order Teacher" });
  await dialog.getByRole("button", { name: "Qualifications & Experience" }).click();
  await dialog.getByRole("button", { name: "Add experience" }).click();
  await dialog.locator('input[name="employer_name"]').fill("Previous School");
  await dialog.locator('input[name="record_designation"]').fill("Teacher");
  await dialog.locator('input[name="start_date"]').evaluate((element: HTMLInputElement) => { element.value = "2024-08-01"; });
  await dialog.locator('input[name="end_date"]').evaluate((element: HTMLInputElement) => { element.value = "2024-07-31"; });
  await dialog.getByRole("button", { name: "Save record" }).click();
  await expect(dialog.getByText("End date must be a real calendar date on or after the start date.")).toBeVisible();
  expect(mutationCalls).toBe(0);
  await expect(dialog.locator('input[name="employer_name"]')).toHaveValue("Previous School");
});

test("academic assignment workspace creates and revokes subject and class in-charge assignments", async ({ page }) => {
  const teacherAssignments: Array<Record<string, unknown>> = [];
  const inchargeAssignments: Array<Record<string, unknown>> = [];
  let includeSubjectLegacyDependency = false;
  await signInAndOpenStaff(page, [], undefined, [
    "teacher_assignments.read", "teacher_assignments.manage",
    "class_incharge_assignments.read", "class_incharge_assignments.manage",
    "academic_years.read", "classes.read", "subjects.read", "timetable.manage",
  ]);
  await page.route("**/api/**", async route => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.replace(/^\/api/, "");
    const method = request.method();
    if (path === "/school/academic-years" && method === "GET") {
      await route.fulfill({ json: { academic_years: [{ id: 2026, name: "2026–27", starts_on: "2026-04-01", ends_on: "2027-03-31", status: "active", is_current: true }] } });
      return;
    }
    if (path === "/school/classes" && method === "GET") {
      await route.fulfill({ json: { classes: [{ id: 6, name: "Class 6", is_active: true }] } });
      return;
    }
    if (path === "/school/sections" && method === "GET") {
      await route.fulfill({ json: { sections: [{ id: 301, academic_year_id: 2026, class_id: 6, name: "A", is_active: true }] } });
      return;
    }
    if (path === "/school/subjects" && method === "GET") {
      await route.fulfill({ json: { subjects: [{ id: 9, name: "Mathematics", is_active: true }] } });
      return;
    }
    if (path === "/school/eligible-teachers" && method === "GET") {
      await route.fulfill({ json: { teachers: [{ principal_id: 501, username: "teacher.alpha" }, { principal_id: 502, username: "teacher.beta" }] } });
      return;
    }
    const subjectDependencies = path.match(/^\/school\/teacher-assignments\/(\d+)\/dependencies$/);
    if (subjectDependencies && method === "GET") {
      const dependencies = includeSubjectLegacyDependency
        ? [{ id: 811, section_id: 301, section_name: "A", subject_id: 9, subject_name: "Mathematics", day_of_week: 1, period_id: 4, period_number: 1, period_name: "Period 1", starts_at: "09:00", ends_at: "09:45", dependency_kind: "legacy", requires_resolution: true, blocks_assignment_end: true }]
        : [];
      await route.fulfill({ json: { preview: { assignment_id: Number(subjectDependencies[1]), effective_to: url.searchParams.get("effective_to"), academic_year_id: 2026, section_id: 301, subject_id: 9, teacher_principal_id: 501, dependencies } } });
      return;
    }
    if (path === "/school/teacher-assignments" && method === "GET") {
      if (url.searchParams.get("section_id") === "301") {
        await route.fulfill({ json: { assignments: [...teacherAssignments, {
          id: 3001, academic_year_id: 2026, section_id: 301, section_name: "A",
          class_name: "Class 6", subject_id: 9, subject_name: "Mathematics",
          teacher_principal_id: 502, teacher_username: "teacher.beta",
          effective_from: "2026-04-01", effective_to: "2027-02-01", revoked_at: null,
        }] } });
        return;
      }
      const limit = Number(url.searchParams.get("limit") ?? 0);
      const offset = Number(url.searchParams.get("offset") ?? 0);
      if (limit === 100 && offset === 0) {
        const firstPage = Array.from({ length: 100 }, (_, index) => ({
          id: 2000 + index, academic_year_id: 2026, section_id: 301, section_name: "A",
          class_name: "Class 6", subject_id: 9, subject_name: "Mathematics",
          teacher_principal_id: 501, teacher_username: "teacher.alpha",
          effective_from: "2026-04-01", effective_to: null, revoked_at: null,
        }));
        await route.fulfill({ json: { assignments: firstPage, pagination: { limit: 100, offset: 0, total: 101 } } });
        return;
      }
      if (limit === 100 && offset === 100) {
        await route.fulfill({ json: { assignments: [{
          id: 3001, academic_year_id: 2026, section_id: 301, section_name: "A",
          class_name: "Class 6", subject_id: 9, subject_name: "Mathematics",
          teacher_principal_id: 502, teacher_username: "teacher.beta",
          effective_from: "2026-04-01", effective_to: "2027-02-01", revoked_at: null,
        }], pagination: { limit: 100, offset: 100, total: 101 } } });
        return;
      }
      await route.fulfill({ json: { assignments: teacherAssignments, pagination: { limit: limit || 50, offset, total: teacherAssignments.length } } });
      return;
    }
    if (path === "/school/class-incharge-assignments" && method === "GET") {
      await route.fulfill({ json: { assignments: inchargeAssignments } });
      return;
    }
    if (path === "/school/teacher-assignments" && method === "POST") {
      const payload = request.postDataJSON() as Record<string, unknown>;
      const saved = { ...payload, id: 901, class_name: "Class 6", section_name: "A", subject_name: "Mathematics", teacher_username: "teacher.alpha", assigned_at: "2026-11-28T00:00:00.000Z", revoked_at: null };
      teacherAssignments.push(saved);
      await route.fulfill({ status: 201, json: { assignment: saved } });
      return;
    }
    const subjectRevoke = path.match(/^\/school\/teacher-assignments\/(\d+)$/);
    if (subjectRevoke && method === "DELETE") {
      const target = teacherAssignments.find(item => item.id === Number(subjectRevoke[1]));
      if (!target) { await route.fulfill({ status: 404, json: { message: "Assignment not found" } }); return; }
      target.revoked_at = "2026-11-28T00:05:00.000Z";
      await route.fulfill({ json: { message: "Assignment revoked" } });
      return;
    }
    if (path === "/school/class-incharge-assignments" && method === "POST") {
      const payload = request.postDataJSON() as Record<string, unknown>;
      const saved = { ...payload, id: 902, class_name: "Class 6", section_name: "A", teacher_username: "teacher.alpha", assigned_at: "2026-11-28T00:00:00.000Z", revoked_at: null };
      inchargeAssignments.push(saved);
      await route.fulfill({ status: 201, json: { assignment: saved } });
      return;
    }
    const inchargeRevoke = path.match(/^\/school\/class-incharge-assignments\/(\d+)$/);
    if (inchargeRevoke && method === "DELETE") {
      const target = inchargeAssignments.find(item => item.id === Number(inchargeRevoke[1]));
      if (!target) { await route.fulfill({ status: 404, json: { message: "Assignment not found" } }); return; }
      target.revoked_at = "2026-11-28T00:05:00.000Z";
      await route.fulfill({ json: { message: "Assignment revoked" } });
      return;
    }
    await route.fallback();
  });

  await page.getByRole("button", { name: "Academic Assignments", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Teacher assignments" })).toBeVisible();

  await page.getByRole("button", { name: "Assign subject teacher" }).click();
  const subjectDialog = page.getByRole("dialog", { name: "Assign a subject teacher" });
  await subjectDialog.getByRole("button", { name: "Subject assignment academic year" }).click();
  await page.locator(".app-select-popup").getByRole("option", { name: "2026–27" }).click();
  await subjectDialog.getByRole("button", { name: "Subject assignment section" }).click();
  await page.locator(".app-select-popup").getByRole("option", { name: "Class 6 · A" }).click();
  await subjectDialog.getByRole("button", { name: "Subject", exact: true }).click();
  await page.locator(".app-select-popup").getByRole("option", { name: "Mathematics" }).click();
  const subjectTeacherInput = subjectDialog.getByRole("combobox", { name: "Subject assignment teacher" });
  await subjectTeacherInput.fill("teacher.alpha");
  await subjectDialog.getByRole("option", { name: "teacher.alpha" }).click();
  await subjectDialog.getByRole("button", { name: "Assign subject", exact: true }).click();
  const subjectRow = page.getByRole("row").filter({ hasText: "Mathematics" });
  await expect(subjectRow).toContainText("teacher.alpha");
  await expect(subjectRow).toContainText("Active");
  includeSubjectLegacyDependency = true;
  await subjectRow.locator(".assignment-row-menu > summary").click();
  await subjectRow.locator(".assignment-row-menu-popover").getByRole("button", { name: "End assignment" }).click();
  const endDialog = page.getByRole("dialog", { name: "End assignment" });
  await endDialog.getByRole("button", { name: "Resolve timetable entry 811" }).click();
  await expect(page.locator(".app-select-popup").getByRole("option", { name: "Replace with teacher.beta" })).toBeVisible();
  await page.keyboard.press("Escape");
  await endDialog.getByRole("button", { name: "Cancel" }).click();
  includeSubjectLegacyDependency = false;
  await subjectRow.locator(".assignment-row-menu > summary").click();
  await subjectRow.locator(".assignment-row-menu-popover").getByRole("button", { name: "Revoke" }).click();
  const subjectConfirm = page.getByRole("dialog", { name: "Revoke subject assignment?" });
  await subjectConfirm.getByRole("button", { name: "Revoke assignment" }).click();
  await expect(page.getByRole("row").filter({ hasText: "Mathematics" })).toContainText("Revoked");

  teacherAssignments.push({
    id: 905, academic_year_id: 2026, section_id: 301, section_name: "A",
    class_name: "Class 6", subject_id: 9, subject_name: "Mathematics",
    teacher_principal_id: 501, teacher_username: "teacher.alpha",
    assigned_at: "2026-12-07T00:00:00.000Z", effective_from: "2027-01-15",
    effective_to: null, revoked_at: null,
  });
  await page.getByRole("button", { name: "Refresh" }).click();
  const scheduledSubjectRow = page.getByRole("row").filter({ hasText: "Mathematics" }).filter({ hasText: "Scheduled" });
  await expect(scheduledSubjectRow).toBeVisible();
  await scheduledSubjectRow.locator(".assignment-row-menu > summary").click();
  await expect(scheduledSubjectRow.locator(".assignment-row-menu-popover").getByRole("button", { name: "Cancel scheduled assignment" })).toBeVisible();
  await expect(scheduledSubjectRow.locator(".assignment-row-menu-popover").getByRole("button", { name: "Revoke", exact: true })).toHaveCount(0);

  await page.getByRole("button", { name: "Assign class in-charge" }).click();
  const inchargeDialog = page.getByRole("dialog", { name: "Assign class in-charge" });
  await inchargeDialog.getByRole("button", { name: "Class in-charge academic year" }).click();
  await page.locator(".app-select-popup").getByRole("option", { name: "2026–27" }).click();
  await inchargeDialog.getByRole("button", { name: "Class in-charge section" }).click();
  await page.locator(".app-select-popup").getByRole("option", { name: "Class 6 · A" }).click();
  const inchargeTeacherInput = inchargeDialog.getByRole("combobox", { name: "Class in-charge teacher" });
  await inchargeTeacherInput.fill("teacher.alpha");
  await inchargeDialog.getByRole("option", { name: "teacher.alpha" }).click();
  await expect(inchargeDialog.getByLabel("Class in-charge Effective From")).toBeVisible();
  await expect(inchargeDialog.getByLabel("Class in-charge Effective From")).not.toHaveText("");
  await expect(inchargeDialog.getByLabel("Class in-charge Effective To")).toBeVisible();
  await inchargeDialog.getByRole("button", { name: "Assign in-charge", exact: true }).click();
  const inchargePanel = page.locator(".assignment-panel").filter({
    has: page.getByRole("heading", { name: "Class in-charge" }),
  });
  const inchargeRow = inchargePanel.getByRole("row").filter({ hasText: "teacher.alpha" }).filter({ hasText: "Class 6 · A" });
  await expect(inchargeRow).toContainText("Active");
  await expect(inchargeRow).toContainText("Ongoing");
  await inchargeRow.locator(".assignment-row-menu > summary").click();
  await inchargeRow.locator(".assignment-row-menu-popover").getByRole("button", { name: "Revoke" }).click();
  const inchargeConfirm = page.getByRole("dialog", { name: "Revoke class in-charge?" });
  await inchargeConfirm.getByRole("button", { name: "Revoke assignment" }).click();
  await expect(inchargePanel.getByRole("row").filter({ hasText: "teacher.alpha" }).filter({ hasText: "Class 6 · A" })).toContainText("Revoked");
});

test("academic assignment read-only permissions show history without management actions", async ({ page }) => {
  await signInAndOpenStaff(page, [], undefined, [
    "teacher_assignments.read", "class_incharge_assignments.read",
    "academic_years.read", "classes.read", "subjects.read",
  ]);
  await page.route("**/api/**", async route => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.replace(/^\/api/, "");
    if (path === "/school/academic-years") {
      await route.fulfill({ json: { academic_years: [{ id: 2026, name: "2026–27", starts_on: "2026-04-01", ends_on: "2027-03-31", status: "active", is_current: true }] } });
      return;
    }
    if (path === "/school/classes") {
      await route.fulfill({ json: { classes: [{ id: 6, name: "Class 6", is_active: true }] } });
      return;
    }
    if (path === "/school/sections") {
      await route.fulfill({ json: { sections: [{ id: 301, academic_year_id: 2026, class_id: 6, name: "A", is_active: true }] } });
      return;
    }
    if (path === "/school/subjects") {
      await route.fulfill({ json: { subjects: [{ id: 9, name: "Mathematics", is_active: true }] } });
      return;
    }
    if (path === "/school/eligible-teachers") {
      await route.fulfill({ json: { teachers: [{ principal_id: 501, username: "teacher.alpha" }] } });
      return;
    }
    if (path === "/school/teacher-assignments") {
      await route.fulfill({ json: { assignments: [{ id: 903, academic_year_id: 2026, section_id: 301, section_name: "A", class_name: "Class 6", subject_id: 9, subject_name: "Mathematics", teacher_principal_id: 501, teacher_username: "teacher.alpha", assigned_at: "2026-04-01T00:00:00.000Z", effective_from: "2026-04-01", effective_to: null, revoked_at: null }] } });
      return;
    }
    if (path === "/school/class-incharge-assignments") {
      await route.fulfill({ json: { assignments: [{ id: 904, academic_year_id: 2026, section_id: 301, section_name: "A", class_name: "Class 6", teacher_principal_id: 501, teacher_username: "teacher.alpha", assigned_at: "2026-04-01T00:00:00.000Z", effective_from: "2026-04-01", effective_to: null, revoked_at: null }] } });
      return;
    }
    await route.fallback();
  });
  await page.getByRole("button", { name: "Academic Assignments", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Teacher assignments" })).toBeVisible();
  await expect(page.getByRole("row").filter({ hasText: "Mathematics" })).toContainText("Active");
  const inchargePanel = page.locator(".assignment-panel").filter({ has: page.getByRole("heading", { name: "Class in-charge" }) });
  await expect(inchargePanel.getByRole("row").filter({ hasText: "teacher.alpha" }).filter({ hasText: "Class 6 · A" })).toContainText("Active");
  await expect(page.getByRole("button", { name: "Assign subject teacher" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Assign class in-charge" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Revoke" })).toHaveCount(0);
});

test("staff profile shows only the selected employee's academic assignments and retained history", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 411, school_id: 10, username: "teacher.profile",
    employee_code: "EMP-PRO-01", full_name: "Profile Teacher", designation: "English Teacher",
    mobile_number: "9876543212", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false, created_at: "2026-04-01T00:00:00.000Z",
  }];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "users.create", "users.update", "teacher_assignments.read", "class_incharge_assignments.read"]);
  await page.route("**/api/school/teacher-assignments?*", async route => {
    const url = new URL(route.request().url());
    expect(url.searchParams.get("teacher_principal_id")).toBe("411");
    await route.fulfill({ json: { assignments: [
      { id: 1, academic_year_id: 3, class_name: "Class 8", section_name: "A", subject_name: "English", assigned_at: "2026-04-01T00:00:00.000Z", teacher_principal_id: 411, effective_from: "2026-04-01", effective_to: null, revoked_at: null },
      { id: 2, academic_year_id: 2, class_name: "Class 7", section_name: "B", subject_name: "English", assigned_at: "2025-04-01T00:00:00.000Z", teacher_principal_id: 411, effective_from: "2025-04-01", effective_to: "2026-03-30", revoked_at: "2026-03-31T00:00:00.000Z" },
    ] } });
  });
  await page.route("**/api/school/class-incharge-assignments?*", async route => {
    const url = new URL(route.request().url());
    expect(url.searchParams.get("teacher_principal_id")).toBe("411");
    await route.fulfill({ json: { assignments: [
      { id: 3, academic_year_id: 3, class_name: "Class 8", section_name: "A", assigned_at: "2026-04-01T00:00:00.000Z", teacher_principal_id: 411, effective_from: "2026-04-01", effective_to: null, revoked_at: null },
    ] } });
  });
  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.profile" }).click();
  const dialog = page.getByRole("dialog", { name: "Profile Teacher" });
  await dialog.getByRole("button", { name: "Academic Assignments" }).click();
  await expect(dialog.getByRole("heading", { name: "Subject teaching" })).toBeVisible();
  await expect(dialog.getByText("Class 8 · A", { exact: true }).first()).toBeVisible();
  const expectedAssignmentDate = new Intl.DateTimeFormat("en-IN", { dateStyle: "medium", timeZone: "Asia/Kolkata" }).format(new Date("2026-04-01T00:00:00.000Z"));
  await expect(dialog.getByText(`Assigned ${expectedAssignmentDate}`).first()).toBeVisible();
  await expect(dialog.getByText(/Revoked ·/)).toBeVisible();
  const assignmentSummary = dialog.locator(".staff-assignment-summary");
  await expect(assignmentSummary.getByText("2", { exact: true })).toBeVisible();
  await expect(assignmentSummary.getByText("Active assignments", { exact: true })).toBeVisible();
});

test("staff profile clears the previous employee's academic assignments while the next profile loads", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [
    { id: 1, principal_id: 411, school_id: 10, username: "teacher.first", employee_code: "EMP-FIRST", full_name: "First Teacher", designation: "Teacher", mobile_number: "9876543212", employment_status: "active", profile_complete: true, status: "active" },
    { id: 2, principal_id: 412, school_id: 10, username: "teacher.second", employee_code: "EMP-SECOND", full_name: "Second Teacher", designation: "Teacher", mobile_number: "9876543213", employment_status: "active", profile_complete: true, status: "active" },
  ];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "teacher_assignments.read"]);
  await page.route("**/api/school/teacher-assignments?*", async route => {
    const teacherID = new URL(route.request().url()).searchParams.get("teacher_principal_id");
    if (teacherID === "411") await new Promise(resolve => setTimeout(resolve, 500));
    if (teacherID === "412") await new Promise(resolve => setTimeout(resolve, 300));
    try {
      await route.fulfill({ json: { assignments: teacherID === "411" ? [
        { id: 1, academic_year_id: 3, class_name: "Class 8", section_name: "A", subject_name: "First Teacher Private Subject", assigned_at: "2026-04-01T00:00:00.000Z", teacher_principal_id: 411, effective_from: "2026-04-01", effective_to: null, revoked_at: null },
      ] : [
        { id: 2, academic_year_id: 3, class_name: "Class 9", section_name: "B", subject_name: "Second Teacher Subject", assigned_at: "2026-04-01T00:00:00.000Z", teacher_principal_id: 412, effective_from: "2026-04-01", effective_to: null, revoked_at: null },
      ] } });
    } catch {
      // The first employee's in-flight request is intentionally aborted on profile change.
    }
  });
  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.first" }).click();
  let dialog = page.getByRole("dialog", { name: "First Teacher" });
  const firstAssignmentRequest = page.waitForRequest(request => {
    const url = new URL(request.url());
    return url.pathname.endsWith("/teacher-assignments") && url.searchParams.get("teacher_principal_id") === "411";
  });
  await dialog.getByRole("button", { name: "Academic Assignments" }).click();
  await firstAssignmentRequest;
  await page.keyboard.press("Escape");
  await page.getByRole("button", { name: "View profile for teacher.second" }).click();
  dialog = page.getByRole("dialog", { name: "Second Teacher" });
  const secondAssignmentRequest = page.waitForRequest(request => {
    const url = new URL(request.url());
    return url.pathname.endsWith("/teacher-assignments") && url.searchParams.get("teacher_principal_id") === "412";
  });
  await dialog.getByRole("button", { name: "Academic Assignments" }).click();
  await secondAssignmentRequest;
  await expect(dialog.getByRole("status")).toContainText("Loading academic assignments");
  await expect(dialog.getByText("First Teacher Private Subject")).toHaveCount(0);
  await expect(dialog.getByText("Second Teacher Subject")).toBeVisible();
  await page.waitForTimeout(600);
  await expect(dialog.getByText("Second Teacher Subject")).toBeVisible();
  await expect(dialog.getByText("First Teacher Private Subject")).toHaveCount(0);
});


test("staff profile does not retain the previous employee's timetable while the next workload loads", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [
    { id: 1, principal_id: 421, school_id: 10, username: "teacher.load.first", employee_code: "EMP-LOAD-FIRST", full_name: "Workload First", designation: "Teacher", mobile_number: "9876543214", employment_status: "active", profile_complete: true, status: "active" },
    { id: 2, principal_id: 422, school_id: 10, username: "teacher.load.second", employee_code: "EMP-LOAD-SECOND", full_name: "Workload Second", designation: "Teacher", mobile_number: "9876543215", employment_status: "active", profile_complete: true, status: "active" },
  ];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "timetable.read"]);
  await page.route("**/api/school/timetable/current-year", async route => {
    await route.fulfill({ json: { academic_year: { id: 3, name: "2026–27", starts_on: "2026-04-01", ends_on: "2027-03-31", status: "active", is_current: true } } });
  });
  await page.route("**/api/school/timetable/operational-week?*", async route => {
    const teacherID = new URL(route.request().url()).searchParams.get("teacher_principal_id");
    if (teacherID === "421") await new Promise(resolve => setTimeout(resolve, 500));
    if (teacherID === "422") await new Promise(resolve => setTimeout(resolve, 300));
    const first = {
      id: 1, school_id: 10, academic_year_id: 3, section_id: 8, section_name: "A", class_name: "Class 8",
      subject_id: 9, subject_name: "First Teacher Timetable Secret", teacher_principal_id: 421, teacher_username: "teacher.load.first",
      teacher_subject_assignment_id: 1, period_id: 7, period_number: 1, period_name: "Period 1",
      starts_at: "09:00", ends_at: "09:45", day_of_week: 1, effective_date: "2026-12-14",
    };
    const second = {
      id: 2, school_id: 10, academic_year_id: 3, section_id: 9, section_name: "B", class_name: "Class 9",
      subject_id: 10, subject_name: "Second Teacher Timetable", teacher_principal_id: 422, teacher_username: "teacher.load.second",
      teacher_subject_assignment_id: 2, period_id: 7, period_number: 1, period_name: "Period 1",
      starts_at: "09:00", ends_at: "09:45", day_of_week: 1, effective_date: "2026-12-14",
    };
    const entry = teacherID === "421" ? first : second;
    const period = { id: 7, school_id: 10, academic_year_id: 3, period_number: 1, name: "Period 1", starts_at: "09:00", ends_at: "09:45", is_break: false, day_of_week: 1, effective_date: "2026-12-14" };
    try {
      await route.fulfill({ json: { timetable: { week_start: "2026-12-14", periods: [period], entries: [entry], has_published_timetable: true } } });
    } catch {
      // The first employee's in-flight request is intentionally aborted on profile change.
    }
  });
  await page.route("**/api/school/timetable/periods?*", async route => {
    await route.fulfill({ json: { periods: [{ id: 7, school_id: 10, academic_year_id: 3, period_number: 1, name: "Period 1", starts_at: "09:00", ends_at: "09:45", is_break: false }] } });
  });
  await page.route("**/api/school/timetable/entries?*", async route => {
    const teacherID = new URL(route.request().url()).searchParams.get("teacher_principal_id");
    if (teacherID === "421") await new Promise(resolve => setTimeout(resolve, 500));
    if (teacherID === "422") await new Promise(resolve => setTimeout(resolve, 300));
    try {
      await route.fulfill({ json: { entries: teacherID === "421" ? [
        { id: 1, school_id: 10, academic_year_id: 3, section_id: 8, section_name: "A", class_name: "Class 8", subject_id: 9, subject_name: "First Teacher Timetable Secret", teacher_principal_id: 421, teacher_username: "teacher.load.first", teacher_subject_assignment_id: 1, period_id: 7, period_number: 1, period_name: "Period 1", starts_at: "09:00", ends_at: "09:45", day_of_week: 1 },
      ] : [
        { id: 2, school_id: 10, academic_year_id: 3, section_id: 9, section_name: "B", class_name: "Class 9", subject_id: 10, subject_name: "Second Teacher Timetable", teacher_principal_id: 422, teacher_username: "teacher.load.second", teacher_subject_assignment_id: 2, period_id: 7, period_number: 1, period_name: "Period 1", starts_at: "09:00", ends_at: "09:45", day_of_week: 1 },
      ] } });
    } catch {
      // The first employee's in-flight request is intentionally aborted on profile change.
    }
  });
  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.load.first" }).click();
  let dialog = page.getByRole("dialog", { name: "Workload First" });
  const firstTimetableRequest = page.waitForRequest(request => {
    const url = new URL(request.url());
    return url.pathname.endsWith("/timetable/operational-week") && url.searchParams.get("teacher_principal_id") === "421";
  });
  await dialog.getByRole("button", { name: "Workload & Timetable" }).click();
  await firstTimetableRequest;
  await page.keyboard.press("Escape");
  await page.getByRole("button", { name: "View profile for teacher.load.second" }).click();
  dialog = page.getByRole("dialog", { name: "Workload Second" });
  const secondTimetableRequest = page.waitForRequest(request => {
    const url = new URL(request.url());
    return url.pathname.endsWith("/timetable/operational-week") && url.searchParams.get("teacher_principal_id") === "422";
  });
  await dialog.getByRole("button", { name: "Workload & Timetable" }).click();
  await secondTimetableRequest;
  await expect(dialog.getByRole("status")).toContainText("Loading teacher-scoped timetable");
  await expect(dialog.getByText("First Teacher Timetable Secret")).toHaveCount(0);
  await expect(dialog.getByText("Second Teacher Timetable")).toBeVisible();
  const workloadMetrics = dialog.locator(".staff-workload-summary article");
  await expect(workloadMetrics).toHaveCount(5);
  await expect(workloadMetrics.first().locator("span")).toHaveCSS("font-size", "10px");
  await expect(workloadMetrics.first().locator("span svg")).toHaveCount(0);
  await expect(workloadMetrics.first().locator("strong")).toHaveCSS("font-size", "19px");
  const metricRows = await workloadMetrics.evaluateAll(elements => elements.map(element => Math.round(element.getBoundingClientRect().top)));
  expect(new Set(metricRows).size).toBe(1);
  await expect(dialog.locator(".staff-workload-heading h3")).toHaveCSS("font-size", "14px");
  expect(await dialog.locator(".staff-workload-table thead th").first().evaluate(element => {
    const probe = document.createElement("div");
    probe.style.backgroundColor = "var(--color-surface-raised)";
    element.append(probe);
    const expected = getComputedStyle(probe).backgroundColor;
    probe.remove();
    return getComputedStyle(element).backgroundColor === expected;
  })).toBe(true);
  await expect(dialog.locator(".staff-workload-table tbody th").first()).toHaveCSS("background-color", "rgba(0, 0, 0, 0)");
  const workloadHeading = dialog.locator(".staff-workload-heading");
  await expect(workloadHeading).toHaveCSS("display", "flex");
  await expect(workloadHeading).toHaveCSS("justify-content", "space-between");
  await expect(workloadHeading.getByRole("button", { name: "Refresh" })).toBeVisible();
  await page.waitForTimeout(600);
  await expect(dialog.getByText("Second Teacher Timetable")).toBeVisible();
  await expect(dialog.getByText("First Teacher Timetable Secret")).toHaveCount(0);
});

test("staff profile does not retain the previous employee's qualifications while the next profile loads", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [
    { id: 1, principal_id: 431, school_id: 10, username: "teacher.qualification.first", employee_code: "EMP-QUAL-FIRST", full_name: "Qualification First", designation: "Teacher", mobile_number: "9876543216", employment_status: "active", profile_complete: true, status: "active" },
    { id: 2, principal_id: 432, school_id: 10, username: "teacher.qualification.second", employee_code: "EMP-QUAL-SECOND", full_name: "Qualification Second", designation: "Teacher", mobile_number: "9876543217", employment_status: "active", profile_complete: true, status: "active" },
  ];
  await signInAndOpenStaff(page, rows);
  await page.route("**/api/school/staff/*/qualifications", async route => {
    const principalID = new URL(route.request().url()).pathname.split("/")[4];

    if (principalID === "432") await new Promise(resolve => setTimeout(resolve, 400));
    const qualification = principalID === "431"
      ? { id: 1, staff_principal_id: 431, qualification_name: "First Employee Private Qualification", institution: "First Teacher College", verification_status: "verified" }
      : { id: 2, staff_principal_id: 432, qualification_name: "Second Employee Qualification", institution: "Second Teacher College", verification_status: "verified" };
    await route.fulfill({ json: { qualifications: [qualification] } });
  });

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.qualification.first" }).click();
  let dialog = page.getByRole("dialog", { name: "Qualification First" });
  await dialog.getByRole("button", { name: "Qualifications & Experience" }).click();
  await expect(dialog.getByText("First Employee Private Qualification")).toBeVisible();

  await page.keyboard.press("Escape");
  await page.getByRole("button", { name: "View profile for teacher.qualification.second" }).click();
  dialog = page.getByRole("dialog", { name: "Qualification Second" });
  await dialog.getByRole("button", { name: "Qualifications & Experience" }).click();
  await expect(dialog.getByRole("status").filter({ hasText: "Loading qualifications" })).toBeVisible();
  await expect(dialog.getByText("First Employee Private Qualification")).toHaveCount(0);
  await expect(dialog.getByText("Second Employee Qualification")).toBeVisible();
});

test("staff profile does not retain the previous employee's certifications or experience while the next profile loads", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [
    { id: 1, principal_id: 433, school_id: 10, username: "teacher.records.first", employee_code: "EMP-RECORDS-FIRST", full_name: "Records First", designation: "Teacher", mobile_number: "9876543218", employment_status: "active", profile_complete: true, status: "active" },
    { id: 2, principal_id: 434, school_id: 10, username: "teacher.records.second", employee_code: "EMP-RECORDS-SECOND", full_name: "Records Second", designation: "Teacher", mobile_number: "9876543219", employment_status: "active", profile_complete: true, status: "active" },
  ];
  await signInAndOpenStaff(page, rows);
  await page.route("**/api/school/staff/*/certifications", async route => {
    const principalID = new URL(route.request().url()).pathname.split("/")[4];
    if (principalID === "434") await new Promise(resolve => setTimeout(resolve, 400));
    const certification = principalID === "433"
      ? { id: 1, staff_principal_id: 433, certificate_name: "First Employee Private Certificate", issuing_organization: "First Certification Board", verification_status: "verified" }
      : { id: 2, staff_principal_id: 434, certificate_name: "Second Employee Certificate", issuing_organization: "Second Certification Board", verification_status: "verified" };
    await route.fulfill({ json: { certifications: [certification] } });
  });
  await page.route("**/api/school/staff/*/experience", async route => {
    const principalID = new URL(route.request().url()).pathname.split("/")[4];
    if (principalID === "434") await new Promise(resolve => setTimeout(resolve, 400));
    const experience = principalID === "433"
      ? { id: 1, staff_principal_id: 433, employer_name: "First Employee Private School", designation: "Senior Teacher First", employment_type: "permanent", start_date: "2018-04-01", end_date: "2021-03-31", is_current: false }
      : { id: 2, staff_principal_id: 434, employer_name: "Second Employee School", designation: "Teacher Second", employment_type: "contract", start_date: "2022-04-01", is_current: true };
    await route.fulfill({ json: { experience: [experience] } });
  });

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.records.first" }).click();
  let dialog = page.getByRole("dialog", { name: "Records First" });
  await dialog.getByRole("button", { name: "Qualifications & Experience" }).click();
  await expect(dialog.getByText("First Employee Private Certificate")).toBeVisible();
  await expect(dialog.getByText("First Employee Private School")).toBeVisible();

  await page.keyboard.press("Escape");
  await page.getByRole("button", { name: "View profile for teacher.records.second" }).click();
  dialog = page.getByRole("dialog", { name: "Records Second" });
  await dialog.getByRole("button", { name: "Qualifications & Experience" }).click();
  await expect(dialog.getByRole("status").filter({ hasText: "Loading certifications" })).toBeVisible();
  await expect(dialog.getByRole("status").filter({ hasText: "Loading experience" })).toBeVisible();
  await expect(dialog.getByText("First Employee Private Certificate")).toHaveCount(0);
  await expect(dialog.getByText("First Employee Private School")).toHaveCount(0);
  await expect(dialog.getByText("Second Employee Certificate")).toBeVisible();
  await expect(dialog.getByText("Second Employee School")).toBeVisible();
});

test("staff account access keeps role assignments read-only without delegation permissions", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 513, school_id: 10, username: "teacher.role-reader", staff_type: "teaching",
    employee_code: "EMP-ROLE-READ", full_name: "Role Reader", designation: "Teacher",
    mobile_number: "9876543213", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  const permissions = ["users.read", "roles.read"];
  const requests: Array<{ method: string; path: string }> = [];
  page.on("request", request => {
    const url = new URL(request.url());
    requests.push({ method: request.method(), path: url.pathname.replace(/^\/api/, "") });
  });
  await signInAndOpenStaff(page, rows, undefined, permissions);
  await page.route("**/api/school/roles", async route => {
    if (route.request().method() === "GET") {
      await route.fulfill({ json: { roles: [{ id: 4, role_key: "teacher", name: "Teacher", is_system: true, created_at: "2026-01-01T00:00:00Z" }] } });
      return;
    }
    await route.fulfill({ status: 403, json: { message: "Role changes are not permitted." } });
  });
  await page.route("**/api/school/staff/513/roles", async route => {
    if (route.request().method() === "GET") {
      await route.fulfill({ json: { roles: [{ role_id: 4, role_key: "teacher", name: "Teacher", is_system: true, assigned_at: "2026-01-01T00:00:00Z" }] } });
      return;
    }
    await route.fulfill({ status: 403, json: { message: "Role changes are not permitted." } });
  });

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.role-reader" }).click();
  const profile = page.getByRole("dialog", { name: "Role Reader" });
  await profile.getByRole("button", { name: "Account & Access" }).click();
  await expect(profile.getByText("Access roles")).toBeVisible();
  await expect(profile.getByText("Teacher", { exact: true })).toBeVisible();
  await expect(profile.getByText("You can view assigned roles but cannot change them.")).toBeVisible();
  await expect(profile.getByRole("button", { name: "Assign", exact: true })).toHaveCount(0);
  await expect(profile.getByRole("button", { name: "Remove Teacher role" })).toHaveCount(0);
  await expect(profile.getByText("You do not have permission to manage individual permission overrides.")).toBeVisible();
  expect(requests.some(item => item.path.includes("permission-delegations") || item.path.includes("permission-overrides") || item.path.endsWith("/school/permissions"))).toBe(false);
  expect(requests.some(item => (item.method === "POST" || item.method === "DELETE") && item.path.includes("/roles"))).toBe(false);
});

test("protected peer School Admin account is read-only for role and permission changes", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 517, school_id: 10, username: "teacher.protected-admin", protected_school_admin: true,
    employee_code: "EMP-PROTECTED-ADMIN", full_name: "Protected Admin", designation: "School Admin",
    mobile_number: "9876543211", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  const requests: Array<{ method: string; path: string }> = [];
  page.on("request", request => {
    const url = new URL(request.url());
    requests.push({ method: request.method(), path: url.pathname.replace(/^\/api/, "") });
  });
  await signInAndOpenStaff(page, rows, undefined, [
    "users.read", "roles.read", "roles.assign", "permissions.override",
  ]);
  await page.route("**/api/school/roles", async route => {
    await route.fulfill({ json: { roles: [
      { id: 4, role_key: "school_admin", name: "School Admin", is_system: true, created_at: "2026-01-01T00:00:00Z" },
      { id: 5, role_key: "teacher", name: "Teacher", is_system: true, created_at: "2026-01-01T00:00:00Z" },
    ] } });
  });
  await page.route("**/api/school/staff/517/roles**", async route => {
    if (route.request().method() === "GET") {
      await route.fulfill({ json: { roles: [
        { role_id: 4, role_key: "school_admin", name: "School Admin", is_system: true, assigned_at: "2026-01-01T00:00:00Z" },
      ] } });
      return;
    }
    await route.fulfill({ status: 403, json: { message: "Protected School Admin account." } });
  });
  await page.route("**/api/school/permissions", async route => {
    await route.fulfill({ json: { permissions: [
      { permission_key: "students.read_basic", description: "Read basic student information", is_delegable: true },
    ] } });
  });
  await page.route("**/api/school/permission-delegations", async route => {
    await route.fulfill({ json: { delegations: [
      { id: 31, school_id: 10, permission_key: "students.read_basic", can_assign_to_roles: false, can_override_users: true, granted_by: 2, created_at: "2026-01-01T00:00:00Z" },
    ] } });
  });
  await page.route("**/api/school/staff/517/permission-overrides**", async route => {
    if (route.request().method() === "GET") {
      await route.fulfill({ json: { overrides: [
        { id: 71, principal_id: 517, permission_key: "students.read_basic", effect: "deny", reason: "Existing policy", granted_by: 2, delegation_id: 31, created_at: "2026-01-01T00:00:00Z" },
      ] } });
      return;
    }
    await route.fulfill({ status: 403, json: { message: "Protected School Admin account." } });
  });

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.protected-admin" }).click();
  const profile = page.getByRole("dialog", { name: "Protected Admin" });
  await profile.getByRole("button", { name: "Account & Access" }).click();
  await expect(profile.getByText("Protected School Admin account: role changes are disabled.")).toBeVisible();
  await expect(profile.getByText("Protected School Admin account: individual permission overrides are disabled.")).toBeVisible();
  await expect(profile.getByRole("button", { name: "Assign", exact: true })).toHaveCount(0);
  await expect(profile.getByRole("button", { name: /Remove .* role/ })).toHaveCount(0);
  await expect(profile.getByRole("button", { name: "Save override" })).toHaveCount(0);
  await expect(profile.getByRole("button", { name: /Remove .* override/ })).toHaveCount(0);
  expect(requests.some(item =>
    (item.method === "POST" || item.method === "DELETE") &&
    (item.path.includes("/roles") || item.path.includes("permission-overrides")),
  )).toBe(false);
});

test("role assignment uses delegated permission and role removal requires explicit confirmation", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 514, school_id: 10, username: "teacher.role-admin", staff_type: "teaching",
    employee_code: "EMP-ROLE-ADMIN", full_name: "Role Admin", designation: "School Admin",
    mobile_number: "9876543212", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  const assignedRoles: Array<Record<string, unknown>> = [{
    role_id: 4, role_key: "teacher", name: "Teacher", is_system: true, assigned_at: "2026-01-01T00:00:00Z",
  }];
  let assignCalls = 0;
  let revokeCalls = 0;
  let roleAssignmentReads = 0;
  let auditReads = 0;
  let releaseAssignment: (() => void) | null = null;
  let notifyAssignmentStarted: (() => void) | null = null;
  const assignmentStarted = new Promise<void>(resolve => { notifyAssignmentStarted = resolve; });
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "roles.read", "roles.assign", "school.audit.read"]);
  await page.route("**/api/school/staff/514/audit-events**", async route => {
    auditReads += 1;
    await route.fulfill({ json: { events: [] } });
  });
  await page.route("**/api/school/roles", async route => {
    if (route.request().method() === "GET") {
      await route.fulfill({ json: { roles: [
        { id: 4, role_key: "teacher", name: "Teacher", is_system: true, created_at: "2026-01-01T00:00:00Z" },
        { id: 5, role_key: "librarian", name: "Librarian", is_system: false, created_at: "2026-01-01T00:00:00Z" },
      ] } });
      return;
    }
    await route.fulfill({ status: 403, json: { message: "Unexpected role collection mutation." } });
  });
  await page.route("**/api/school/staff/514/roles**", async route => {
    const url = new URL(route.request().url());
    const path = url.pathname.replace(/^\/api/, "");
    if (path === "/school/staff/514/roles" && route.request().method() === "GET") {
      roleAssignmentReads += 1;
      await route.fulfill({ json: { roles: assignedRoles } });
      return;
    }
    if (path === "/school/staff/514/roles/5" && route.request().method() === "POST") {
      assignCalls += 1;
      await new Promise<void>(resolve => {
        releaseAssignment = resolve;
        notifyAssignmentStarted?.();
      });
      assignedRoles.push({ role_id: 5, role_key: "librarian", name: "Librarian", is_system: false, assigned_at: "2026-11-22T00:00:00Z" });
      await route.fulfill({ json: { message: "Role assigned." } });
      return;
    }
    if (path === "/school/staff/514/roles/5" && route.request().method() === "DELETE") {
      revokeCalls += 1;
      const index = assignedRoles.findIndex(item => item.role_id === 5);
      if (index >= 0) assignedRoles.splice(index, 1);
      await route.fulfill({ json: { message: "Role removed." } });
      return;
    }
    await route.fulfill({ status: 404, json: { message: "Unexpected staff role request." } });
  });

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.role-admin" }).click();
  const profile = page.getByRole("dialog", { name: "Role Admin" });
  await profile.getByRole("button", { name: "History & Activity" }).click();
  await expect(profile.getByText("No audited activity is recorded for this employee yet.")).toBeVisible();
  const firstAuditReadCount = auditReads;
  await profile.getByRole("button", { name: "Account & Access" }).click();
  await expect(profile.getByText("Teacher", { exact: true })).toBeVisible();
  const firstRoleReadCount = roleAssignmentReads;
  expect(firstRoleReadCount).toBeGreaterThan(0);
  await page.keyboard.press("Escape");
  await page.getByRole("button", { name: "View profile for teacher.role-admin" }).click();
  const reopenedProfile = page.getByRole("dialog", { name: "Role Admin" });
  await reopenedProfile.getByRole("button", { name: "Account & Access" }).click();
  await expect.poll(() => roleAssignmentReads).toBeGreaterThan(firstRoleReadCount);
  const roleSelect = reopenedProfile.locator('button[aria-label="Role to assign to teacher.role-admin"]');
  await roleSelect.click();
  await page.locator(".app-select-popup").getByRole("option", { name: "Librarian (custom)" }).click();
  await reopenedProfile.getByRole("button", { name: "Assign", exact: true }).click();
  await assignmentStarted;
  await expect(reopenedProfile.getByRole("button", { name: "Assigning…" })).toBeDisabled();
  await reopenedProfile.locator("form.staff-role-assign").evaluate((form: HTMLFormElement) => form.requestSubmit());
  await page.waitForTimeout(150);
  expect(assignCalls).toBe(1);
  releaseAssignment?.();
  await expect(reopenedProfile.getByText("Role assigned. New permissions apply on the next protected request.")).toBeVisible();
  await expect(reopenedProfile.getByText("Librarian", { exact: true })).toBeVisible();

  await profile.getByRole("button", { name: "Remove Librarian role" }).click();
  const cancelRemoval = page.getByRole("dialog", { name: "Remove staff role?" });
  await cancelRemoval.getByRole("button", { name: "Cancel" }).click();
  expect(revokeCalls).toBe(0);
  await profile.getByRole("button", { name: "Remove Librarian role" }).click();
  const confirmRemoval = page.getByRole("dialog", { name: "Remove staff role?" });
  await confirmRemoval.getByRole("button", { name: "Remove role" }).click();
  await expect(profile.getByText("Role removed. Updated permissions apply on the next protected request.")).toBeVisible();
  await expect(profile.getByText("Librarian", { exact: true })).toHaveCount(0);
  expect(revokeCalls).toBe(1);
  await profile.getByRole("button", { name: "History & Activity" }).click();
  await expect.poll(() => auditReads).toBeGreaterThan(firstAuditReadCount);
});

test("Teacher role is not offered to an active Non-teaching employee", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 514, school_id: 10, username: "support.staff",
    employee_code: "EMP-SUPPORT-01", full_name: "Support Staff", designation: "Office Assistant",
    staff_type: "non_teaching", mobile_number: "9876543212", employment_status: "active",
    profile_complete: true, status: "active", must_change_password: false,
  }];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "roles.read", "roles.assign"]);
  await page.route("**/api/school/roles", async route => {
    await route.fulfill({ json: { roles: [
      { id: 4, role_key: "teacher", name: "Teacher", is_system: true, created_at: "2026-01-01T00:00:00Z" },
      { id: 5, role_key: "librarian", name: "Librarian", is_system: false, created_at: "2026-01-01T00:00:00Z" },
    ] } });
  });
  await page.route("**/api/school/staff/514/roles", async route => {
    await route.fulfill({ json: { roles: [] } });
  });

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for support.staff" }).click();
  const profile = page.getByRole("dialog", { name: "Support Staff" });
  await profile.getByRole("button", { name: "Account & Access" }).click();
  await expect(profile.getByText("Teacher role is available only for an account with an active login and an active Teaching employee profile.")).toBeVisible();

  const roleSelect = profile.locator('button[aria-label="Role to assign to support.staff"]');
  await roleSelect.click();
  await expect(page.locator(".app-select-popup").getByRole("option", { name: "Teacher (system)" })).toHaveCount(0);
  await expect(page.locator(".app-select-popup").getByRole("option", { name: "Librarian (custom)" })).toBeVisible();
});

test("staff permission overrides require a delegated permission, reason and removal confirmation", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 515, school_id: 10, username: "teacher.override-admin", staff_type: "teaching",
    employee_code: "EMP-OVERRIDE-ADMIN", full_name: "Override Admin", designation: "School Admin",
    mobile_number: "9876543213", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  const requests: Array<{ method: string; path: string }> = [];
  page.on("request", request => {
    const url = new URL(request.url());
    requests.push({ method: request.method(), path: url.pathname.replace(/^\/api/, "") });
  });
  const overrides: Array<Record<string, unknown>> = [];
  let saveCalls = 0;
  let deleteCalls = 0;
  let submittedPayload: Record<string, unknown> | null = null;
  let overrideReads = 0;
  let auditReads = 0;
  let releaseOverrideSave: (() => void) | null = null;
  let notifyOverrideSaveStarted: (() => void) | null = null;
  const overrideSaveStarted = new Promise<void>(resolve => { notifyOverrideSaveStarted = resolve; });
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "permissions.override", "school.audit.read"]);
  await page.route("**/api/school/staff/515/audit-events**", async route => {
    auditReads += 1;
    await route.fulfill({ json: { events: [] } });
  });
  await page.route("**/api/school/permissions", async route => {
    await route.fulfill({ json: { permissions: [
      { permission_key: "students.read_basic", description: "Read basic student information", is_delegable: true },
    ] } });
  });
  await page.route("**/api/school/permission-delegations", async route => {
    await route.fulfill({ json: { delegations: [
      { id: 31, school_id: 10, permission_key: "students.read_basic", can_assign_to_roles: false, can_override_users: true, granted_by: 2, created_at: "2026-01-01T00:00:00Z" },
    ] } });
  });
  await page.route("**/api/school/staff/515/permission-overrides**", async route => {
    const method = route.request().method();
    if (method === "GET") {
      overrideReads += 1;
      await route.fulfill({ json: { overrides } });
      return;
    }
    if (method === "POST") {
      saveCalls += 1;
      submittedPayload = route.request().postDataJSON() as Record<string, unknown>;
      await new Promise<void>(resolve => {
        releaseOverrideSave = resolve;
        notifyOverrideSaveStarted?.();
      });
      overrides.push({
        id: 71, principal_id: 515, permission_key: "students.read_basic",
        effect: "deny", reason: "Temporary roster access restriction",
        granted_by: 2, delegation_id: 31, created_at: "2026-11-22T00:00:00Z",
      });
      await route.fulfill({ json: { message: "Permission override saved." } });
      return;
    }
    if (method === "DELETE") {
      deleteCalls += 1;
      overrides.splice(0, overrides.length);
      await route.fulfill({ json: { message: "Permission override removed." } });
      return;
    }
    await route.fulfill({ status: 405, json: { message: "Unexpected override method." } });
  });

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.override-admin" }).click();
  const profile = page.getByRole("dialog", { name: "Override Admin" });
  await profile.getByRole("button", { name: "History & Activity" }).click();
  await expect(profile.getByText("No audited activity is recorded for this employee yet.")).toBeVisible();
  const firstAuditReadCount = auditReads;
  await profile.getByRole("button", { name: "Account & Access" }).click();
  await expect(profile.getByText("Individual permission overrides", { exact: true })).toBeVisible();
  const firstOverrideReadCount = overrideReads;
  expect(firstOverrideReadCount).toBeGreaterThan(0);
  expect(requests.some(item => item.method === "GET" && item.path === "/school/staff/515/roles")).toBe(false);
  await page.keyboard.press("Escape");
  await page.getByRole("button", { name: "View profile for teacher.override-admin" }).click();
  const reopenedProfile = page.getByRole("dialog", { name: "Override Admin" });
  await reopenedProfile.getByRole("button", { name: "Account & Access" }).click();
  await expect(reopenedProfile.getByText("Individual permission overrides", { exact: true })).toBeVisible();
  await expect.poll(() => overrideReads).toBeGreaterThan(firstOverrideReadCount);

  const permissionSelect = reopenedProfile.locator('button[aria-label="Delegated permission override for teacher.override-admin"]');
  await permissionSelect.click();
  await page.locator(".app-select-popup").getByRole("option", { name: /students.read_basic/ }).click();
  await profile.getByRole("button", { name: "Save override" }).click();
  await expect(profile.getByText("Choose a permission delegated for individual overrides.")).toHaveCount(0);
  await expect(profile.getByText("Explain why this permission exception is needed.")).toBeVisible();
  await reopenedProfile.getByLabel("Reason (required)").fill("Temporary roster access restriction");
  await reopenedProfile.getByRole("button", { name: "Save override" }).click();
  await overrideSaveStarted;
  await expect(reopenedProfile.getByRole("button", { name: "Saving…" })).toBeDisabled();
  await reopenedProfile.locator("form.staff-override-form").evaluate((form: HTMLFormElement) => form.requestSubmit());
  await page.waitForTimeout(150);
  expect(saveCalls).toBe(1);
  releaseOverrideSave?.();
  await expect(reopenedProfile.getByText("Permission override saved. It takes effect on the next protected request.")).toBeVisible();
  await expect(reopenedProfile.getByText("students.read_basic", { exact: true })).toBeVisible();
  expect(submittedPayload).toMatchObject({
    permission_key: "students.read_basic",
    effect: "deny",
    reason: "Temporary roster access restriction",
    delegation_id: 31,
  });

  // Re-saving the exact same effect, reason and active delegation is a no-op.
  await reopenedProfile.getByLabel("Reason (required)").fill("Temporary roster access restriction");
  const noChangeToast = page.evaluate(() => new Promise<{ kind: string; message: string }>(resolve => {
    window.addEventListener("sms:toast", event => {
      resolve((event as CustomEvent<{ kind: string; message: string }>).detail);
    }, { once: true });
  }));
  await reopenedProfile.getByRole("button", { name: "Save override" }).click();
  expect(await noChangeToast).toEqual({ kind: "info", message: "No changes to save." });
  expect(saveCalls).toBe(1);

  await profile.getByRole("button", { name: "Remove students.read_basic override" }).click();
  const cancelRemoval = page.getByRole("dialog", { name: "Remove permission override?" });
  await cancelRemoval.getByRole("button", { name: "Cancel" }).click();
  expect(deleteCalls).toBe(0);
  await profile.getByRole("button", { name: "Remove students.read_basic override" }).click();
  const confirmRemoval = page.getByRole("dialog", { name: "Remove permission override?" });
  await confirmRemoval.getByRole("button", { name: "Remove override" }).click();
  await expect(profile.getByText("Permission override removed. Effective permissions update on the next protected request.")).toBeVisible();
  await expect(profile.getByText("students.read_basic", { exact: true })).toHaveCount(0);
  expect(deleteCalls).toBe(1);
  await profile.getByRole("button", { name: "History & Activity" }).click();
  await expect.poll(() => auditReads).toBeGreaterThan(firstAuditReadCount);
});

test("standalone staff role and permission override dialogs reload employee access data after closing", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 516, school_id: 10, username: "teacher.standalone-access",
    employee_code: "EMP-STANDALONE", full_name: "Standalone Access Teacher", designation: "Teacher",
    mobile_number: "9876543214", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  let roleReads = 0;
  let overrideReads = 0;
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "roles.read", "roles.assign", "permissions.override"]);
  await page.route("**/api/school/roles", async route => {
    await route.fulfill({ json: { roles: [
      { id: 4, role_key: "teacher", name: "Teacher", is_system: true, created_at: "2026-01-01T00:00:00Z" },
    ] } });
  });
  await page.route("**/api/school/staff/516/roles", async route => {
    if (route.request().method() === "GET") {
      roleReads += 1;
      await route.fulfill({ json: { roles: [
        { role_id: 4, role_key: "teacher", name: "Teacher", is_system: true, assigned_at: "2026-01-01T00:00:00Z" },
      ] } });
      return;
    }
    await route.fulfill({ status: 405, json: { message: "Unexpected role mutation." } });
  });
  await page.route("**/api/school/permissions", async route => {
    await route.fulfill({ json: { permissions: [
      { permission_key: "students.read_basic", description: "Read basic student information", is_delegable: true },
    ] } });
  });
  await page.route("**/api/school/permission-delegations", async route => {
    await route.fulfill({ json: { delegations: [
      { id: 31, school_id: 10, permission_key: "students.read_basic", can_assign_to_roles: false, can_override_users: true, granted_by: 2, created_at: "2026-01-01T00:00:00Z" },
    ] } });
  });
  await page.route("**/api/school/staff/516/permission-overrides**", async route => {
    if (route.request().method() === "GET") {
      overrideReads += 1;
      await route.fulfill({ json: { overrides: [] } });
      return;
    }
    await route.fulfill({ status: 405, json: { message: "Unexpected permission override mutation." } });
  });

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  const manageRoles = page.getByRole("button", { name: "Manage roles for teacher.standalone-access" });
  await manageRoles.click();
  const roleDialog = page.getByRole("dialog", { name: "Access roles · teacher.standalone-access" });
  await expect(roleDialog.getByText("Teacher", { exact: true })).toBeVisible();
  const firstRoleReadCount = roleReads;
  expect(firstRoleReadCount).toBeGreaterThan(0);
  await page.keyboard.press("Escape");
  await expect(roleDialog).toHaveCount(0);
  await manageRoles.click();
  const reopenedRoleDialog = page.getByRole("dialog", { name: "Access roles · teacher.standalone-access" });
  await expect(reopenedRoleDialog.getByText("Teacher", { exact: true })).toBeVisible();
  await expect.poll(() => roleReads).toBeGreaterThan(firstRoleReadCount);
  await page.keyboard.press("Escape");

  const manageOverrides = page.getByRole("button", { name: "Manage permission overrides for teacher.standalone-access" });
  await manageOverrides.click();
  const overrideDialog = page.getByRole("dialog", { name: "Permission overrides · teacher.standalone-access" });
  await expect(overrideDialog.getByText("Individual permission overrides", { exact: true })).toBeVisible();
  const firstOverrideReadCount = overrideReads;
  expect(firstOverrideReadCount).toBeGreaterThan(0);
  await page.keyboard.press("Escape");
  await expect(overrideDialog).toHaveCount(0);
  await manageOverrides.click();
  const reopenedOverrideDialog = page.getByRole("dialog", { name: "Permission overrides · teacher.standalone-access" });
  await expect(reopenedOverrideDialog.getByText("Individual permission overrides", { exact: true })).toBeVisible();
  await expect.poll(() => overrideReads).toBeGreaterThan(firstOverrideReadCount);
});

test("staff profile history does not request audit events without school.audit.read", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 513, school_id: 10, username: "teacher.history.readonly",
    employee_code: "EMP-HIS-02", full_name: "Read Only History Teacher", designation: "Science Teacher",
    mobile_number: "9876543215", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false, created_at: "2026-04-01T00:00:00.000Z",
  }];
  await signInAndOpenStaff(page, rows, undefined, ["users.read"]);
  let auditRequests = 0;
  await page.route("**/api/school/staff/513/audit-events**", async route => {
    auditRequests += 1;
    await route.fulfill({ json: { events: [] } });
  });
  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.history.readonly" }).click();
  const dialog = page.getByRole("dialog", { name: "Read Only History Teacher" });
  await dialog.getByRole("button", { name: "History & Activity" }).click();
  await expect(dialog.getByText("You do not have permission to view audit history.")).toBeVisible();
  expect(auditRequests).toBe(0);
});

test("staff profile history is permission-gated and renders staff audit events", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 512, school_id: 10, username: "teacher.history",
    employee_code: "EMP-HIS-01", full_name: "History Teacher", designation: "Maths Teacher",
    mobile_number: "9876543214", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false, created_at: "2026-04-01T00:00:00.000Z",
  }];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "users.create", "users.update", "school.audit.read"]);
  await page.route("**/api/school/staff/512/audit-events**", async route => {
    await route.fulfill({ json: { events: [
      { id: 17, action: "staff.password.changed", resource_type: "staff_user", outcome: "success", actor_username: "history.teacher", metadata: { password_change_required_cleared: true }, created_at: "2026-11-22T16:00:00.000Z" },
      { id: 16, action: "staff.account.updated", resource_type: "staff_user", outcome: "success", actor_username: "school.admin", metadata: { old_username: "old-history-teacher", username: "history.teacher", sessions_revoked: true }, created_at: "2026-11-22T15:00:00.000Z" },
      { id: 15, action: "staff.account.disabled", resource_type: "staff_user", outcome: "success", actor_username: "school.admin", metadata: { target_principal_id: 512 }, created_at: "2026-11-22T14:00:00.000Z" },
      { id: 14, action: "staff.account.enabled", resource_type: "staff_user", outcome: "success", actor_username: "school.admin", metadata: { target_principal_id: 512 }, created_at: "2026-11-22T13:00:00.000Z" },
      { id: 13, action: "staff.password.reset", resource_type: "staff_user", outcome: "success", actor_username: "school.admin", metadata: { must_change_password: true }, created_at: "2026-11-22T12:00:00.000Z" },
      { id: 12, action: "staff.substitution.cancelled", resource_type: "staff_substitution", outcome: "success", actor_username: "school.admin", metadata: {}, created_at: "2026-11-22T11:00:00.000Z" },
      { id: 11, action: "staff.substitution.assigned", resource_type: "staff_substitution", outcome: "success", actor_username: "school.admin", metadata: {}, created_at: "2026-11-22T10:00:00.000Z" },
      { id: 10, action: "staff.leave.approved", resource_type: "staff_leave_request", outcome: "success", actor_username: "school.admin", metadata: {}, created_at: "2026-11-21T10:00:00.000Z" },
      { id: 9, action: "staff.profile.updated", resource_type: "staff_user", outcome: "success", actor_username: "school.admin", metadata: { employment_status: "active" }, created_at: "2026-11-20T10:00:00.000Z" },
      { id: 8, action: "staff.account.created", resource_type: "staff_user", outcome: "success", actor_username: "school.admin", metadata: { employee_code: "EMP-HIS-01" }, created_at: "2026-04-01T09:00:00.000Z" },
      { id: 9, action: "school.staff.role_assigned", resource_type: "staff_principal", outcome: "success", actor_username: "school.admin", metadata: { role_id: 4 }, created_at: "2026-03-31T09:00:00.000Z" },
      { id: 8, action: "school.staff.role_revoked", resource_type: "staff_principal", outcome: "success", actor_username: "school.admin", metadata: { role_id: 4 }, created_at: "2026-03-30T12:00:00.000Z" },
      { id: 7, action: "school.staff.permission_override.set", resource_type: "user_permission_override", outcome: "success", actor_username: "school.admin", metadata: { permission_key: "attendance.update", effect: "deny" }, created_at: "2026-03-30T09:00:00.000Z" },
      { id: 6, action: "school.staff.permission_override.removed", resource_type: "user_permission_override", outcome: "success", actor_username: "school.admin", metadata: { permission_key: "attendance.update" }, created_at: "2026-03-29T09:00:00.000Z" },
    ] } });
  });
  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.history" }).click();
  const dialog = page.getByRole("dialog", { name: "History Teacher" });
  await dialog.getByRole("button", { name: "History & Activity" }).click();
  await expect(dialog.getByText("Profile updated")).toBeVisible();
  await expect(dialog.getByText("Account disabled")).toBeVisible();
  await expect(dialog.getByText("Account enabled")).toBeVisible();
  await expect(dialog.getByText("Account credentials updated")).toBeVisible();
  await expect(dialog.getByText("Password changed")).toBeVisible();
  await expect(dialog.getByText("Password reset")).toBeVisible();
  await expect(dialog.getByText("Account created")).toBeVisible();
  await expect(dialog.getByText("Role assigned")).toBeVisible();
  await expect(dialog.getByText("Role removed")).toBeVisible();
  await expect(dialog.getByText("Individual permission override saved")).toBeVisible();
  await expect(dialog.getByText("Individual permission override removed")).toBeVisible();
  await expect(dialog.getByText("Leave approved")).toBeVisible();
  await expect(dialog.getByText("Class substitution assigned")).toBeVisible();
  await expect(dialog.getByText("Class substitution cancelled")).toBeVisible();
  await expect(dialog.getByText(/attendance, leave and substitution events/)).toBeVisible();
  await expect(dialog.getByText("school.admin").first()).toBeVisible();
  const expectedIST = new Intl.DateTimeFormat("en-IN", { dateStyle: "medium", timeStyle: "short", timeZone: "Asia/Kolkata" }).format(new Date("2026-11-22T11:00:00.000Z"));
  await expect(dialog.getByText(expectedIST)).toBeVisible();
});

test("leave-read-only permission opens applications without staff directory or mutation controls", async ({ page }) => {
  const staffDirectoryRequests: string[] = [];
  const leaveReads: string[] = [];
  page.on("request", request => {
    const pathname = new URL(request.url()).pathname;
    if (/^\/api\/school\/staff(?:\/|$)/.test(pathname)) staffDirectoryRequests.push(request.url());
    if (pathname === "/api/school/staff-leave/requests") leaveReads.push(request.url());
  });
  await signInAndOpenStaff(page, [], undefined, ["staff.leave.read"]);
  await expect(page.getByRole("heading", { name: "Staff Management" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Leave applications" })).toBeVisible();
  await expect(page.locator(".staff-leave-list-panel").getByRole("heading", { name: "Applications", exact: true })).toBeVisible();
  await expect(page.getByText("Leave Teacher")).toBeVisible();
  await expect(page.getByRole("heading", { name: "New request on behalf of staff" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Approve" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Reject" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: /Staff Directory/ })).toHaveCount(0);
  expect(leaveReads.length).toBeGreaterThan(0);
  expect(staffDirectoryRequests).toEqual([]);
});

test("holiday-read-only permission opens the calendar without staff directory or mutation controls", async ({ page }) => {
  const staffDirectoryRequests: string[] = [];
  const holidayReads: string[] = [];
  page.on("request", request => {
    const pathname = new URL(request.url()).pathname;
    if (/^\/api\/school\/staff(?:\/|$)/.test(pathname)) staffDirectoryRequests.push(request.url());
    if (pathname === "/api/school/holidays") holidayReads.push(request.url());
  });
  await signInAndOpenStaff(page, [], undefined, ["staff.holidays.read"]);
  await expect(page.getByRole("heading", { name: "Staff Management" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Holiday calendar", exact: true })).toBeVisible();
  await expect(page.getByText(/School holiday calendar/)).toBeVisible();
  await expect(page.getByText("School Foundation Day")).toBeVisible();
  await expect(page.getByRole("heading", { name: "Add school holiday" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Edit" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Deactivate" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Reactivate" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: /Staff Directory/ })).toHaveCount(0);
  expect(holidayReads.length).toBeGreaterThan(0);
  expect(staffDirectoryRequests).toEqual([]);
});

test("attendance-only permission opens the attendance workspace without loading the staff directory", async ({ page }) => {
  const staffDirectoryRequests: string[] = [];
  page.on("request", request => {
    const pathname = new URL(request.url()).pathname;
    if (/^\/api\/school\/staff(?:\/|$)/.test(pathname)) staffDirectoryRequests.push(request.url());
  });
  await signInAndOpenStaff(page, [], undefined, ["staff.attendance.read"]);
  await expect(page.getByRole("heading", { name: "Staff Management" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Staff attendance" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Switch to monthly summary", exact: true })).toBeVisible();
  await expect(page.getByRole("button", { name: /Staff Directory/ })).toHaveCount(0);
  expect(staffDirectoryRequests).toEqual([]);
});

test("staff substitution history exports every matching page", async ({ page }) => {
  const rows = Array.from({ length: 51 }, (_, index) => ({
    id: index + 1, timetable_entry_id: 700 + index, cover_date: "2026-11-16",
    original_teacher_principal_id: 501, original_teacher_name: "Original Teacher",
    substitute_teacher_principal_id: 502, substitute_teacher_name: "Substitute Teacher",
    approved_leave_request_id: null, reason: "Private reason must not be exported", status: "active",
    section_name: "A", class_name: "Class 6", subject_name: "Mathematics",
    period_number: 2, period_name: "Period 2", starts_at: "09:40", ends_at: "10:20",
    room: "Room 12", created_by_principal_id: 101, created_at: "2026-11-15T10:00:00.000Z",
  }));
  const requestedPages: number[] = [];
  await signInAndOpenStaff(page, [], undefined, ["staff.substitutions.read"]);
  await page.route("**/api/school/staff-substitutions/uncovered**", async route => {
    await route.fulfill({ json: {
      uncovered_periods: [],
      pagination: { page: 1, page_size: 50, total: 0 },
    } });
  });
  await page.route("**/api/school/staff-substitutions?*", async route => {
    const url = new URL(route.request().url());
    const pageNumber = Number(url.searchParams.get("page") ?? 1);
    const pageSize = Number(url.searchParams.get("page_size") ?? 50);
    requestedPages.push(pageNumber);
    await route.fulfill({ json: {
      substitutions: rows.slice((pageNumber - 1) * pageSize, pageNumber * pageSize),
      pagination: { page: pageNumber, page_size: pageSize, total: 51 },
    } });
  });
  await page.getByRole("button", { name: "Substitutions", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Substitute Teacher Coverage" })).toBeVisible();
  await expect(page.getByText("Showing 1–50 of 51")).toBeVisible();
  const downloadPromise = page.waitForEvent("download");
  await page.getByRole("button", { name: "Export all CSV" }).click();
  const download = await downloadPromise;
  expect(download.suggestedFilename()).toBe("staff-substitution-history.csv");
  const path = await download.path();
  expect(path).toBeTruthy();
  const csv = await readFile(path!, "utf8");
  expect(csv.startsWith("\uFEFF")).toBe(true);
  expect(csv.split(/\r?\n/)).toHaveLength(52);
  expect(csv).toContain("Substitute Teacher");
  expect(csv).not.toContain("Private reason");
  expect(requestedPages).toContain(2);
});

test("staff substitution CSV export preserves the selected date and staff filters across every page", async ({ page }) => {
  const coverDate = schoolDateValue();
  const rows = Array.from({ length: 51 }, (_, index) => ({
    id: index + 1, timetable_entry_id: 700 + index, cover_date: coverDate,
    original_teacher_principal_id: 501, original_teacher_name: "Original Teacher",
    substitute_teacher_principal_id: 502, substitute_teacher_name: "Substitute Teacher",
    approved_leave_request_id: null, reason: "Filtered export fixture", status: "active",
    section_name: "A", class_name: "Class 6", subject_name: "Mathematics",
    period_number: 2, period_name: "Period 2", starts_at: "09:40", ends_at: "10:20",
    room: "Room 12", created_by_principal_id: 101, created_at: "2026-11-15T10:00:00.000Z",
  }));
  const staffRows = [{
    id: 1, principal_id: 501, school_id: 10, username: "teacher.original",
    employee_code: "EMP-ORIGINAL", full_name: "Original Teacher",
    designation: "Mathematics Teacher", employment_status: "active",
    profile_complete: true, status: "active", must_change_password: false,
  }];
  const exportRequests: Array<{ page: number; from: string; to: string; staff: string; pageSize: number }> = [];
  let exportStarted = false;
  await signInAndOpenStaff(page, [], undefined, ["users.read", "staff.substitutions.read"]);
  await page.route("**/api/school/staff?*", async route => {
    const url = new URL(route.request().url());
    const search = url.searchParams.get("search") ?? "";
    await route.fulfill({ json: {
      staff: staffRows.filter(item => !search || item.full_name.toLowerCase().includes(search.toLowerCase())),
      total: staffRows.length,
      limit: Number(url.searchParams.get("limit") ?? 50),
      offset: Number(url.searchParams.get("offset") ?? 0),
    } });
  });
  await page.route("**/api/school/staff-substitutions?*", async route => {
    const url = new URL(route.request().url());
    const pageNumber = Number(url.searchParams.get("page") ?? 1);
    const pageSize = Number(url.searchParams.get("page_size") ?? 50);
    if (exportStarted) exportRequests.push({
      page: pageNumber,
      from: url.searchParams.get("from_date") ?? "",
      to: url.searchParams.get("to_date") ?? "",
      staff: url.searchParams.get("staff_principal_id") ?? "",
      pageSize,
    });
    await route.fulfill({ json: {
      substitutions: rows.slice((pageNumber - 1) * pageSize, pageNumber * pageSize),
      pagination: { page: pageNumber, page_size: pageSize, total: rows.length },
    } });
  });

  await page.getByRole("button", { name: "Substitutions", exact: true }).click();
  await chooseDatePickerValue(page, "Substitution history start date", coverDate);
  await chooseDatePickerValue(page, "Substitution history end date", coverDate);
  await page.getByRole("combobox", { name: "Search staff for substitution filter" }).fill("Original Teacher");
  await expect.poll(() => page.locator(".staff-substitution-record").count()).toBeGreaterThan(0);

  exportStarted = true;
  const downloadPromise = page.waitForEvent("download");
  await page.getByRole("button", { name: "Export all CSV" }).click();
  const download = await downloadPromise;
  expect(download.suggestedFilename()).toBe("staff-substitution-history.csv");
  await expect.poll(() => exportRequests.some(item => item.page === 2)).toBe(true);
  expect(exportRequests).toHaveLength(2);
  for (const request of exportRequests) {
    expect(request).toEqual({ page: request.page, from: coverDate, to: coverDate, staff: "501", pageSize: 50 });
  }
  expect(exportRequests.map(item => item.page)).toEqual([1, 2]);
});

test("staff substitution export rejects a failed later page without downloading partial CSV", async ({ page }) => {
  const rows=Array.from({length:50},(_,index)=>({
    id:index+1,timetable_entry_id:700+index,cover_date:"2026-11-16",
    original_teacher_principal_id:501,original_teacher_name:"Original Teacher",
    substitute_teacher_principal_id:502,substitute_teacher_name:"Substitute Teacher",
    approved_leave_request_id:null,reason:"Operational reason",status:"active",
    section_name:"A",class_name:"Class 6",subject_name:"Mathematics",
    period_number:2,period_name:"Period 2",starts_at:"09:40",ends_at:"10:20",
    room:"Room 12",created_by_principal_id:101,created_at:"2026-11-15T10:00:00.000Z",
  }));
  await signInAndOpenStaff(page,[],undefined,["users.read","staff.substitutions.read"]);
  await page.route("**/api/school/staff?*",async route=>{
    const url=new URL(route.request().url());
    await route.fulfill({json:{staff:[],total:0,limit:Number(url.searchParams.get("limit")??50),offset:Number(url.searchParams.get("offset")??0)}});
  });
  await page.route("**/api/school/staff-substitutions?*",async route=>{
    const url=new URL(route.request().url());
    const pageNumber=Number(url.searchParams.get("page")??1);
    if(pageNumber===2){await route.fulfill({status:503,json:{message:"Temporary report failure"}});return;}
    await route.fulfill({json:{substitutions:rows,pagination:{page:1,page_size:50,total:51}}});
  });
  await page.getByRole("button", { name: "Substitutions", exact: true }).click();
  await expect(page.getByRole("heading",{name:"Substitute Teacher Coverage"})).toBeVisible();
  const noDownload=page.waitForEvent("download",{timeout:1000}).catch(()=>null);
  await page.getByRole("button",{name:"Export all CSV"}).click();
  await expect(page.getByRole("alert").filter({hasText:"No partial CSV was created"})).toBeVisible();
  expect(await noDownload).toBeNull();
  await expect(page.getByRole("combobox",{name:"Search staff for substitution filter"})).toBeEnabled();
  await expect(page.getByRole("button",{name:"Export all CSV"})).toBeEnabled();
});

test("staff substitution CSV export rejects malformed pagination metadata and records", async ({ page }) => {
  const rows = Array.from({ length: 50 }, (_, index) => ({
    id: index + 1, timetable_entry_id: 700 + index, cover_date: "2026-11-16",
    original_teacher_principal_id: 501, original_teacher_name: "Original Teacher",
    substitute_teacher_principal_id: 502, substitute_teacher_name: "Substitute Teacher",
    approved_leave_request_id: null, reason: "Export integrity fixture", status: "active",
    section_name: "A", class_name: "Class 6", subject_name: "Mathematics",
    period_number: 2, period_name: "Period 2", starts_at: "09:40", ends_at: "10:20",
    room: "Room 12", created_by_principal_id: 101, created_at: "2026-11-15T10:00:00.000Z",
  }));
  let scenario: "stable" | "changed-total" | "duplicate-id" | "incomplete-page" | "wrong-page" | "wrong-page-size" | "invalid-id" = "stable";
  let exporting = false;
  await signInAndOpenStaff(page, [], undefined, ["staff.substitutions.read"]);
  await page.route("**/api/school/staff-substitutions/uncovered**", async route => {
    await route.fulfill({ json: {
      uncovered_periods: [],
      pagination: { page: 1, page_size: 50, total: 0 },
    } });
  });
  await page.route("**/api/school/staff-substitutions?*", async route => {
    const url = new URL(route.request().url());
    const pageNumber = Number(url.searchParams.get("page") ?? 1);
    if (!exporting || pageNumber === 1) {
      await route.fulfill({ json: {
        substitutions: rows,
        pagination: { page: pageNumber, page_size: 50, total: 51 },
      } });
      return;
    }
    if (scenario === "changed-total") {
      await route.fulfill({ json: {
        substitutions: [{ ...rows[0], id: 51, timetable_entry_id: 751 }],
        pagination: { page: 2, page_size: 50, total: 52 },
      } });
      return;
    }
    if (scenario === "duplicate-id") {
      await route.fulfill({ json: {
        substitutions: [{ ...rows[0], timetable_entry_id: 751 }],
        pagination: { page: 2, page_size: 50, total: 51 },
      } });
      return;
    }
    if (scenario === "incomplete-page") {
      await route.fulfill({ json: {
        substitutions: [],
        pagination: { page: 2, page_size: 50, total: 51 },
      } });
      return;
    }
    if (scenario === "wrong-page") {
      await route.fulfill({ json: {
        substitutions: [{ ...rows[0], id: 51, timetable_entry_id: 751 }],
        pagination: { page: 1, page_size: 50, total: 51 },
      } });
      return;
    }
    if (scenario === "wrong-page-size") {
      await route.fulfill({ json: {
        substitutions: [{ ...rows[0], id: 51, timetable_entry_id: 751 }],
        pagination: { page: 2, page_size: 49, total: 51 },
      } });
      return;
    }
    if (scenario === "invalid-id") {
      await route.fulfill({ json: {
        substitutions: [{ ...rows[0], id: 0, timetable_entry_id: 751 }],
        pagination: { page: 2, page_size: 50, total: 51 },
      } });
      return;
    }
    await route.fulfill({ json: {
      substitutions: [{ ...rows[0], id: 51, timetable_entry_id: 751 }],
      pagination: { page: 2, page_size: 50, total: 51 },
    } });
  });
  await page.getByRole("button", { name: "Substitutions", exact: true }).click();
  await expect(page.getByText("Showing 1–50 of 51")).toBeVisible();

  for (const invalidScenario of ["changed-total", "duplicate-id", "incomplete-page", "wrong-page", "wrong-page-size", "invalid-id"] as const) {
    scenario = invalidScenario;
    exporting = true;
    const noDownload = page.waitForEvent("download", { timeout: 500 }).then(() => false).catch(() => true);
    await page.getByRole("button", { name: "Export all CSV" }).click();
    const expectedError = invalidScenario === "changed-total" || invalidScenario === "wrong-page" || invalidScenario === "wrong-page-size" ? "history changed while exporting" : invalidScenario === "duplicate-id" || invalidScenario === "invalid-id" ? "duplicate or invalid record" : "incomplete page";
    await expect(page.getByRole("alert").filter({ hasText: expectedError }).last()).toBeVisible();
    await expect(page.getByRole("alert").filter({ hasText: "No partial CSV was created" }).last()).toBeVisible();
    expect(await noDownload).toBe(true);
    exporting = false;
    await expect(page.getByRole("button", { name: "Export all CSV" })).toBeEnabled();
  }
});

test("staff substitution CSV neutralizes spreadsheet formulas in exported text fields", async ({ page }) => {
  const coverDate=schoolDateValue();
  const row={
    id:91,timetable_entry_id:791,cover_date:coverDate,
    original_teacher_principal_id:501,original_teacher_name:"+cmd|' /C calc'!A0",
    substitute_teacher_principal_id:502,substitute_teacher_name:"Substitute Teacher",
    approved_leave_request_id:null,reason:"Operational reason",status:"active",
    section_name:" -1+2",class_name:"=1+1",subject_name:"\t@SUM(1,1)",
    period_number:2,period_name:"Period 2",starts_at:"09:40",ends_at:"10:20",
    room:'Room "A"',created_by_principal_id:101,created_at:"2026-11-15T10:00:00.000Z",
  };
  await signInAndOpenStaff(page,[],undefined,["staff.substitutions.read"]);
  await page.route("**/api/school/staff-substitutions?*",async route=>{
    const url=new URL(route.request().url());
    const pageNumber=Number(url.searchParams.get("page")??1);
    await route.fulfill({json:{
      substitutions:pageNumber===1?[row]:[],
      pagination:{page:pageNumber,page_size:50,total:1},
    }});
  });
  await expect(page.getByRole("heading",{name:"Substitute Teacher Coverage"})).toBeVisible();
  const downloadPromise=page.waitForEvent("download");
  await page.getByRole("button",{name:"Export all CSV"}).click();
  const download=await downloadPromise;
  const path=await download.path();
  expect(path).toBeTruthy();
  const csv=await readFile(path!,"utf8");
  expect(csv).toContain('"\'=1+1"');
  expect(csv).toContain('"\' -1+2"');
  expect(csv).toContain("'\t@SUM(1,1)");
  expect(csv).toContain("\"'+cmd|' /C calc'!A0\"");
  expect(csv).toContain('"Room ""A"""');
});

test("staff substitution CSV export stays disabled when history is empty", async ({ page }) => {
  await signInAndOpenStaff(page, [], undefined, ["staff.substitutions.read"]);
  await page.route("**/api/school/staff-substitutions?*", async route => {
    const url = new URL(route.request().url());
    const pageNumber = Number(url.searchParams.get("page") ?? 1);
    await route.fulfill({
      json: {
        substitutions: [],
        pagination: { page: pageNumber, page_size: 50, total: 0 },
      },
    });
  });
  await expect(page.getByRole("heading", { name: "Substitute Teacher Coverage" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Export all CSV" })).toBeDisabled();
});

test("substitution-history-only permission opens read-only history without loading the staff directory", async ({ page }) => {
  const staffDirectoryRequests: string[] = [];
  page.on("request", request => {
    const pathname = new URL(request.url()).pathname;
    if (/^\/api\/school\/staff(?:\/|$)/.test(pathname)) staffDirectoryRequests.push(request.url());
  });
  await signInAndOpenStaff(page, [], undefined, ["staff.substitutions.read"]);
  await expect(page.getByRole("heading", { name: "Staff Management" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Substitute Teacher Coverage" })).toBeVisible();
  await expect(page.getByText("Dated coverage records")).toBeVisible();
  await expect(page.getByRole("button", { name: /Staff Directory/ })).toHaveCount(0);
  expect(staffDirectoryRequests).toEqual([]);
});


test("staff attendance shows the safe server reason when a bulk batch is rejected", async ({ page }) => {
 const staffRows:Array<Record<string,unknown>>=[
  {id:1,principal_id:614,school_id:10,username:"attendance.conflict.one",employee_code:"EMP-CONFLICT-01",full_name:"Conflict One",designation:"Teacher",employment_status:"active",profile_complete:true,status:"active",must_change_password:false},
 ];
 const records=[
  {id:null as number|null,school_id:10,staff_principal_id:614,employee_code:"EMP-CONFLICT-01",full_name:"Conflict One",designation:"Teacher",attendance_date:"",status:null as string|null},
 ];
 await signInAndOpenStaff(page,staffRows,undefined,["users.read","staff.attendance.read","staff.attendance.mark"]);
 await page.route("**/api/school/staff-attendance**",async route=>{
  const request=route.request();const url=new URL(request.url());
  if(request.method()==="GET"){for(const item of records)item.attendance_date=url.searchParams.get("date")??"";await route.fulfill({json:{date:url.searchParams.get("date"),data:records,pagination:{limit:50,offset:0,total:records.length}}});return;}
  if(request.method()==="POST"&&url.pathname.endsWith("/bulk")){await route.fulfill({status:201,json:{created:0}});return;}
  await route.fulfill({status:404,json:{message:"Unmocked staff attendance request"}});
 });
 await page.getByRole("button", { name: "Attendance",exact:true}).click();
   await switchStaffAttendanceView(page, "daily");
 await page.getByRole("button",{name:"Bulk status Present"}).click();
 await page.getByRole("button",{name:"Submit"}).click();
 const dialog=page.getByRole("dialog",{name:"Confirm bulk staff attendance"});
 await dialog.locator("button.app-modal-confirm").click();
 await expect(page.getByText("Attendance marked for 0 staff members; 1 already-marked staff skipped.")).toBeVisible();
});

test("staff attendance ignores duplicate bulk submissions while the batch is pending", async ({ page }) => {
 const staffRows:Array<Record<string,unknown>>=[
  {id:1,principal_id:612,school_id:10,username:"attendance.guard.one",employee_code:"EMP-GUARD-01",full_name:"Guard One",designation:"Teacher",employment_status:"active",profile_complete:true,status:"active",must_change_password:false},
  {id:2,principal_id:613,school_id:10,username:"attendance.guard.two",employee_code:"EMP-GUARD-02",full_name:"Guard Two",designation:"Teacher",employment_status:"active",profile_complete:true,status:"active",must_change_password:false},
 ];
 const records=[
  {id:null as number|null,school_id:10,staff_principal_id:612,employee_code:"EMP-GUARD-01",full_name:"Guard One",designation:"Teacher",attendance_date:"",status:null as string|null},
  {id:null as number|null,school_id:10,staff_principal_id:613,employee_code:"EMP-GUARD-02",full_name:"Guard Two",designation:"Teacher",attendance_date:"",status:null as string|null},
 ];
 let bulkPosts=0;let releaseBulk:(()=>void)|null=null;
 await signInAndOpenStaff(page,staffRows,undefined,["users.read","staff.attendance.read","staff.attendance.mark"]);
 await page.route("**/api/school/staff-attendance**",async route=>{
  const request=route.request();const url=new URL(request.url());
  if(request.method()==="GET"){for(const item of records)item.attendance_date=url.searchParams.get("date")??"";await route.fulfill({json:{date:url.searchParams.get("date"),data:records,pagination:{limit:50,offset:0,total:records.length}}});return;}
  if(request.method()==="POST"&&url.pathname.endsWith("/bulk")){
   bulkPosts++;const input=request.postDataJSON() as {entries:Array<{staff_principal_id:number;status:string}>};
   await new Promise<void>(resolve=>{releaseBulk=resolve;});
   for(const entry of input.entries){const item=records.find(record=>record.staff_principal_id===entry.staff_principal_id);if(item){item.id=702;item.status=entry.status;}}
   await route.fulfill({status:201,json:{created:input.entries.length}});return;
  }
  await route.fulfill({status:404,json:{message:"Unmocked staff attendance request"}});
 });
 await page.getByRole("button", { name: "Attendance",exact:true}).click();
   await switchStaffAttendanceView(page, "daily");
 await page.getByRole("button",{name:"Bulk status Present"}).click();
 await page.getByRole("button",{name:"Submit"}).click();
 const dialog=page.getByRole("dialog",{name:"Confirm bulk staff attendance"});
 const confirm=dialog.locator("button.app-modal-confirm");
 await confirm.click();await expect.poll(()=>bulkPosts).toBe(1);
 await confirm.evaluate(element=>element.dispatchEvent(new MouseEvent("click",{bubbles:true})));
 await expect.poll(()=>bulkPosts).toBe(1);
 releaseBulk?.();
 await expect(page.getByText("Attendance marked for 2 staff members; 0 already-marked staff skipped.")).toBeVisible();
});

test("bulk attendance restores P/A draft controls and skips already marked staff", async ({ page }) => {
 const staffRows: Array<Record<string, unknown>> = [
  {id:1,principal_id:651,school_id:10,username:"mixed.one",employee_code:"MIX-01",full_name:"Mixed Teacher One",designation:"Teacher",employment_status:"active",profile_complete:true,status:"active",must_change_password:false},
  {id:2,principal_id:652,school_id:10,username:"mixed.two",employee_code:"MIX-02",full_name:"Mixed Teacher Two",designation:"Teacher",employment_status:"active",profile_complete:true,status:"active",must_change_password:false},
  {id:3,principal_id:653,school_id:10,username:"mixed.marked",employee_code:"MIX-03",full_name:"Already Marked Teacher",designation:"Teacher",employment_status:"active",profile_complete:true,status:"active",must_change_password:false},
 ];
 const records=[
  {id:null as number|null,school_id:10,staff_principal_id:651,employee_code:"MIX-01",full_name:"Mixed Teacher One",designation:"Teacher",attendance_date:"",status:null as string|null},
  {id:null as number|null,school_id:10,staff_principal_id:652,employee_code:"MIX-02",full_name:"Mixed Teacher Two",designation:"Teacher",attendance_date:"",status:null as string|null},
  {id:99 as number|null,school_id:10,staff_principal_id:653,employee_code:"MIX-03",full_name:"Already Marked Teacher",designation:"Teacher",attendance_date:"",status:"late" as string|null},
 ];
 let submittedEntries:Array<{staff_principal_id:number;status:string}>=[];
 await signInAndOpenStaff(page,staffRows,undefined,["users.read","staff.attendance.read","staff.attendance.mark","staff.attendance.correct_past","staff.holidays.read"]);
 await page.route("**/api/school/holidays**",async route=>{await route.fulfill({json:{data:[]}});});
 await page.route("**/api/school/staff-attendance**",async route=>{
  const request=route.request();const url=new URL(request.url());
  if(request.method()==="GET"){for(const item of records)item.attendance_date=url.searchParams.get("date")??"";await route.fulfill({json:{date:url.searchParams.get("date"),data:records,pagination:{limit:50,offset:0,total:records.length}}});return;}
  if(request.method()==="POST"&&url.pathname.endsWith("/bulk")){const body=request.postDataJSON() as {entries:Array<{staff_principal_id:number;status:string}>};submittedEntries=body.entries;await route.fulfill({status:201,json:{created:body.entries.length}});return;}
  await route.fulfill({status:404,json:{message:"Unexpected attendance request"}});
 });
 await page.getByRole("button", { name: "Attendance",exact:true}).click();
 await switchStaffAttendanceView(page, "daily");
 await expect(page.getByRole("button",{name:"Mark All Present"})).toHaveCount(0);
 await expect(page.getByRole("button",{name:"Mark All Absent"})).toHaveCount(0);
 await expect(page.getByRole("button",{name:"Bulk status Present"})).toBeVisible();
 await expect(page.getByRole("button",{name:"Bulk status Absent"})).toBeVisible();
 await page.getByRole("button",{name:"Bulk status Absent"}).click();
 const previousDate = new Date(schoolDateValue() + "T12:00:00");
 previousDate.setDate(previousDate.getDate() - 1);
 if (previousDate.getDay() === 0) previousDate.setDate(previousDate.getDate() - 1);
 const previousDateValue = `${previousDate.getFullYear()}-${String(previousDate.getMonth()+1).padStart(2,"0")}-${String(previousDate.getDate()).padStart(2,"0")}`;
 await chooseDatePickerValue(page,"Staff attendance date",previousDateValue);
 await expect(page.getByRole("button",{name:"Bulk status Present"})).toHaveAttribute("aria-pressed","false");
 await expect(page.getByRole("button",{name:"Bulk status Absent"})).toHaveAttribute("aria-pressed","false");
 await page.getByRole("button",{name:"Bulk status Present"}).click();
 await expect(page.getByRole("button",{name:"Present for Mixed Teacher One"})).toHaveAttribute("aria-pressed","true");
 await page.getByRole("button",{name:"Absent for Mixed Teacher One"}).click();
 await expect(page.getByRole("button",{name:"Absent for Mixed Teacher One"})).toHaveAttribute("aria-pressed","true");
 expect(submittedEntries).toHaveLength(0);
 await page.getByRole("button",{name:"Submit"}).click();
 const dialog=page.getByRole("dialog",{name:"Confirm bulk staff attendance"});
 await expect(dialog).toContainText("2 unmarked staff on this page");
 await expect(dialog).toContainText("1 already marked staff will be skipped");
 await expect(dialog).toContainText("1 Present");
 await expect(dialog).toContainText("1 Absent");
 await dialog.getByRole("button",{name:"Mark 2 staff"}).click();
 await expect.poll(()=>submittedEntries.length).toBe(2);
 expect(submittedEntries).toEqual([{staff_principal_id:651,status:"absent"},{staff_principal_id:652,status:"present"}]);
 expect(submittedEntries.some(entry=>entry.staff_principal_id===653)).toBe(false);
 await expect(page.getByText("Attendance marked for 2 staff members; 1 already-marked staff skipped.")).toBeVisible();
});

test("selecting a Sunday attendance date requires exceptional attendance confirmation", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 552, school_id: 10, username: "sunday.attendance",
    employee_code: "EMP-SUNDAY-01", full_name: "Sunday Attendance Teacher", designation: "Teacher",
    employment_status: "active", profile_complete: true, status: "active", must_change_password: false,
  }];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.attendance.read", "staff.attendance.correct_past"]);
  await page.route("**/api/school/staff-attendance**", async route => {
    if (route.request().method() === "GET") {
      const requestedDate = new URL(route.request().url()).searchParams.get("date") ?? schoolDateValue();
      await route.fulfill({ json: { date: requestedDate, data: [], pagination: { limit: 50, offset: 0, total: 0 } } });
      return;
    }
    await route.fallback();
  });
  await page.getByRole("button", { name: "Attendance", exact: true }).click();
  const initialDate = await page.getByLabel("Staff attendance date").innerText();
  const sunday = new Date(schoolDateValue() + "T12:00:00");
  sunday.setDate(sunday.getDate() - ((sunday.getDay() + 7) % 7 || 7));
  const sundayValue = `${sunday.getFullYear()}-${String(sunday.getMonth() + 1).padStart(2, "0")}-${String(sunday.getDate()).padStart(2, "0")}`;
  await page.getByLabel("Staff attendance date").click();
  const calendar = page.getByRole("dialog", { name: "Choose staff attendance date" });
  const sundayLabel = sunday.toLocaleDateString("en-US", { weekday: "long", month: "long", day: "numeric", year: "numeric" });
  while (await calendar.getByRole("button", { name: "Previous month" }).isEnabled() &&
    !(await calendar.getByRole("button", { name: sundayLabel, exact: true }).count())) {
    await calendar.getByRole("button", { name: "Previous month" }).click();
  }
  await calendar.getByRole("button", { name: sundayLabel, exact: true }).click();
  const confirmation = page.getByRole("dialog", { name: "Confirm exceptional attendance date" });
  await expect(confirmation).toContainText(sundayValue);
  await expect(confirmation).toContainText("Sunday");
  await confirmation.getByRole("button", { name: "Cancel" }).click();
  await expect(page.getByLabel("Staff attendance date")).toContainText(initialDate);
  await page.getByLabel("Staff attendance date").click();
  const retryCalendar = page.getByRole("dialog", { name: "Choose staff attendance date" });
  while (await retryCalendar.getByRole("button", { name: "Previous month" }).isEnabled() &&
    !(await retryCalendar.getByRole("button", { name: sundayLabel, exact: true }).count())) {
    await retryCalendar.getByRole("button", { name: "Previous month" }).click();
  }
  await retryCalendar.getByRole("button", { name: sundayLabel, exact: true }).click();
  await page.getByRole("dialog", { name: "Confirm exceptional attendance date" }).getByRole("button", { name: "Continue" }).click();
  await expect(page.getByLabel("Staff attendance date")).toContainText(sunday.toLocaleDateString("en-GB", { day: "numeric", month: "short", year: "numeric" }));
});

test("staff attendance leave popup shows the complete leave type list and saves the selected code", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 551, school_id: 10, username: "leave.attendance",
    employee_code: "EMP-LEAVE-ATT-01", full_name: "Leave Attendance Teacher", designation: "Teacher",
    mobile_number: "9876543218", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.attendance.read", "staff.attendance.mark"]);
  let savedPayload: Record<string, unknown> | null = null;
  let attendanceMarked = false;
  await page.route("**/api/school/staff-attendance**", async route => {
    const request = route.request();
    if (request.method() === "GET") {
      const requestedDate = new URL(request.url()).searchParams.get("date") ?? schoolDateValue();
      await route.fulfill({ json: { date: requestedDate, data: [{
        id: attendanceMarked ? 991 : null, school_id: 10, staff_principal_id: 551, employee_code: "EMP-LEAVE-ATT-01",
        full_name: "Leave Attendance Teacher", designation: "Teacher", attendance_date: requestedDate,
        status: attendanceMarked ? "leave" : null, leave_type_code: attendanceMarked ? "SL" : null,
        leave_duration_type: attendanceMarked ? "half_day" : null, remarks: "",
      }], pagination: { limit: 50, offset: 0, total: 1 } } });
      return;
    }
    if (request.method() === "POST") {
      savedPayload = request.postDataJSON() as Record<string, unknown>;
      attendanceMarked = true;
      await route.fulfill({ status: 201, json: { data: {
        id: 991, school_id: 10, staff_principal_id: 551, employee_code: "EMP-LEAVE-ATT-01",
        full_name: "Leave Attendance Teacher", designation: "Teacher", attendance_date: schoolDateValue(),
        status: "leave", leave_type_code: "SL", leave_duration_type: "half_day", remarks: null,
      } } });
      return;
    }
    await route.fallback();
  });

  await page.getByRole("button", { name: "Attendance", exact: true }).click();
  await switchStaffAttendanceView(page, "daily");
  const attendanceRefresh = page.locator(".staff-attendance-panel .staff-refresh-button").first();
  await expect(attendanceRefresh).toContainText("Refresh");
  await expect(attendanceRefresh.locator("svg")).toBeVisible();
  await expect(page.getByRole("button", { name: "Present for Leave Attendance Teacher" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Absent for Leave Attendance Teacher" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Half day for Leave Attendance Teacher" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Late for Leave Attendance Teacher" })).toHaveCount(0);
  await page.getByRole("button", { name: "Leave for Leave Attendance Teacher" }).click();
  const dialog = page.getByRole("dialog", { name: "Mark staff leave" });
  const leaveTypeSelect = dialog.getByRole("button", { name: "Leave type" });
  await expect(leaveTypeSelect).toHaveText("Select leave type");
  await expect(dialog.getByRole("button", { name: "Save leave" })).toBeDisabled();
  await leaveTypeSelect.click();
  const leaveTypeDropdown = page.getByRole("listbox", { name: "Leave type" });
  await expect(page.locator(".app-select-popup")).toHaveCSS("position", "fixed");
  expect(await page.locator(".app-select-popup").evaluate(element => element.parentElement === document.body)).toBe(true);
  await expect(leaveTypeDropdown.getByRole("option", { name: "Casual Leave · CL", exact: true })).toBeVisible();
  await expect(leaveTypeDropdown.getByRole("option", { name: /Sick \/ Medical Leave/ })).toBeVisible();
  await expect(leaveTypeDropdown.getByRole("option", { name: /Earned Leave/ })).toBeVisible();
  await expect(leaveTypeDropdown.getByRole("option", { name: /Other Leave/ })).toBeVisible();
  await expect(leaveTypeDropdown.getByRole("option")).toHaveCount(10);
  await expect(page.getByRole("button", { name: /See more|See less/ })).toHaveCount(0);
  expect(await leaveTypeDropdown.evaluate(element => getComputedStyle(element).display)).toBe("flex");
  expect(await leaveTypeDropdown.getByRole("option").first().evaluate(element => element.getBoundingClientRect().height)).toBeLessThan(60);
  await leaveTypeDropdown.getByRole("option", { name: /Sick \/ Medical Leave/ }).click();
  await expect(dialog.getByRole("button", { name: "Half day" })).toHaveAttribute("aria-pressed", "false");
  await dialog.getByRole("button", { name: "Half day" }).click();
  await expect(dialog.getByRole("button", { name: "Half day" })).toHaveAttribute("aria-pressed", "true");
  await dialog.getByRole("button", { name: "Save leave" }).click();

  await expect(page.getByText("Staff attendance marked.")).toBeVisible();
  await expect(page.getByRole("button", { name: "Leave for Leave Attendance Teacher" })).toHaveText("SL");
  await expect(page.locator(".staff-attendance-leave-code")).toHaveCount(0);
  expect(savedPayload).toMatchObject({
    staff_principal_id: 551,
    status: "leave",
    leave_type_code: "SL",
    leave_duration_type: "half_day",
  });
});

test("staff attendance reset discards manually selected updates and restores saved values", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 552, school_id: 10, username: "reset.attendance",
    employee_code: "EMP-RESET-ATT-01", full_name: "Reset Attendance Teacher", designation: "Teacher",
    mobile_number: "9876543217", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  const requestedDate = schoolDateValue();
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.attendance.read", "staff.attendance.mark", "staff.attendance.update_same_day"]);
  let writeCalls = 0;
  await page.route("**/api/school/staff-attendance**", async route => {
    if (route.request().method() === "GET") {
      await route.fulfill({ json: { date: requestedDate, data: [{
        id: 992, school_id: 10, staff_principal_id: 552, employee_code: "EMP-RESET-ATT-01",
        full_name: "Reset Attendance Teacher", designation: "Teacher", attendance_date: requestedDate,
        status: "present", remarks: "",
      }], pagination: { limit: 50, offset: 0, total: 1 } } });
      return;
    }
    writeCalls += 1;
    await route.fulfill({ status: 200, json: { data: {} } });
  });
  await page.getByRole("button", { name: "Attendance", exact: true }).click();
  await switchStaffAttendanceView(page, "daily");
  const row = page.getByRole("row").filter({ hasText: "Reset Attendance Teacher" });
  await expect(row.getByRole("button", { name: "Present for Reset Attendance Teacher" })).toHaveAttribute("aria-pressed", "true");
  await row.getByRole("button", { name: "Absent for Reset Attendance Teacher" }).click();
  await expect(row.getByRole("button", { name: "Absent for Reset Attendance Teacher" })).toHaveAttribute("aria-pressed", "true");
  await expect(row.getByRole("button", { name: "Update", exact: true })).toBeEnabled();
  await page.getByRole("button", { name: "Reset", exact: true }).click();
  await expect(row.getByRole("button", { name: "Present for Reset Attendance Teacher" })).toHaveAttribute("aria-pressed", "true");
  await expect(row.getByRole("button", { name: "Absent for Reset Attendance Teacher" })).toHaveAttribute("aria-pressed", "false");
  expect(writeCalls).toBe(0);
});

test("staff attendance updates existing records, retries failed writes, and confirms historical corrections once", async ({ page }) => {
  const staffRows: Array<Record<string, unknown>> = [
    { id: 1, principal_id: 622, school_id: 10, username: "attendance.lifecycle", employee_code: "EMP-LIFE-01", full_name: "Lifecycle Teacher", designation: "Teacher", employment_status: "active", profile_complete: true, status: "active", must_change_password: false },
  ];
  const record = {
    id: 881, school_id: 10, staff_principal_id: 622, employee_code: "EMP-LIFE-01",
    full_name: "Lifecycle Teacher", designation: "Teacher", attendance_date: "",
    status: "present" as string | null, remarks: "",
  };
  let patchCalls = 0;
  let releaseSameDay: (() => void) | null = null;
  let releaseHistorical: (() => void) | null = null;
  await signInAndOpenStaff(page, staffRows, undefined, [
    "users.read", "staff.attendance.read", "staff.attendance.mark",
    "staff.attendance.update_same_day", "staff.attendance.correct_past",
  ]);
  await page.route("**/api/school/staff-attendance**", async route => {
    const request = route.request();
    const url = new URL(request.url());
    if (request.method() === "GET") {
      record.attendance_date = url.searchParams.get("date") ?? "";
      await route.fulfill({ json: {
        date: record.attendance_date,
        data: [{ ...record }],
        pagination: { limit: 50, offset: 0, total: 1 },
      } });
      return;
    }
    if (request.method() === "PATCH") {
      patchCalls += 1;
      const input = request.postDataJSON() as { status: string; remarks?: string };
      if (patchCalls === 1) {
        await route.fulfill({ status: 500, json: { message: "Temporary write failure" } });
        return;
      }
      if (patchCalls === 2) {
        await new Promise<void>(resolve => { releaseSameDay = resolve; });
      } else {
        await new Promise<void>(resolve => { releaseHistorical = resolve; });
      }
      record.status = input.status;
      record.remarks = input.remarks ?? "";
      await route.fulfill({ status: 200, json: { data: { ...record } } });
      return;
    }
    await route.fulfill({ status: 404, json: { message: "Unmocked staff attendance request" } });
  });

  await page.getByRole("button", { name: "Attendance", exact: true }).click();
  await switchStaffAttendanceView(page, "daily");
  const row = page.getByRole("row").filter({ hasText: "Lifecycle Teacher" });
  await expect(row).toBeVisible();
  await chooseStaffStatus(row, "Lifecycle Teacher", "Absent");
  const updateButton = row.getByRole("button", { name: "Update", exact: true });

  // A failed request must release the synchronous lock so a user can retry.
  await updateButton.click();
  await expect(page.getByText("Attendance could not be updated. Check the correction permission.")).toBeVisible();
  await expect(updateButton).toBeEnabled();
  await updateButton.click();
  await expect.poll(() => patchCalls).toBe(2);
  await updateButton.evaluate(element => element.dispatchEvent(new MouseEvent("click", { bubbles: true })));
  await expect.poll(() => patchCalls).toBe(2);
  releaseSameDay?.();
  await expect(page.getByText("Staff attendance updated.")).toBeVisible();
  await expect(row.getByRole("button", { name: "Absent for Lifecycle Teacher" })).toHaveAttribute("aria-pressed", "true");
  await expect(row.getByRole("button", { name: "Absent for Lifecycle Teacher" })).toBeEnabled(); // Mutation settlement waits for query invalidation before releasing the shared write lock.

  // Move to a past date, then verify the explicit correction confirmation and duplicate guard.
  const correctionDate = schoolDateOffset(-1);
  if (correctionDate.getDay() === 0) correctionDate.setDate(correctionDate.getDate() - 1);
  await page.getByLabel("Staff attendance date").click();
  const attendanceCalendar = page.getByRole("dialog", { name: "Choose staff attendance date" });
  await chooseCalendarDate(attendanceCalendar, correctionDate);
  const historicalRow = page.getByRole("row").filter({ hasText: "Lifecycle Teacher" });
  await expect(historicalRow).toBeVisible();
  await chooseStaffStatus(historicalRow, "Lifecycle Teacher", "Half day");
  await historicalRow.getByRole("button", { name: "Update", exact: true }).click();
  const correctionDialog = page.getByRole("dialog", { name: "Confirm historical attendance correction" });
  const confirmCorrection = correctionDialog.locator("button.app-modal-confirm");
  await expect(confirmCorrection).toBeVisible();
  await confirmCorrection.click();
  await expect.poll(() => patchCalls).toBe(3);
  await confirmCorrection.evaluate(element => element.dispatchEvent(new MouseEvent("click", { bubbles: true })));
  await expect.poll(() => patchCalls).toBe(3);
  releaseHistorical?.();
  await expect(page.getByText("Staff attendance updated.")).toBeVisible();
});

test("staff attendance supports search, individual and atomic bulk marking, and monthly summaries", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 512, school_id: 10, username: "teacher.attendance",
    employee_code: "EMP-ATT-01", full_name: "Attendance Teacher", designation: "Science Teacher",
    mobile_number: "9876543214", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false, created_at: "2026-04-01T00:00:00.000Z",
  }];
  await signInAndOpenStaff(page, rows, undefined, [
    "users.read", "staff.attendance.read", "staff.attendance.mark",
    "staff.attendance.update_same_day", "staff.attendance.correct_past",
    "staff.leave.read", "staff.holidays.read", "school.audit.read",
  ]);
  let auditReads = 0;
  await page.route("**/api/school/staff/512/audit-events**", async route => {
    auditReads += 1;
    await route.fulfill({ json: { events: [] } });
  });
  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.attendance" }).click();
  const attendanceProfile = page.getByRole("dialog", { name: "Attendance Teacher" });
  await attendanceProfile.getByRole("button", { name: "History & Activity" }).click();
  await expect(attendanceProfile.getByText("No audited activity is recorded for this employee yet.")).toBeVisible();
  const firstAttendanceAuditRead = auditReads;
  await page.keyboard.press("Escape");
  await page.route("**/api/school/staff-leave/requests?*", async route => {
    const url = new URL(route.request().url());
    if (!url.searchParams.has("from_date")) { await route.fallback(); return; }
    expect(url.searchParams.get("status")).toBe("approved");
    expect(url.searchParams.get("from_date")).toMatch(/^\d{4}-\d{2}-01$/);
    expect(url.searchParams.get("to_date")).toMatch(/^\d{4}-\d{2}-\d{2}$/);
    const page = Number(url.searchParams.get("page") ?? 1);
    const pageSize = Number(url.searchParams.get("page_size") ?? 100);
    const allApproved = Array.from({length:101},(_,index)=>({
      id:71+index,staff_principal_id:512,staff_name:"Attendance Teacher",employee_code:"EMP-ATT-01",
      leave_type_id:1,leave_type_name:index===100?"Leave 101":"Casual Leave",
      start_date:url.searchParams.get("from_date"),end_date:url.searchParams.get("from_date"),
      duration_type:"full_day",reason:"PRIVATE_LEAVE_REASON",status:"approved",
      created_at:"2026-11-01T00:00:00.000Z",
    }));
    await route.fulfill({json:{data:allApproved.slice((page-1)*pageSize,page*pageSize),pagination:{page,page_size:pageSize,total:allApproved.length}}});
  });
  let savedStatus = "";
  let savedRemarks = "";
  let bulkCreated = 0;
  let monthlyTotal = 101;
  const dailyRecords = [
    { id: null as number | null, school_id: 10, staff_principal_id: 512, employee_code: "EMP-ATT-01", full_name: "Attendance Teacher", designation: "Science Teacher", attendance_date: "", status: null as string | null },
    { id: null as number | null, school_id: 10, staff_principal_id: 513, employee_code: "EMP-ATT-02", full_name: "Bulk Attendance Teacher", designation: "English Teacher", attendance_date: "", status: null as string | null },
  ];
  await page.route("**/api/school/staff-attendance**", async route => {
    const request = route.request();
    const url = new URL(request.url());
    if (request.method() === "GET" && url.pathname.endsWith("/month")) {
      const limit = Number(url.searchParams.get("limit") ?? 50);
      const offset = Number(url.searchParams.get("offset") ?? 0);
      const allMonthly = Array.from({ length: 101 }, (_, index) => ({
        staff_principal_id: 512 + index,
        employee_code: `EMP-ATT-${String(index + 1).padStart(2, "0")}`,
        full_name: index === 0 ? "Attendance Teacher" : `Monthly Teacher ${index + 1}`,
        designation: "Science Teacher", present_days: index === 0 ? 1 : 0,
        absent_days: index === 0 ? 1 : 0, late_days: index === 0 ? 1 : 0, half_days: 0, leave_days: 0,
        records: index === 0 ? [{ id: 7, date: "2026-11-03", status: "present", remarks: "PRIVATE_ATTENDANCE_REMARK" }, { id: 8, date: "2026-11-04", status: "late" }, { id: 9, date: "2026-11-05", status: "absent" }] : [],
      }));
      await route.fulfill({ json: {
        month: url.searchParams.get("month"),
        data: allMonthly.slice(offset, Math.min(offset + limit, monthlyTotal)),
        pagination: { limit, offset, total: monthlyTotal },
      } });
      return;
    }
    if (request.method() === "GET") {
      for (const item of dailyRecords) item.attendance_date = url.searchParams.get("date") ?? "";
      const search = (url.searchParams.get("search") ?? "").toLocaleLowerCase();
      const status = url.searchParams.get("status") ?? "all";
      const filtered = dailyRecords.filter(item => {
        const matchesSearch = !search || [item.full_name, item.employee_code, item.designation].some(value => String(value ?? "").toLocaleLowerCase().includes(search));
        const matchesStatus = status === "all" || (status === "unmarked" ? !item.status : item.status === status);
        return matchesSearch && matchesStatus;
      });
      const limit = Number(url.searchParams.get("limit") ?? 50);
      const offset = Number(url.searchParams.get("offset") ?? 0);
      await route.fulfill({ json: { date: url.searchParams.get("date"), data: filtered.slice(offset, offset + limit), pagination: { limit, offset, total: filtered.length } } });
      return;
    }
    if (request.method() === "POST" && url.pathname.endsWith("/bulk")) {
      const input = request.postDataJSON() as { entries: Array<{staff_principal_id:number;status:string;remarks?:string}> };
      bulkCreated = input.entries.length;
      for (const entry of input.entries) {
        const item = dailyRecords.find(record => entry.staff_principal_id === record.staff_principal_id);
        if (item) { item.id = 23; item.status = entry.status; }
        if (entry.staff_principal_id === 512) { savedStatus = entry.status; savedRemarks = entry.remarks ?? ""; }
      }
      await route.fulfill({ status: 201, json: { created: bulkCreated } });
      return;
    }
    if (request.method() === "POST") {
      const input = request.postDataJSON() as { staff_principal_id: number; status: string; attendance_date: string; remarks?: string };
      savedStatus = input.status;
      savedRemarks = input.remarks ?? "";
      const item = dailyRecords.find(record => record.staff_principal_id === input.staff_principal_id);
      if (item) { item.id = 22; item.status = input.status; item.attendance_date = input.attendance_date; }
      await route.fulfill({ status: 201, json: { data: { ...item, id: 22 } } });
      return;
    }
    await route.fulfill({ status: 404, json: { message: "Unmocked staff attendance request" } });
  });
  await page.getByRole("button", { name: "Attendance", exact: true }).click();
  await switchStaffAttendanceView(page, "daily");
  await expect(page.getByRole("heading", { name: "Staff attendance" })).toBeVisible();
  await expect(page.getByText("Attendance Teacher", { exact: true })).toBeVisible();
  await expect(page.locator('[aria-label="Daily attendance pagination"]')).toHaveCount(0);
  // Search is substring-based, so use the unique designation to isolate this employee.
  await page.getByLabel("Search staff attendance").fill("Science Teacher");
  await expect(page.getByText("Bulk Attendance Teacher")).toHaveCount(0);
  await expect(page.getByText("Attendance Teacher", { exact: true })).toBeVisible();
  await page.getByLabel("Search staff attendance").fill("");
  await expect(page.getByText("Bulk Attendance Teacher")).toBeVisible();
  const attendanceDateControl = page.locator(".staff-attendance-toolbar .app-date-trigger");
  const attendanceSearchControl = page.getByLabel("Search staff attendance");
  const attendanceStatusControl = page.locator(".staff-attendance-filter-field .app-select-trigger");
  const dateHeight = (await attendanceDateControl.boundingBox())?.height;
  const searchHeight = (await attendanceSearchControl.boundingBox())?.height;
  const statusHeight = (await attendanceStatusControl.boundingBox())?.height;
  expect(dateHeight).toBeDefined();
  expect(searchHeight).toBeDefined();
  expect(statusHeight).toBeDefined();
  expect(Math.abs(dateHeight! - searchHeight!)).toBeLessThanOrEqual(1);
  expect(Math.abs(dateHeight! - statusHeight!)).toBeLessThanOrEqual(1);
  // Individual marking remains independent from the two page-level bulk actions.
  await expect(page.getByRole("button", { name: "Mark attendance for Attendance Teacher" })).toBeDisabled();
  await expect(page.getByRole("button", { name: "Mark attendance for Bulk Attendance Teacher" })).toBeDisabled();
  const firstRow = page.getByRole("row").filter({ hasText: "Attendance Teacher" }).first();
  await chooseStaffStatus(firstRow, "Attendance Teacher", "Present");
  await firstRow.getByRole("button", { name: "Add remark for Attendance Teacher" }).click();
  await expect(page.getByRole("dialog", { name: "Add attendance remark" })).toBeVisible();
  const remarkInput = page.getByLabel("Short note for Attendance Teacher");
  await expect(remarkInput).toHaveAttribute("placeholder", "Add a short note to remember");
  await expect(remarkInput).toHaveAttribute("maxlength", "100");
  await expect(remarkInput).toHaveCSS("resize", "none");
  await remarkInput.fill("Reached late due to transport delay");
  await page.getByRole("button", { name: "Save note" }).click();
  await expect(firstRow.getByText("Reached late due to…")).toBeVisible();
  await firstRow.getByRole("button", { name: "Mark attendance for Attendance Teacher" }).click();
  await expect.poll(() => savedStatus).toBe("present");
  await expect.poll(() => savedRemarks).toBe("Reached late due to transport delay");
  await expect(page.getByText("Staff attendance marked.")).toBeVisible();
  await page.getByLabel("Search staff attendance").fill("Bulk Attendance");
  await expect(page.getByText("Attendance Teacher", { exact: true })).toHaveCount(0);
  await page.getByRole("button",{name:"Bulk status Absent"}).click();
  await page.getByRole("button",{name:"Submit"}).click();
  await expect(page.getByRole("heading", { name: "Confirm bulk staff attendance" })).toBeVisible();
  const bulkConfirmation = page.getByRole("dialog", { name: "Confirm bulk staff attendance" });
  await expect(bulkConfirmation).toContainText("1 unmarked staff on this page");
  await expect(bulkConfirmation).toContainText("0 already marked staff will be skipped");
  await expect(bulkConfirmation).toContainText("Absent");
  await page.getByRole("button", { name: "Mark 1 staff", exact: true }).click();
  await expect.poll(() => bulkCreated).toBe(1);
  await expect(page.getByText("Attendance marked for 1 staff members; 0 already-marked staff skipped.")).toBeVisible();
  await page.getByLabel("Search staff attendance").fill("");
  await chooseStaffSelect(page, "Filter staff attendance status", "Absent");
  await expect(page.getByText("Bulk Attendance Teacher")).toBeVisible();
  await expect(page.getByText("Attendance Teacher", { exact: true })).toHaveCount(0);
  await page.getByRole("button", { name: "Attendance", exact: true }).click();
  await switchStaffAttendanceView(page, "monthly");
  await chooseMonthPickerValue(page.locator(".staff-attendance-panel"), "Attendance month", "2026-11");
  await expect(page.getByText("Attendance Teacher").first()).toBeVisible();
  await expect(page.locator('[aria-label="2026-11-03: Present"]')).toBeVisible();
  await expect(page.locator('[aria-label="2026-11-04: Legacy late"]')).toBeVisible();
  await expect(page.locator('[aria-label="2026-11-05: Absent"]')).toBeVisible();
  await expect(page.getByText("Showing 1–50 of 101 staff")).toBeVisible();
  await page.getByRole("button", { name: "Next" }).last().click();
  await expect(page.getByText("Monthly Teacher 51")).toBeVisible();
  await page.getByRole("button", { name: "Previous" }).last().click();
  await expect(page.getByText("Attendance Teacher").first()).toBeVisible();
  await expect(page.getByText("Calendar context", { exact: true })).toBeVisible();
  await expect(page.getByText("Approved leave and school holidays are shown for reference only; they are not included in attendance totals.", { exact: true })).toBeVisible();
  await expect(page.getByText("Approved leave", { exact: true })).toBeVisible();
  const monthlyCalendarContext = page.getByRole("region", { name: "Monthly leave and holiday context" });
  await expect(monthlyCalendarContext.getByText("Attendance Teacher", { exact: true }).first()).toBeVisible();
  await expect(monthlyCalendarContext.getByText("Casual Leave", { exact: true }).first()).toBeVisible();
  await expect(page.getByText("School holidays", { exact: true })).toBeVisible();
  await expect(page.getByText(/School Foundation Day/)).toBeVisible();
  const monthlyDownloadPromise = page.waitForEvent("download");
  await page.getByRole("button", { name: "Download complete monthly report" }).click();
  const monthlyDownload = await monthlyDownloadPromise;
  const monthlyPath = await monthlyDownload.path();
  expect(monthlyPath).toBeTruthy();
  const monthlyCSV = await readFile(monthlyPath!, "utf8");
  expect(monthlyCSV.startsWith("\uFEFF")).toBe(true);
  expect(monthlyCSV).toContain("EMP-ATT-01");
  expect(monthlyCSV).toContain("EMP-ATT-101");
  expect(monthlyCSV).not.toContain("PRIVATE_ATTENDANCE_REMARK");
  await page.getByRole("button", { name: "Next" }).last().click();
  await expect(page.getByText("Monthly Teacher 51")).toBeVisible();
  monthlyTotal = 50;
  await page.getByRole("button", { name: "Refresh" }).click();
  await expect(page.getByText("Monthly Teacher 2", { exact: true })).toBeVisible();
  await expect(page.locator('[aria-label="Monthly attendance pagination"]')).toHaveCount(0);
  await expect(page.getByText("Monthly Teacher 51")).toHaveCount(0);
  expect(monthlyCSV).not.toContain("PRIVATE_LEAVE_REASON");
  expect(monthlyCSV).toContain("Leave 101");

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.attendance" }).click();
  const refreshedAttendanceProfile = page.getByRole("dialog", { name: "Attendance Teacher" });
  await refreshedAttendanceProfile.getByRole("button", { name: "History & Activity" }).click();
  await expect.poll(() => auditReads).toBeGreaterThan(firstAttendanceAuditRead);
});

test("leave decisions refresh approved-leave context when attendance is reopened", async ({ page }) => {
  const staffRows:Array<Record<string,unknown>>=[{
    id:1,principal_id:530,school_id:10,username:"teacher.leave-context",
    employee_code:"EMP-LEAVE-CONTEXT",full_name:"Leave Context Teacher",designation:"Teacher",
    employment_status:"active",profile_complete:true,status:"active",must_change_password:false,
  }];
  let approvedContextReads=0;
  page.on("request",request=>{
    const url=new URL(request.url());
    if(request.method()==="GET"&&url.pathname==="/api/school/staff-leave/requests"&&url.searchParams.has("on_date"))approvedContextReads++;
  });
  await signInAndOpenStaff(page,staffRows,undefined,[
    "users.read","staff.attendance.read","staff.leave.read","staff.leave.decide",
  ],undefined,[{
    id: 21, staff_principal_id: 530, employee_code: "EMP-LEAVE-CONTEXT", staff_name: "Leave Context Teacher",
    leave_type_id: 1, leave_type_name: "Casual Leave", start_date: schoolDateValue(), end_date: schoolDateValue(),
    duration_type: "full_day", reason: "Family commitment", status: "pending", created_at: "2026-11-21T00:00:00.000Z",
  }]);
  await page.getByRole("button", { name: "Attendance",exact:true}).click();
   await switchStaffAttendanceView(page, "daily");
  await expect.poll(()=>approvedContextReads).toBeGreaterThan(0);
  const initialReads=approvedContextReads;
  await page.getByRole("button", { name: "Leave",exact:true}).click();

  const requestRow=page.getByRole("row").filter({hasText:"Leave Context Teacher"});
  await expect(requestRow).toContainText("pending");
  await requestRow.locator(".staff-leave-row-menu > summary").click();
  await requestRow.getByRole("group", { name: "Leave request actions" }).getByRole("button", { name: "Approve" }).click();
  const decision=page.getByRole("dialog",{name:"Approve leave request"});
  await decision.getByRole("button",{name:"Confirm approval"}).click();
  await expect(page.getByText("Leave request approved.")).toBeVisible();
  await expect(requestRow).toContainText(/Approved/);
  await page.getByRole("button", { name: "Attendance",exact:true}).click();
   await switchStaffAttendanceView(page, "daily");
  await expect.poll(()=>approvedContextReads).toBeGreaterThan(initialReads);
});

test("attendance drafts stay scoped to their selected date", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 520, school_id: 10, username: "teacher.date-draft",
    employee_code: "EMP-DATE-01", full_name: "Date Draft Teacher", designation: "Teacher",
    employment_status: "active", profile_complete: true, status: "active", must_change_password: false,
  }];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.attendance.read", "staff.attendance.mark", "staff.attendance.correct_past"]);
  await page.route("**/api/school/staff-attendance**", async route => {
    if (route.request().method() !== "GET") { await route.fulfill({ status: 201, json: { data: {} } }); return; }
    const requestedDate = new URL(route.request().url()).searchParams.get("date") ?? schoolDateValue();
    await route.fulfill({ json: { date: requestedDate, data: [{
      id: null, school_id: 10, staff_principal_id: 520, employee_code: "EMP-DATE-01",
      full_name: "Date Draft Teacher", designation: "Teacher", attendance_date: requestedDate, status: null, remarks: "",
    }] } });
  });
  await page.getByRole("button", { name: "Attendance", exact: true }).click();
  await switchStaffAttendanceView(page, "daily");
  const status = page.getByRole("group", { name: "Attendance status for Date Draft Teacher" });
  await chooseStaffStatus(page, "Date Draft Teacher", "Present");
  const presentChoice = status.getByRole("button", { name: "Present for Date Draft Teacher" });
  await expect(presentChoice).toHaveClass(/status-present/);
  await expect(presentChoice).toHaveAttribute("aria-pressed", "true");
  await expectTransitionedSemanticStatusColor(presentChoice, "--color-success");
  await chooseStaffStatus(page, "Date Draft Teacher", "Absent");
  const absentChoice = status.getByRole("button", { name: "Absent for Date Draft Teacher" });
  await expect(absentChoice).toHaveClass(/status-absent/);
  await expect(absentChoice).toHaveAttribute("aria-pressed", "true");
  await expectTransitionedSemanticStatusColor(absentChoice, "--color-danger");
  await chooseStaffStatus(page, "Date Draft Teacher", "Half day");
  const selectedHalfDay = status.getByRole("button", { name: "Half day for Date Draft Teacher" });
  await expect(selectedHalfDay).toHaveAttribute("aria-pressed", "true");
  await expect(selectedHalfDay).toHaveClass(/status-half_day/);
  await expectTransitionedSemanticStatusColor(selectedHalfDay, "--color-info");
  const selectedDate = schoolDateValue();
  const [year, month, day] = selectedDate.split("-").map(Number);
  const previousDate = new Date(year, month - 1, day - 1, 12);
  // A Sunday requires exceptional-date confirmation; keep this test focused on draft isolation.
  if (previousDate.getDay() === 0) previousDate.setDate(previousDate.getDate() - 1);
  const calendarDateOptions: Intl.DateTimeFormatOptions = {
    weekday: "long", month: "long", day: "numeric", year: "numeric",
  };
  const previousLabel = previousDate.toLocaleDateString("en-US", calendarDateOptions);
  await page.getByLabel("Staff attendance date").click();
  const calendar = page.getByRole("dialog", { name: "Choose staff attendance date" });
  if (previousDate.getMonth() !== month - 1 || previousDate.getFullYear() !== year) {
    await calendar.getByRole("button", { name: "Previous month" }).click();
  }
  await calendar.getByRole("button", { name: previousLabel }).click();
  for (const choice of ["Present", "Absent", "Half day"]) await expect(status.getByRole("button", { name: `${choice} for Date Draft Teacher` })).toHaveAttribute("aria-pressed", "false");
  await expect(status.getByRole("button", { name: "Leave for Date Draft Teacher" })).toHaveAttribute("aria-pressed", "false");
  await page.getByLabel("Staff attendance date").click();
  const returnCalendar = page.getByRole("dialog", { name: "Choose staff attendance date" });
  if (previousDate.getMonth() !== month - 1 || previousDate.getFullYear() !== year) {
    await returnCalendar.getByRole("button", { name: "Next month" }).click();
  }
  const selectedDateLabel = new Date(year, month - 1, day, 12)
    .toLocaleDateString("en-US", calendarDateOptions);
  await returnCalendar.getByRole("button", { name: selectedDateLabel }).click();
  const exceptionalDateDialog = page.getByRole("dialog", { name: "Confirm exceptional attendance date" });
  if (await exceptionalDateDialog.count()) await exceptionalDateDialog.getByRole("button", { name: "Continue" }).click();
  await expect(status.getByRole("button", { name: "Half day for Date Draft Teacher" })).toHaveAttribute("aria-pressed", "true");
});

test("staff leave request field errors clear as each required field is corrected", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 501, school_id: 10, username: "leave.validation",
    employee_code: "EMP-VALID-01", full_name: "Validation Teacher", designation: "Teacher",
    mobile_number: "9876543215", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  const permissions = ["users.read", "staff.leave.read", "staff.leave.manage_requests"];
  await signInAndOpenStaff(page, rows, undefined, permissions);
  await page.getByRole("button", { name: "Leave", exact: true }).click();
  await page.getByRole("button", { name: "New request on behalf of staff", exact: true }).click();
  await page.getByRole("button", { name: "Submit request" }).click();
  await expect(page.getByText("Select one employee.")).toBeVisible();
  await expect(page.getByText("Select a leave type.")).toBeVisible();
  await expect(page.getByText("Select a start date.")).toBeVisible();
  await expect(page.getByText("Select an end date.")).toBeVisible();
  await expect(page.getByText("Enter the reason for leave.")).toBeVisible();
  await expect(page.getByRole("combobox", { name: "Staff member" })).toHaveAttribute("aria-invalid", "true");
  await expect(page.getByRole("combobox", { name: "Staff member" })).toHaveAttribute("aria-describedby", "leave-staff-error");
  await expect(page.getByLabel("Leave type")).toHaveAttribute("aria-invalid", "true");
  await expect(page.getByLabel("Leave start date")).toHaveAttribute("aria-invalid", "true");
  await expect(page.getByLabel("Leave end date")).toHaveAttribute("aria-invalid", "true");
  await expect(page.getByLabel("Reason")).toHaveAttribute("aria-invalid", "true");
  await expect(page.getByLabel("Reason")).toHaveAttribute("aria-describedby", "leave-reason-error");

  const employeeSearch = page.getByRole("combobox", { name: "Staff member" });
  await employeeSearch.fill("Validation Teacher");
  await page.getByRole("listbox", { name: "Staff members" }).getByRole("option", { name: /Validation Teacher/ }).click();
  await expect(page.getByText("Select one employee.")).toHaveCount(0);
  await expect(employeeSearch).not.toHaveAttribute("aria-invalid", "true");

  await page.getByLabel("Leave type").click();
  await page.getByRole("option", { name: "Casual Leave", exact: true }).click();
  await expect(page.getByText("Select a leave type.")).toHaveCount(0);

  const today = schoolDateOffset(0);
  const tomorrow = schoolDateOffset(1);
  const dayAfterTomorrow = schoolDateOffset(2);
  await page.getByLabel("Leave start date").click();
  await chooseCalendarDate(page.getByRole("dialog", { name: "Choose leave start date" }), tomorrow);
  await expect(page.getByText("Select a start date.")).toHaveCount(0);
  await page.getByLabel("Leave end date").click();
  await chooseCalendarDate(page.getByRole("dialog", { name: "Choose leave end date" }), tomorrow);
  await expect(page.getByText("Select an end date.")).toHaveCount(0);

  await page.getByLabel("Leave start date").click();
  await chooseCalendarDate(page.getByRole("dialog", { name: "Choose leave start date" }), dayAfterTomorrow);
  await page.getByRole("button", { name: "Submit request" }).click();
  await expect(page.getByText("End date must be on or after the start date.")).toBeVisible();
  await expect(page.getByLabel("Leave end date")).toHaveAttribute("aria-describedby", "leave-end-date-error");

  await page.getByLabel("Leave start date").click();
  await chooseCalendarDate(page.getByRole("dialog", { name: "Choose leave start date" }), today);
  await expect(page.getByText("End date must be on or after the start date.")).toHaveCount(0);

  await page.getByLabel("Leave duration").click();
  await page.getByRole("option", { name: "Half day" }).click();
  await page.getByRole("button", { name: "Submit request" }).click();
  await expect(page.getByText("Half-day leave must cover one date only.")).toBeVisible();
  await expect(page.getByLabel("Leave duration")).toHaveAttribute("aria-describedby", "leave-duration-error");

  await page.getByLabel("Leave end date").click();
  await chooseCalendarDate(page.getByRole("dialog", { name: "Choose leave end date" }), today);
  await expect(page.getByText("Half-day leave must cover one date only.")).toHaveCount(0);

  await page.getByLabel("Reason").fill("Personal appointment");
  await expect(page.getByText("Enter the reason for leave.")).toHaveCount(0);
});

test("staff leave request submits a valid half-day application with its selected session", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 501, school_id: 10, username: "leave.submit",
    employee_code: "EMP-SUBMIT-01", full_name: "Submission Teacher", designation: "Teacher",
    mobile_number: "9876543215", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  const permissions = ["users.read", "staff.leave.read", "staff.leave.manage_requests"];
  let submitted: Record<string, unknown> | undefined;
  page.on("request", request => {
    if (request.method() === "POST" && new URL(request.url()).pathname === "/api/school/staff-leave/requests") {
      submitted = request.postDataJSON() as Record<string, unknown>;
    }
  });
  await signInAndOpenStaff(page, rows, undefined, permissions, undefined, []);
  await page.getByRole("button", { name: "Leave", exact: true }).click();
  await page.getByRole("button", { name: "New request on behalf of staff", exact: true }).click();


  const employeeSearch = page.getByRole("combobox", { name: "Staff member" });
  await employeeSearch.fill("Submission Teacher");
  await page.getByRole("listbox", { name: "Staff members" }).getByRole("option", { name: /Submission Teacher/ }).click();
  await page.getByLabel("Leave type").click();
  await page.getByRole("option", { name: "Casual Leave", exact: true }).click();
  const todayLabel = schoolDateLabel(schoolDateOffset(0));
  await page.getByLabel("Leave start date").click();
  await page.getByRole("dialog", { name: "Choose leave start date" }).getByRole("button", { name: todayLabel }).click();
  await page.getByLabel("Leave end date").click();
  await page.getByRole("dialog", { name: "Choose leave end date" }).getByRole("button", { name: todayLabel }).click();
  await page.getByLabel("Leave duration").click();
  await page.getByRole("option", { name: "Half day" }).click();
  const leaveDuration = page.getByRole("button", { name: "Leave duration" });
  await expect(leaveDuration).toHaveAttribute("aria-expanded", "false");
  const halfDaySession = page.getByRole("button", { name: "Half-day session" });
  await expect(halfDaySession).toBeVisible();
  await halfDaySession.scrollIntoViewIfNeeded();
  await halfDaySession.click();
  await page.getByRole("listbox", { name: "Half-day session" }).getByRole("option", { name: "Second half" }).click();
  await expect(halfDaySession).toContainText("Second half");
  await page.getByLabel("Reason").fill("Medical appointment");

  await page.getByRole("button", { name: "Submit request" }).click(); await page.getByRole("dialog", { name: "Submit leave request?" }).getByRole("button", { name: "Submit request", exact: true }).click();
  const submittedApplication = page.getByRole("row").filter({ hasText: "Submission Teacher" });
  await expect(submittedApplication).toBeVisible();
  await expect(submittedApplication).toContainText(/pending/i);
  expect(submitted).toMatchObject({
    staff_principal_id: 501,
    leave_type_id: 1,
    start_date: schoolDateValue(),
    end_date: schoolDateValue(),
    duration_type: "half_day",
    half_day_session: "second_half",
    reason: "Medical appointment",
  });
});

test("staff leave request suppresses duplicate submissions while the create request is pending", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 501, school_id: 10, username: "leave.double-submit",
    employee_code: "EMP-DOUBLE-01", full_name: "Double Submit Teacher", designation: "Teacher",
    mobile_number: "9876543215", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  const otherPendingDate = new Date(schoolDateValue() + "T12:00:00");
  otherPendingDate.setDate(otherPendingDate.getDate() + 1);
  const otherPendingDateValue = otherPendingDate.toISOString().slice(0, 10);
  let attempts = 0;
  let releaseRequest!: () => void;
  const requestGate = new Promise<void>(resolve => { releaseRequest = resolve; });
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.leave.read", "staff.leave.manage_requests"], undefined, [{ id: 21, staff_principal_id: 501, employee_code: "EMP-CANCEL-01", staff_name: "Cancel Teacher", leave_type_id: 1, leave_type_name: "Casual Leave", start_date: otherPendingDateValue, end_date: otherPendingDateValue, duration_type: "full_day", reason: "Cancellation guard test", status: "pending", created_at: "2026-12-01T10:00:00.000Z" }]);
  await page.route("**/api/school/staff-leave/requests", async route => {
    if (route.request().method() !== "POST") { await route.fallback(); return; }
    attempts += 1;
    await requestGate;
    await route.fulfill({ status: 201, json: { data: {
      id: 91, staff_principal_id: 501, employee_code: "EMP-DOUBLE-01", staff_name: "Double Submit Teacher",
      leave_type_id: 1, leave_type_name: "Casual Leave", start_date: schoolDateValue(),
      end_date: schoolDateValue(), duration_type: "full_day", reason: "Duplicate guard check",
      status: "pending", created_at: "2026-11-27T00:00:00.000Z",
    } } });
  });

  await page.getByRole("button", { name: "Leave", exact: true }).click();
  await page.getByRole("button", { name: "New request on behalf of staff", exact: true }).click();

  const employeeSearch = page.getByRole("combobox", { name: "Staff member" });
  await employeeSearch.fill("Double Submit Teacher");
  await page.getByRole("listbox", { name: "Staff members" }).getByRole("option", { name: /Double Submit Teacher/ }).click();
  await page.getByLabel("Leave type").click();
  await page.getByRole("option", { name: "Casual Leave", exact: true }).click();
  const startDateTrigger = page.getByRole("button", { name: "Leave start date" });
  await startDateTrigger.click();
  const startCalendar = page.getByRole("dialog", { name: "Choose leave start date" });
  const [triggerBounds, calendarBounds, modalBounds] = await Promise.all([startDateTrigger.boundingBox(), startCalendar.boundingBox(), page.getByRole("dialog", { name: "New request on behalf of staff" }).boundingBox()]);
  expect(triggerBounds).not.toBeNull(); expect(calendarBounds).not.toBeNull(); expect(modalBounds).not.toBeNull();
  expect(calendarBounds!.x).toBeGreaterThanOrEqual(modalBounds!.x - 1);
  expect(calendarBounds!.x + calendarBounds!.width).toBeLessThanOrEqual(modalBounds!.x + modalBounds!.width + 1);
  expect(Math.min(Math.abs(calendarBounds!.y - (triggerBounds!.y + triggerBounds!.height)), Math.abs(calendarBounds!.y + calendarBounds!.height - triggerBounds!.y))).toBeLessThanOrEqual(8);
  await chooseCalendarDate(startCalendar, new Date(schoolDateValue() + "T12:00:00"));
  const endDateTrigger = page.getByRole("button", { name: "Leave end date" });
  await endDateTrigger.click();
  const endCalendar = page.getByRole("dialog", { name: "Choose leave end date" });
  const [endTriggerBounds, endCalendarBounds, endModalBounds] = await Promise.all([endDateTrigger.boundingBox(), endCalendar.boundingBox(), page.getByRole("dialog", { name: "New request on behalf of staff" }).boundingBox()]);
  expect(endTriggerBounds).not.toBeNull(); expect(endCalendarBounds).not.toBeNull(); expect(endModalBounds).not.toBeNull();
  expect(endCalendarBounds!.x).toBeGreaterThanOrEqual(endModalBounds!.x - 1);
  expect(endCalendarBounds!.x + endCalendarBounds!.width).toBeLessThanOrEqual(endModalBounds!.x + endModalBounds!.width + 1);
  expect(Math.min(Math.abs(endCalendarBounds!.y - (endTriggerBounds!.y + endTriggerBounds!.height)), Math.abs(endCalendarBounds!.y + endCalendarBounds!.height - endTriggerBounds!.y))).toBeLessThanOrEqual(8);
  await chooseCalendarDate(endCalendar, new Date(schoolDateValue() + "T12:00:00"));
  await page.getByLabel("Reason").fill("Duplicate guard check");

  const form = page.locator("form.staff-leave-form").first();
  await form.getByRole("button", { name: "Submit request" }).click();
  await page.getByRole("dialog", { name: "Submit leave request?" }).getByRole("button", { name: "Submit request", exact: true }).click();
  await expect.poll(() => attempts).toBe(1);
  await form.evaluate(element => (element as HTMLFormElement).requestSubmit());
  expect(attempts).toBe(1);
  releaseRequest();
  await expect(page.getByText("Leave request created and sent for approval.")).toBeVisible();
});

test("staff leave decisions suppress duplicate confirmation while the decision is pending", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 501, school_id: 10, username: "leave.decision-guard",
    employee_code: "EMP-DECISION-01", full_name: "Decision Teacher", designation: "Teacher",
    mobile_number: "9876543215", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  let attempts = 0;
  let releaseRequest!: () => void;
  const requestGate = new Promise<void>(resolve => { releaseRequest = resolve; });
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.leave.read", "staff.leave.decide"], undefined, [{ id: 21, staff_principal_id: 501, employee_code: "EMP-DECISION-01", staff_name: "Decision Teacher", leave_type_id: 1, leave_type_name: "Casual Leave", start_date: schoolDateValue(), end_date: schoolDateValue(), duration_type: "full_day", reason: "Decision guard test", status: "pending", created_at: "2026-12-01T10:00:00.000Z" }]);
  await page.route("**/api/school/staff-leave/requests/21/approve", async route => {
    attempts += 1;
    await requestGate;
    await route.fulfill({ json: { message: "Decision saved" } });
  });

  await page.getByRole("button", { name: "Leave", exact: true }).click();
  const leaveRow = await openLeaveRequestRowMenu(page, "Decision Teacher");
  await leaveRow.getByRole("button", { name: "Approve" }).click();
  const dialog = page.getByRole("dialog", { name: "Approve leave request" });
  const confirm = dialog.getByRole("button", { name: "Confirm approval" });
  await confirm.evaluate(element => {
    element.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true }));
    element.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true }));
  });
  await expect.poll(() => attempts).toBe(1);
  expect(attempts).toBe(1);
  releaseRequest();
  await expect(page.getByText("Leave request approved.")).toBeVisible();
});

test("staff leave cancellation suppresses duplicate confirmation while cancellation is pending", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 501, school_id: 10, username: "leave.cancel-guard",
    employee_code: "EMP-CANCEL-01", full_name: "Cancel Teacher", designation: "Teacher",
    mobile_number: "9876543215", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  let attempts = 0;
  let releaseRequest!: () => void;
  const requestGate = new Promise<void>(resolve => { releaseRequest = resolve; });
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.leave.read", "staff.leave.manage_requests"], undefined, [{ id: 21, staff_principal_id: 501, employee_code: "EMP-CANCEL-01", staff_name: "Cancel Teacher", leave_type_id: 1, leave_type_name: "Casual Leave", start_date: schoolDateValue(), end_date: schoolDateValue(), duration_type: "full_day", reason: "Cancellation guard test", status: "pending", created_at: "2026-12-01T10:00:00.000Z" }]);
  await page.route("**/api/school/staff-leave/requests/21/cancel", async route => {
    attempts += 1;
    await requestGate;
    await route.fulfill({ json: { message: "Request cancelled" } });
  });

  await page.getByRole("button", { name: "Leave", exact: true }).click();
  const leaveRow = await openLeaveRequestRowMenu(page, "Cancel Teacher");
  await leaveRow.getByRole("button", { name: "Cancel request" }).click();
  const dialog = page.getByRole("dialog", { name: "Cancel leave request?" });
  const confirm = dialog.getByRole("button", { name: "Cancel request", exact: true });
  await confirm.evaluate(element => {
    element.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true }));
    element.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true }));
  });
  await expect.poll(() => attempts).toBe(1);
  expect(attempts).toBe(1);
  await expect(dialog.locator("button.app-modal-confirm")).toBeDisabled();
  releaseRequest();
  await expect(page.getByText("Leave request cancelled.")).toBeVisible();
});

test("school leave catalogue exposes no create or update action", async ({ page }) => {
  let writes = 0;
  await signInAndOpenStaff(page, [], undefined, ["users.read", "staff.leave.read", "staff.leave.manage_types"]);
  await page.route("**/api/school/staff-leave/types", async route => {
    if (route.request().method() !== "GET") writes += 1;
    await route.fallback();
  });
  await page.getByRole("button", { name: "Leave", exact: true }).click();
  await expect(page.getByRole("button", { name: "Leave types", exact: true })).toHaveCount(0);
  expect(writes).toBe(0);
});

test("school holiday creation suppresses duplicate form submissions while saving", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [];
  let attempts = 0;
  let releaseRequest!: () => void;
  const requestGate = new Promise<void>(resolve => { releaseRequest = resolve; });
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.holidays.read", "staff.holidays.manage"]);
  await page.route("**/api/school/holidays/academic-years", async route => {
    await route.fulfill({ json: { data: [
      { id: 2026, name: "2026-2027", starts_on: "2026-04-01", ends_on: "2027-03-31", status: "active", is_current: true },
    ] } });
  });
  await page.route(url => url.pathname === "/api/school/holidays", async route => {
    if (route.request().method() === "GET") {
      const date = schoolDateOffset(2).toISOString().slice(0, 10);
      await route.fulfill({ json: { data: [
        { id: 31, academic_year_id: 2026, start_date: date, end_date: date, holiday_date: date, category: "school_closure_special", name: "Active School Day", description: null, is_active: true },
        { id: 32, academic_year_id: 2026, start_date: date, end_date: date, holiday_date: date, category: "school_closure_special", name: "Inactive School Day", description: null, is_active: false },
      ] } });
      return;
    }
    if (route.request().method() !== "POST") { await route.fallback(); return; }
    attempts += 1;
    await requestGate;
    await route.fulfill({ status: 201, json: { data: {
      id: 92, academic_year_id: 2026, start_date: schoolDateValue(), end_date: schoolDateValue(), holiday_date: schoolDateValue(), category: "school_closure_special", name: "One-time School Event",
      description: null, is_active: true,
    } } });
  });

  await page.getByRole("button", { name: "Holidays", exact: true }).click();
  const holidayCalendar = page.locator(".staff-leave-holiday-panel");
  await expect(holidayCalendar.locator(".staff-leave-holiday-details strong").getByText("Active School Day", { exact: true })).toBeVisible();
  await expect(holidayCalendar.locator(".staff-leave-holiday-details strong").getByText("Inactive School Day", { exact: true })).toBeVisible();
  await expect(holidayCalendar.locator(".staff-leave-holiday-active.is-active")).toHaveText("Active");
  await expect(holidayCalendar.locator(".staff-leave-holiday-inactive.is-inactive")).toHaveText("Inactive");
  await expect(holidayCalendar.locator(".staff-leave-holiday-summary .is-active")).toHaveText("1 active");
  await expect(holidayCalendar.locator(".staff-leave-holiday-summary .is-inactive")).toHaveText("1 inactive");
  await expect(holidayCalendar.locator(".staff-leave-category.is-info").first()).toBeVisible();
  await page.getByRole("button", { name: "Add holiday", exact: true }).click();
  const dialog = page.getByRole("dialog", { name: "Add school holiday" });
  const oneDayHolidayDate = schoolDateValue();
  await chooseDatePickerValue(page, "Holiday start date", oneDayHolidayDate);
  await expect(dialog.getByRole("button", { name: "Holiday end date" })).toContainText(new Date(`${oneDayHolidayDate}T00:00:00`).toLocaleDateString("en-IN", { day: "2-digit", month: "short", year: "numeric" }));
  await page.getByLabel("Holiday category").click();
  await page.getByRole("option", { name: "School Closure / Special Holiday" }).click();
  await dialog.getByLabel(/Holiday name/).fill("One-time School Event");
  const form = dialog.locator("form.staff-leave-modal-form");
  const description = form.locator("textarea");
  const holidayName = form.getByLabel(/Holiday name/);
  await expect(description).toBeVisible();
  expect(await description.evaluate(element => getComputedStyle(element).backgroundColor))
    .toBe(await holidayName.evaluate(element => getComputedStyle(element).backgroundColor));
  const modalBody = dialog.locator(".app-modal-content");
  expect(await modalBody.evaluate(element => element.scrollHeight <= element.clientHeight + 1)).toBe(true);
  await form.getByRole("button", { name: "Save holiday" }).click();
  await page.getByRole("button", { name: "Save holiday", exact: true }).last().click(); await expect.poll(() => attempts).toBe(1);
  await form.evaluate(element => (element as HTMLFormElement).requestSubmit());
  expect(attempts).toBe(1);
  releaseRequest();
  await expect(page.getByText("School holiday saved.")).toBeVisible();
  await expect(dialog).toHaveCount(0);
});

test("staff leave rejection requires a comment before the pending request can be rejected", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 501, school_id: 10, username: "leave.teacher",
    employee_code: "EMP-LEAVE-01", full_name: "Leave Teacher", designation: "Science Teacher",
    mobile_number: "9876543215", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  const permissions = ["users.read", "staff.leave.read", "staff.leave.decide"];
  await signInAndOpenStaff(page, rows, undefined, permissions);
  await page.getByRole("button", { name: "Leave", exact: true }).click();
  const leaveRow = await openLeaveRequestRowMenu(page, "Leave Teacher");
  await leaveRow.getByRole("button", { name: "Reject" }).click();
  const decision = page.getByRole("dialog", { name: "Reject leave request" });
  await decision.getByRole("button", { name: "Confirm rejection" }).click();
  await expect(decision.getByRole("alert")).toHaveText("A comment is required when rejecting a request.");
  await expect(decision.getByLabel(/Decision comment/)).toHaveAttribute("aria-invalid", "true");
  await expect(decision.getByLabel(/Decision comment/)).toHaveAttribute("aria-describedby", "leave-decision-comment-error");

  await decision.getByLabel(/Decision comment/).fill("Insufficient leave information.");
  await expect(decision.getByRole("alert")).toHaveCount(0);
  await expect(decision.getByLabel(/Decision comment/)).not.toHaveAttribute("aria-invalid", "true");
  await decision.getByRole("button", { name: "Confirm rejection" }).click();
  const rejectedRow = page.getByRole("row").filter({ hasText: "Leave Teacher" });
  await expect(rejectedRow).toContainText(/rejected/i);
});

test("staff leave cancellation requires explicit confirmation", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 501, school_id: 10, username: "leave.teacher",
    employee_code: "EMP-LEAVE-01", full_name: "Leave Teacher", designation: "Science Teacher",
    mobile_number: "9876543215", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  const permissions = ["users.read", "staff.leave.read", "staff.leave.manage_requests"];
  await signInAndOpenStaff(page, rows, undefined, permissions);
  await page.getByRole("button", { name: "Leave", exact: true }).click();
  const leaveRow = await openLeaveRequestRowMenu(page, "Leave Teacher");
  await leaveRow.getByRole("button", { name: "Cancel request" }).click();
  const confirmation = page.getByRole("dialog", { name: "Cancel leave request?" });
  await expect(confirmation).toBeVisible();
  await confirmation.getByRole("button", { name: "Cancel", exact: true }).click();
  await expect(leaveRow).toBeVisible();

  await leaveRow.locator(".staff-leave-row-menu > summary").click();
  await leaveRow.getByRole("button", { name: "Cancel request" }).click();
  const secondConfirmation = page.getByRole("dialog", { name: "Cancel leave request?" });
  await secondConfirmation.getByRole("button", { name: "Cancel request", exact: true }).click();
  await expect(leaveRow).toBeVisible();
  await expect(leaveRow).toContainText(/cancelled/i);
});


test("approved staff leave cancellation requires a reason and sends only the current future cancellation", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 501, school_id: 10, username: "leave.partial-cancel",
    employee_code: "EMP-PARTIAL-01", full_name: "Partial Cancel Teacher", designation: "Teacher",
    mobile_number: "9876543215", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  const past = new Date(schoolDateValue() + "T12:00:00");
  past.setDate(past.getDate() - 2);
  const future = new Date(schoolDateValue() + "T12:00:00");
  future.setDate(future.getDate() + 3);
  const startDate = past.toISOString().slice(0, 10);
  const endDate = future.toISOString().slice(0, 10);
  let submittedReason = "";
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.leave.read", "staff.leave.manage_requests"], undefined, [{
    id: 31, staff_principal_id: 501, employee_code: "EMP-PARTIAL-01", staff_name: "Partial Cancel Teacher",
    leave_type_id: 1, leave_type_name: "Casual Leave", start_date: startDate, end_date: endDate,
    effective_end_date: endDate, duration_type: "full_day", reason: "Approved leave fixture",
    status: "approved", created_at: "2026-12-01T10:00:00.000Z",
  }]);
  await page.route("**/api/school/staff-leave/requests/31/cancel", async route => {
    submittedReason = (route.request().postDataJSON() as { reason?: string }).reason ?? "";
    await route.fulfill({ json: { message: "Approved leave cancellation saved" } });
  });

  await page.getByRole("button", { name: "Leave", exact: true }).click();
  const leaveRow = await openLeaveRequestRowMenu(page, "Partial Cancel Teacher");
  await leaveRow.getByRole("button", { name: "Cancel approved leave" }).click();
  const dialog = page.getByRole("dialog", { name: "Cancel approved leave?" });
  await expect(dialog.getByLabel("Cancellation reason")).toBeVisible();
  await dialog.getByRole("button", { name: "Confirm cancellation" }).click();
  await expect(dialog.getByRole("alert")).toContainText("A reason is required");
  await dialog.getByLabel("Cancellation reason").fill("School schedule changed");
  await dialog.getByRole("button", { name: "Confirm cancellation" }).click();
  await expect.poll(() => submittedReason).toBe("School schedule changed");
});

test("read-only holiday permission shows the calendar without edit or inactive controls", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 501, school_id: 10, username: "holiday.reader",
    employee_code: "EMP-HOL-READ", full_name: "Holiday Reader", designation: "Teacher",
    mobile_number: "9876543215", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  const permissions = ["users.read", "staff.holidays.read"];
  let holidayListURL: URL | undefined;
  page.on("request", request => {
    const url = new URL(request.url());
    if (request.method() === "GET" && url.pathname.endsWith("/school/holidays")) holidayListURL = url;
  });
  await signInAndOpenStaff(page, rows, undefined, permissions);
  await page.getByRole("button", { name: "Holidays", exact: true }).click();
  await expect(page.getByText("School Foundation Day")).toBeVisible();
  expect(holidayListURL).toBeDefined();
  expect(holidayListURL?.searchParams.get("include_inactive")).toBeNull();
  await expect(page.getByRole("button", { name: "Edit", exact: true })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Deactivate", exact: true })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Reactivate", exact: true })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Add holiday", exact: true })).toHaveCount(0);
});

test("school holiday deactivation and reactivation require explicit confirmation", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 501, school_id: 10, username: "holiday.admin",
    employee_code: "EMP-HOL-01", full_name: "Holiday Admin", designation: "School Admin",
    mobile_number: "9876543215", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  const permissions = ["users.read", "staff.holidays.read", "staff.holidays.manage"];
  await signInAndOpenStaff(page, rows, undefined, permissions);
  await page.getByRole("button", { name: "Holidays", exact: true }).click();
  await expect(page.getByText("School Foundation Day")).toBeVisible();

  await page.getByRole("button", { name: "Deactivate" }).click();
  const deactivate = page.getByRole("dialog", { name: "Deactivate school holiday?" });
  await deactivate.getByRole("button", { name: "Cancel", exact: true }).click();
  await expect(page.getByText("School Foundation Day")).toBeVisible();

  await page.getByRole("button", { name: "Deactivate" }).click();
  const confirmDeactivate = page.getByRole("dialog", { name: "Deactivate school holiday?" });
  await confirmDeactivate.getByRole("button", { name: "Deactivate holiday" }).click();
  await expect(page.getByText("Holiday deactivated.")).toBeVisible();
  await expect(page.getByText("Inactive", { exact: true })).toBeVisible();

  await page.getByRole("button", { name: "Reactivate" }).click();
  const reactivate = page.getByRole("dialog", { name: "Reactivate school holiday?" });
  await reactivate.getByRole("button", { name: "Reactivate holiday" }).click();
  await expect(page.getByText("Holiday reactivated.")).toBeVisible();
  await expect(page.getByText("Inactive", { exact: true })).toHaveCount(0);

  const holidayRow = page.locator(".staff-leave-holiday-row").filter({ hasText: "School Foundation Day" });
  await holidayRow.getByRole("button", { name: "Edit", exact: true }).click();
  const editHoliday = page.getByRole("dialog", { name: "Edit school holiday" });
  await editHoliday.getByLabel("Holiday category").click();
  await page.getByRole("option", { name: "National / Public Holiday" }).click();
  await editHoliday.getByRole("button", { name: "Save changes", exact: true }).click();
  const confirmEdit = page.getByRole("dialog", { name: "Confirm holiday changes?" });
  await confirmEdit.getByRole("button", { name: "Confirm changes", exact: true }).click();
  await expect(page.getByText("School holiday updated.")).toBeVisible();
  await expect(editHoliday).toHaveCount(0);
  await expect.poll(() => page.evaluate(() => document.body.style.overflow)).not.toBe("hidden");
});

test("school leave catalogue remains fixed while holiday management is available", async ({ page }) => {
  await signInAndOpenStaff(page, [], undefined, ["users.read", "staff.leave.read", "staff.leave.manage_types", "staff.holidays.read", "staff.holidays.manage"]);
  await page.getByRole("button", { name: "Leave", exact: true }).click();
  await expect(page.getByRole("button", { name: "Leave types", exact: true })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Holidays", exact: true })).toBeVisible();
});

test("holiday save errors clear when the holiday details are corrected", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 501, school_id: 10, username: "holiday.validation",
    employee_code: "EMP-HOL-VALID", full_name: "Holiday Validation Admin", designation: "School Admin",
    mobile_number: "9876543215", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  const permissions = ["users.read", "staff.holidays.read", "staff.holidays.manage"];
  await signInAndOpenStaff(page, rows, undefined, permissions);
  await page.route("**/api/school/holidays", async route => {
    if (route.request().method() === "POST") {
      await route.fulfill({ status: 409, json: { message: "A holiday already exists on this date." } });
      return;
    }
    await route.fallback();
  });

  await page.getByRole("button", { name: "Holidays", exact: true }).click();
  await page.getByRole("button", { name: "Add holiday", exact: true }).click();
  const dialog = page.getByRole("dialog", { name: "Add school holiday" });
  await dialog.getByRole("button", { name: "Save holiday" }).click();
  await expect(page.getByText("Select the start date.")).toBeVisible();
  await expect(page.getByText("Select an end date.")).toBeVisible();
  await expect(page.getByText("Select a holiday category.")).toBeVisible();
  await expect(page.getByText("Enter a holiday name (at least 2 characters).")).toBeVisible();
  await expect(page.getByLabel("Holiday start date")).toHaveAttribute("aria-invalid", "true");
  await expect(page.getByLabel("Holiday end date")).toHaveAttribute("aria-invalid", "true");
  await expect(page.getByLabel("Holiday category")).toHaveAttribute("aria-invalid", "true");
  await expect(page.getByLabel(/Holiday name/)).toHaveAttribute("aria-invalid", "true");

  await chooseDatePickerValue(page, "Holiday start date", schoolDateOffset(1).toISOString().slice(0, 10));
  await chooseDatePickerValue(page, "Holiday end date", schoolDateOffset(1).toISOString().slice(0, 10));
  await expect(page.getByText("Select the start date.")).toHaveCount(0);
  await expect(page.getByText("Select an end date.")).toHaveCount(0);
  await page.getByLabel("Holiday category").click();
  await page.getByRole("option", { name: "School Closure / Special Holiday" }).click();
  await expect(page.getByText("Select a holiday category.")).toHaveCount(0);
  await page.getByLabel(/Holiday name/).fill("School Event");
  await expect(page.getByText("Enter a holiday name (at least 2 characters).")).toHaveCount(0);
  await dialog.getByRole("button", { name: "Save holiday" }).click();
  const confirmHoliday = page.getByRole("dialog", { name: "Confirm new school holiday?" });
  await confirmHoliday.getByRole("button", { name: "Save holiday", exact: true }).click();
  await expect(page.getByRole("alert")).toHaveText("A holiday already exists on this date.");

  await page.getByLabel(/Holiday name/).fill("Updated School Event");
  await expect(page.getByRole("alert")).toHaveCount(0);
});

test("write-only leave permissions do not expose list views without leave-read access", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 501, school_id: 10, username: "leave.writeonly",
    employee_code: "EMP-WRITE-01", full_name: "Leave Write Only", designation: "Staff Manager",
    mobile_number: "9876543215", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  const permissions = ["users.read", "staff.leave.manage_types", "staff.leave.manage_requests", "staff.leave.decide"];
  await signInAndOpenStaff(page, rows, undefined, permissions);
  await expect(page.getByRole("button", { name: "Leave", exact: true })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Holidays", exact: true })).toHaveCount(0);
});


test("staff workload requests only the selected teacher timetable and explains unscheduled availability", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 501, school_id: 10, username: "teacher.workload",
    employee_code: "EMP-WORK-01", full_name: "Workload Teacher", designation: "Mathematics Teacher",
    mobile_number: "9876543215", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "timetable.read"]);
  await page.getByRole("button", { name: "Staff Directory", exact: true }).click();
  await page.getByRole("button", { name: "View profile for teacher.workload" }).click();
  const dialog = page.getByRole("dialog", { name: "Workload Teacher" });
  await dialog.getByRole("button", { name: "Workload & Timetable" }).click();
  await expect(dialog.getByRole("heading", { name: "Teaching workload" })).toBeVisible();
  await expect(dialog.getByText("Scheduled periods", { exact: true })).toBeVisible();
  await expect(dialog.locator(".staff-workload-summary article").first().locator("strong")).toHaveText("1");
  await expect(dialog.locator(".staff-workload-summary article").first()).toHaveAttribute("data-tone", "info");
  const workloadCards = dialog.locator(".staff-workload-summary article");
  await expect(workloadCards.first().locator("svg")).toHaveCount(0);
  expect(await workloadCards.first().evaluate(element => element.getBoundingClientRect().height)).toBeLessThanOrEqual(72);
  await expect(dialog.getByText("Busiest day")).toBeVisible();
  await expect(dialog.getByText("Weekly workload report")).toBeVisible();
  await expect(dialog.locator(".staff-workload-table tbody tr").first()).toContainText("Monday");
  await expect(dialog.locator(".staff-workload-table tfoot")).toContainText("Weekly total");
  await expect(dialog.getByText("Mathematics")).toBeVisible();
  await expect(dialog.locator(".staff-workload-table")).toBeVisible();
  await expect(dialog.getByText("Unscheduled", { exact: true }).first()).toBeVisible();
  await expect(dialog.getByText(/do not confirm teacher availability/)).toBeVisible();

  // Verify the employee workload dialog at each viewport while it is still open.
  for (const viewport of [{ width: 390, height: 844 }, { width: 768, height: 900 }, { width: 1280, height: 900 }]) {
    await page.setViewportSize(viewport);
    await expect(dialog.getByRole("heading", { name: "Teaching workload" })).toBeVisible();
    const dimensions = await page.evaluate(() => ({
      viewport: window.innerWidth,
      document: document.documentElement.scrollWidth,
    }));
    expect(dimensions.document).toBeLessThanOrEqual(dimensions.viewport);
    for (const selector of [".staff-workload-table-wrap", ".staff-workload-grid-wrap"]) {
      const wrapper = dialog.locator(selector);
      await expect(wrapper).toBeVisible();
      const overflowX = await wrapper.evaluate(element => getComputedStyle(element).overflowX);
      expect(["auto", "scroll"]).toContain(overflowX);
    }
  }

  // The school-wide report is a separate permission-gated workspace, not part
  // of the individual employee profile dialog.
  await page.keyboard.press("Escape");
  await page.getByRole("button", { name: "Workload Report", exact: true }).click();
  await expect(page.getByRole("heading", { name: "School-wide Workload Report" })).toBeVisible();
  await page.getByLabel("Search workload report staff").fill("Workload");
  await expect(page.getByText("Workload Teacher")).toBeVisible();
  await expect(page.getByRole("button", { name: "Clear filters" })).toBeVisible();
  await page.getByRole("button", { name: "Clear filters" }).click();
  await expect(page.getByLabel("Search workload report staff")).toHaveValue("");
  await expect(page.getByLabel("Filter workload report by employment status")).toHaveValue("all");
  await expect(page.getByRole("button", { name: "Clear filters" })).toHaveCount(0);
});


test("substitution history shows an unavailable status when school timezone is unresolved", async ({ page }) => {
  await signInAndOpenStaff(
    page, [], undefined, ["users.read", "staff.substitutions.read"],
    undefined, undefined, undefined, undefined, false,
  );
  const coverDate = schoolDateValue();
  await page.route("**/api/school/staff-substitutions?*", async route => {
    await route.fulfill({ json: {
      substitutions: [{
        id: 91, timetable_entry_id: 11, cover_date: coverDate,
        original_teacher_principal_id: 501, original_teacher_name: "Original Teacher",
        substitute_teacher_principal_id: 502, substitute_teacher_name: "Substitute Teacher",
        reason: "Original teacher unavailable", status: "active",
        section_name: "A", class_name: "Class 6", subject_name: "Mathematics",
        period_number: 1, period_name: "Period 1", starts_at: "09:00", ends_at: "09:45",
        room: null, created_by_principal_id: 101, created_at: "2026-12-10T08:00:00Z",
        approved_leave_request_id: null,
      }],
      pagination: { page: 1, page_size: 50, total: 1 },
    } });
  });
  await page.getByRole("button", { name: "Substitutions", exact: true }).click();
  await chooseDatePickerValue(page, "Substitution history start date", coverDate);
  await chooseDatePickerValue(page, "Substitution history end date", coverDate);
  const record = page.locator(".staff-substitution-record").filter({ hasText: "Original Teacher" });
  await expect(record).toContainText("Unavailable");
  await expect(record).not.toContainText("Active");
  await expect(record.getByRole("button", { name: "Cancel cover" })).toHaveCount(0);
  await expect(page.getByText(/active\/completed status .* unavailable/i)).toBeVisible();
});

test("staff substitution assigns a dated cover, validates the timetable weekday and retains cancellation history", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [
    {
      id: 1, principal_id: 501, school_id: 10, username: "teacher.original",
      employee_code: "EMP-ORIGINAL", full_name: "Original Teacher", designation: "Mathematics Teacher",
      mobile_number: "9876543215", employment_status: "active", profile_complete: true,
      status: "active", must_change_password: false,
    },
    {
      id: 2, principal_id: 502, school_id: 10, username: "teacher.substitute",
      employee_code: "EMP-SUBSTITUTE", full_name: "Substitute Teacher", designation: "Mathematics Teacher",
      mobile_number: "9876543216", employment_status: "active", profile_complete: true,
      status: "active", must_change_password: false,
    },
    {
      id: 3, principal_id: 503, school_id: 10, username: "teacher.replacement",
      employee_code: "EMP-REPLACEMENT", full_name: "Replacement Teacher", designation: "Mathematics Teacher",
      mobile_number: "9876543217", employment_status: "active", profile_complete: true,
      status: "active", must_change_password: false,
    },
  ];
  const permissions = ["users.read", "staff.substitutions.read", "staff.substitutions.manage", "timetable.read", "staff.leave.read", "school.audit.read"];
  await signInAndOpenStaff(page, rows, undefined, permissions);
  await page.route("**/api/school/staff-substitutions/uncovered**", async route => {
    await route.fulfill({ json: {
      uncovered_periods: [],
      pagination: { page: 1, page_size: 50, total: 0 },
    } });
  });
  let auditReads = 0;
  await page.route("**/api/school/staff/501/audit-events**", async route => {
    auditReads += 1;
    await route.fulfill({ json: { events: [] } });
  });
  const substitutionHistoryRequests: string[] = [];
  const uncoveredHistoryRequests: string[] = [];
  page.on("request", request => {
    const requestURL = new URL(request.url());
    if (request.method() === "GET" && requestURL.pathname.endsWith("/school/staff-substitutions")) substitutionHistoryRequests.push(requestURL.search);
    if (request.method() === "GET" && requestURL.pathname.endsWith("/school/staff-substitutions/uncovered")) uncoveredHistoryRequests.push(requestURL.search);
  });
  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.original" }).click();
  const originalProfile = page.getByRole("dialog", { name: "Original Teacher" });
  await originalProfile.getByRole("button", { name: "History & Activity" }).click();
  await expect(originalProfile.getByText("No audited activity is recorded for this employee yet.")).toBeVisible();
  const firstSubstitutionAuditRead = auditReads;
  await page.keyboard.press("Escape");
  const timetableYearRequests: string[] = [];
  page.on("request", request => {
    const requestURL = new URL(request.url());
    if (requestURL.pathname.endsWith("/school/timetable/current-year")) timetableYearRequests.push(requestURL.pathname);
  });
  await page.getByRole("button", { name: "Substitutions" }).click();
  await page.getByRole("button", { name: "Add substitution" }).click();
  const assignmentDialog = page.getByRole("dialog", { name: "Assign substitute" });
  await expect(assignmentDialog).toBeVisible();
  await expect(assignmentDialog.locator("form.staff-substitution-form")).toBeVisible();
  const modalSurface = await assignmentDialog.evaluate(element => getComputedStyle(element).backgroundColor);
  const reasonSurface = await assignmentDialog.getByLabel("Reason").evaluate(element => getComputedStyle(element).backgroundColor);
  expect(reasonSurface).toBe(modalSurface);
  expect(await assignmentDialog.locator(".app-modal-content").evaluate(element => element.scrollWidth <= element.clientWidth)).toBe(true);
  await expect(page.getByRole("heading", { name: "Substitute Teacher Coverage" })).toBeVisible();
  await expect.poll(() => timetableYearRequests.length).toBe(1);

  const lessonLookupRequests: string[] = [];
  page.on("request", request => {
    const requestURL = new URL(request.url());
    if (requestURL.pathname.endsWith("/school/timetable/substitution-lesson-options")) lessonLookupRequests.push(requestURL.search);
  });
  const leaveLookupRequests: string[] = [];
  page.on("request", request => {
    const requestURL = new URL(request.url());
    if (requestURL.pathname.endsWith("/school/staff-leave/requests")) leaveLookupRequests.push(requestURL.search);
  });
  const candidateLookupResponses: string[] = [];
  page.on("response", response => {
    const request = response.request();
    const responseURL = new URL(response.url());
    if (request.method() === "GET" && responseURL.pathname.endsWith("/school/staff-substitutions/eligible-candidates")) {
      candidateLookupResponses.push(responseURL.search);
    }
  });
  const lessonSearch = page.getByRole("searchbox", { name: "Search recurring timetable lessons" });
  await lessonSearch.fill("Mathematics");
  const lessonSelect = page.getByRole("button", { name: "Recurring timetable lesson" });
  await expect(lessonSelect).toBeDisabled();
  await expect(page.locator(".staff-substitution-lesson-help")).toHaveText("Searching lessons…");
  await expect.poll(() => lessonLookupRequests.filter(query => query.includes("search=Mathematics") && query.includes("page_size=50")).length).toBe(1);
  await expect.poll(() => lessonLookupRequests.filter(query => query.includes("search=Mathematics")).length).toBe(1);
  await expect(lessonSelect).toBeEnabled();

  await page.getByRole("button", { name: "Recurring timetable lesson" }).click();
  await page.getByRole("option", { name: /Monday · Class 6 A · Mathematics/ }).click();
  await expect(page.getByText("Original teacher: Original Teacher")).toBeVisible();
  // The page may legitimately perform an initial unfiltered lesson read as
  // well as the debounced search. Freeze the settled selection baseline and
  // assert mutations do not trigger another lesson lookup.
  let lessonLookupRequestsAfterSelection = lessonLookupRequests.length;

  const [year, month, day] = schoolDateValue().split("-").map(Number);
  const today = new Date(year, month - 1, day, 12);
  const daysUntil = (weekday: number) => {
    const delta = (weekday - today.getDay() + 7) % 7;
    return delta === 0 ? 7 : delta;
  };
  const nextTuesday = new Date(today);
  nextTuesday.setDate(today.getDate() + daysUntil(2));
  const nextMonday = new Date(today);
  nextMonday.setDate(today.getDate() + daysUntil(1));
  const nextMondayValue = [nextMonday.getFullYear(), String(nextMonday.getMonth() + 1).padStart(2, "0"), String(nextMonday.getDate()).padStart(2, "0")].join("-");
  const coverDate = nextMondayValue;
  await page.keyboard.press("Escape");
  await expect(page.getByRole("dialog", { name: "Assign substitute" })).toHaveCount(0);
  await chooseDatePickerValue(page, "Substitution history start date", schoolDateValue());
  await chooseDatePickerValue(page, "Substitution history end date", nextMondayValue);
  await expect.poll(() => substitutionHistoryRequests.some(query => query.includes("from_date="+schoolDateValue()) && query.includes("to_date="+nextMondayValue))).toBe(true);
  await expect.poll(() => uncoveredHistoryRequests.some(query => query.includes("from_date="+schoolDateValue()) && query.includes("to_date="+nextMondayValue))).toBe(true);
  let expectedHistoryReads = substitutionHistoryRequests.length;
  let expectedUncoveredReads = uncoveredHistoryRequests.length;
  await page.getByRole("button", { name: "Add substitution" }).click();
  const reopenedAssignmentDialog = page.getByRole("dialog", { name: "Assign substitute" });
  await expect(reopenedAssignmentDialog).toBeVisible();
  await reopenedAssignmentDialog.getByRole("button", { name: "Recurring timetable lesson" }).click();
  await page.getByRole("option", { name: /Monday · Class 6 A · Mathematics/ }).click();
  await expect(page.getByText("Original teacher: Original Teacher")).toBeVisible();
  lessonLookupRequestsAfterSelection = lessonLookupRequests.length;
  await page.getByLabel("Substitution cover date").click();
  const dateDialog = page.getByRole("dialog", { name: "Choose substitution cover date" });
  if (nextTuesday.getMonth() !== today.getMonth() || nextTuesday.getFullYear() !== today.getFullYear()) {
    await dateDialog.getByRole("button", { name: "Next month" }).click();
  }
  await dateDialog.getByRole("button", { name: schoolDateLabel(nextTuesday) }).click();
  await page.getByLabel("Reason").fill("Original teacher unavailable");
  await page.getByRole("button", { name: "Assign substitute" }).click();
  await expect(page.getByText("This date is not a Monday; choose a matching date.")).toBeVisible();
  expect(leaveLookupRequests).toEqual([]);
  expect(candidateLookupResponses).toEqual([]);

  await page.getByLabel("Substitution cover date").click();
  const mondayDialog = page.getByRole("dialog", { name: "Choose substitution cover date" });
  if (nextMonday.getMonth() !== nextTuesday.getMonth() || nextMonday.getFullYear() !== nextTuesday.getFullYear()) {
    await mondayDialog.getByRole("button", { name: "Previous month" }).click();
  }
  await mondayDialog.getByRole("button", { name: schoolDateLabel(nextMonday) }).click();
  await expect(page.getByText("This date is not a Monday; choose a matching date.")).toHaveCount(0);
  await expect.poll(() => leaveLookupRequests.length).toBe(1);
  await expect.poll(() => candidateLookupResponses.length).toBe(1);
  expect(candidateLookupResponses[0]).toContain("timetable_entry_id=81");
  expect(candidateLookupResponses[0]).toContain("cover_date="+nextMondayValue);
  expect(leaveLookupRequests[0]).toContain("staff_principal_id=501");
  expect(leaveLookupRequests[0]).toContain("page=1");
  expect(leaveLookupRequests[0]).toContain("page_size=50");
  expect(leaveLookupRequests[0]).toContain("from_date="+coverDate);
  expect(leaveLookupRequests[0]).toContain("to_date="+coverDate);
  await page.getByRole("button", { name: "Substitute staff member" }).click();
  await page.getByRole("option", { name: /Substitute Teacher/ }).click();
  await page.getByRole("button", { name: "Assign substitute" }).click();

  const record = page.locator(".staff-substitution-record");
  await expect(record).toContainText("Class 6");
  await expect(record).toContainText("Original Teacher");
  await expect(record).toContainText("Substitute Teacher");
  await expect(record).toContainText("Scheduled");
  await expect.poll(() => candidateLookupResponses.length).toBe(1);
  expectedHistoryReads += 1;
  expectedUncoveredReads += 1;
  await expect.poll(() => substitutionHistoryRequests.length).toBe(expectedHistoryReads);
  await expect.poll(() => uncoveredHistoryRequests.length).toBe(expectedUncoveredReads);
  await expect.poll(() => lessonLookupRequests.length).toBe(lessonLookupRequestsAfterSelection);
  await expect.poll(() => timetableYearRequests.length).toBe(1);
  const lessonLookupRequestsBeforeReplacement=lessonLookupRequests.length;
  await record.getByRole("button", { name: "Replace cover" }).click();
  await expect.poll(() => lessonLookupRequests.length).toBe(lessonLookupRequestsBeforeReplacement+1);
  expect(lessonLookupRequests.at(-1)).toContain("entry_id=81");
  expect(lessonLookupRequests.at(-1)).toContain("search=");
  await expect(page.getByRole("button", { name: "Substitute staff member" })).toBeEnabled();
  await page.getByRole("button", { name: "Substitute staff member" }).click();
  await page.getByRole("option", { name: /Replacement Teacher/ }).click();
  await page.getByRole("button", { name: "Replace substitute" }).click();
  const replacementConfirmation = page.getByRole("dialog", { name: "Confirm substitute replacement?" });
  await expect(replacementConfirmation).toContainText("Substitute Teacher");
  await expect(replacementConfirmation).toContainText("Replacement Teacher");
  await expect(replacementConfirmation).toContainText("Original Teacher");
  await replacementConfirmation.getByRole("button", { name: "Replace substitute" }).click();
  await expect(page.locator(".staff-substitution-record").filter({ hasText: "Replacement Teacher" })).toContainText("Scheduled");
  await expect.poll(() => candidateLookupResponses.length).toBe(2);
  expectedHistoryReads += 1;
  expectedUncoveredReads += 1;
  await expect.poll(() => substitutionHistoryRequests.length).toBe(expectedHistoryReads);
  await expect.poll(() => uncoveredHistoryRequests.length).toBe(expectedUncoveredReads);
  await expect.poll(() => lessonLookupRequests.length).toBe(lessonLookupRequestsBeforeReplacement+1);
  await expect.poll(() => timetableYearRequests.length).toBe(1);
  const originalCoverRecord = page.locator(".staff-substitution-record").filter({ hasText: "Substitute Teacher" });
  await expect(originalCoverRecord).toContainText("Cancelled");
  await expect(originalCoverRecord.getByRole("button", { name: "Replace cover" })).toHaveCount(0);
  const replacementRecord = page.locator(".staff-substitution-record").filter({ hasText: "Replacement Teacher" });
  await replacementRecord.getByRole("button", { name: "Cancel cover" }).click();
  await page.getByRole("button", { name: "Cancel cover" }).last().click();
  await expect(replacementRecord).toContainText("Cancelled");
  await expect(replacementRecord.getByRole("button", { name: "Cancel cover" })).toHaveCount(0);
  await expect.poll(() => candidateLookupResponses.length).toBe(2);
  expectedHistoryReads += 1;
  expectedUncoveredReads += 1;
  await expect.poll(() => substitutionHistoryRequests.length).toBe(expectedHistoryReads);
  await expect.poll(() => uncoveredHistoryRequests.length).toBe(expectedUncoveredReads);
  await expect.poll(() => lessonLookupRequests.length).toBe(lessonLookupRequestsBeforeReplacement+1);
  await expect.poll(() => timetableYearRequests.length).toBe(1);

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.original" }).click();
  const refreshedOriginalProfile = page.getByRole("dialog", { name: "Original Teacher" });
  await refreshedOriginalProfile.getByRole("button", { name: "History & Activity" }).click();
  await expect.poll(() => auditReads).toBeGreaterThan(firstSubstitutionAuditRead);
});



test("staff substitution does not offer a partially cancelled leave request on a released cover date", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [
    { id: 1, principal_id: 501, school_id: 10, username: "teacher.original", employee_code: "EMP-ORIGINAL", full_name: "Original Teacher", designation: "Mathematics Teacher", mobile_number: "9876543215", employment_status: "active", profile_complete: true, status: "active", must_change_password: false },
    { id: 2, principal_id: 502, school_id: 10, username: "teacher.substitute", employee_code: "EMP-SUBSTITUTE", full_name: "Substitute Teacher", designation: "Mathematics Teacher", mobile_number: "9876543216", employment_status: "active", profile_complete: true, status: "active", must_change_password: false },
  ];
  const permissions = ["users.read", "staff.substitutions.read", "staff.substitutions.manage", "timetable.read", "staff.leave.read"];
  await signInAndOpenStaff(page, rows, undefined, permissions);

  let leaveReads = 0;
  await page.route("**/api/school/staff-leave/requests**", async route => {
    leaveReads += 1;
    const url = new URL(route.request().url());
    const coverDate = url.searchParams.get("from_date") ?? "";
    const [year, month, day] = coverDate.split("-").map(Number);
    const formatDate = (value: Date) => [value.getUTCFullYear(), String(value.getUTCMonth() + 1).padStart(2, "0"), String(value.getUTCDate()).padStart(2, "0")].join("-");
    const releasedDate = new Date(Date.UTC(year, month - 1, day - 1));
    const requestStartDate = new Date(Date.UTC(year, month - 1, day - 14));
    const requestEndDate = new Date(Date.UTC(year, month - 1, day + 14));
    const effectiveEndDate = formatDate(releasedDate);
    await route.fulfill({ json: {
      data: [{
        id: 901, staff_principal_id: 501, leave_type_id: 1, leave_type_name: "Casual Leave",
        start_date: formatDate(requestStartDate), end_date: formatDate(requestEndDate), effective_end_date: effectiveEndDate,
        duration_type: "full_day", reason: "Partially cancelled leave", status: "approved",
        created_at: "2026-12-01T00:00:00Z",
      }],
      pagination: { page: 1, page_size: 100, total: 1 },
    } });
  });

  await page.getByRole("button", { name: "Substitutions" }).click();
  await page.getByRole("button", { name: "Add substitution" }).click();
  await page.getByRole("button", { name: "Recurring timetable lesson" }).click();
  await page.getByRole("option", { name: /Monday · Class 6 A · Mathematics/ }).click();

  const [year, month, day] = schoolDateValue().split("-").map(Number);
  const today = new Date(year, month - 1, day, 12);
  const delta = (1 - today.getDay() + 7) % 7 || 7;
  const nextMonday = new Date(today);
  nextMonday.setDate(today.getDate() + delta);
  const nextMondayValue = [nextMonday.getFullYear(), String(nextMonday.getMonth() + 1).padStart(2, "0"), String(nextMonday.getDate()).padStart(2, "0")].join("-");
  await chooseDatePickerValue(page, "Substitution cover date", nextMondayValue);
  await expect.poll(() => leaveReads).toBeGreaterThan(0);

  await page.getByRole("button", { name: "Approved full-day leave reference" }).click();
  await expect(page.getByRole("option", { name: "No linked leave request" })).toBeVisible();
  await expect(page.getByRole("option", { name: /#901 · Casual Leave/ })).toHaveCount(0);
});


test("staff substitution aborts obsolete candidate requests when the cover date changes", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [
    { id: 1, principal_id: 501, school_id: 10, username: "teacher.original", employee_code: "EMP-ORIGINAL", full_name: "Original Teacher", designation: "Mathematics Teacher", mobile_number: "9876543215", employment_status: "active", profile_complete: true, status: "active", must_change_password: false },
    { id: 2, principal_id: 502, school_id: 10, username: "teacher.stale", employee_code: "EMP-STALE", full_name: "Stale Candidate", designation: "Mathematics Teacher", mobile_number: "9876543216", employment_status: "active", profile_complete: true, status: "active", must_change_password: false },
    { id: 3, principal_id: 503, school_id: 10, username: "teacher.current", employee_code: "EMP-CURRENT", full_name: "Current Candidate", designation: "Mathematics Teacher", mobile_number: "9876543217", employment_status: "active", profile_complete: true, status: "active", must_change_password: false },
  ];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.substitutions.read", "staff.substitutions.manage", "timetable.read"]);

  let releaseFirstResponse: (() => void) | undefined;
  const firstResponseGate = new Promise<void>(resolve => { releaseFirstResponse = resolve; });
  const candidateQueries: string[] = [];
  const abortedCandidateRequests: Array<{ url: string; failure: { errorText: string } | null }> = [];
  page.on("requestfailed", request => {
    const url = new URL(request.url());
    if (url.pathname.endsWith("/staff-substitutions/eligible-candidates")) {
      abortedCandidateRequests.push({ url: request.url(), failure: request.failure() });
    }
  });
  await page.route("**/api/school/staff-substitutions/eligible-candidates**", async route => {
    const url = new URL(route.request().url());
    candidateQueries.push(url.search);
    if (candidateQueries.length === 1) {
      await firstResponseGate;
      try {
        await route.fulfill({ json: { candidates: [{
          principal_id: 502, full_name: "Stale Candidate", designation: "Mathematics Teacher",
          daily_cover_count: 0, weekly_cover_count: 0,
        }] } });
      } catch {
        // The browser should have aborted this request after the query key changed.
      }
      return;
    }
    await route.fulfill({ json: { candidates: [{
      principal_id: 503, full_name: "Current Candidate", designation: "Mathematics Teacher",
      daily_cover_count: 0, weekly_cover_count: 0,
    }] } });
  });

  await page.getByRole("button", { name: "Substitutions", exact: true }).click();
  await page.getByRole("button", { name: "Add substitution" }).click();
  await page.getByRole("button", { name: "Recurring timetable lesson" }).click();
  await page.getByRole("option", { name: /Monday · Class 6 A · Mathematics/ }).click();
  await chooseDatePickerValue(page, "Substitution cover date", "2027-01-04");
  await expect.poll(() => candidateQueries.length).toBe(1);
  expect(candidateQueries[0]).toContain("cover_date=2027-01-04");

  await chooseDatePickerValue(page, "Substitution cover date", "2027-01-11");
  await expect.poll(() => candidateQueries.length).toBe(2);
  expect(candidateQueries[1]).toContain("cover_date=2027-01-11");
  releaseFirstResponse?.();

  await expect.poll(() => abortedCandidateRequests.length).toBe(1);
  expect(abortedCandidateRequests[0].url).toContain("cover_date=2027-01-04");
  expect(abortedCandidateRequests[0].failure?.errorText).toContain("ERR_ABORTED");

  await page.getByRole("button", { name: "Substitute staff member" }).click();
  await expect(page.getByRole("option", { name: /Current Candidate/ })).toBeVisible();
  await expect(page.getByRole("option", { name: /Stale Candidate/ })).toHaveCount(0);
});

test("staff substitution replacement clears a stale candidate after an availability race", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [
    { id: 1, principal_id: 501, school_id: 10, username: "teacher.original", employee_code: "EMP-ORIGINAL", full_name: "Original Teacher", designation: "Mathematics Teacher", mobile_number: "9876543215", employment_status: "active", profile_complete: true, status: "active", must_change_password: false },
    { id: 2, principal_id: 502, school_id: 10, username: "teacher.substitute", employee_code: "EMP-SUBSTITUTE", full_name: "Substitute Teacher", designation: "Mathematics Teacher", mobile_number: "9876543216", employment_status: "active", profile_complete: true, status: "active", must_change_password: false },
    { id: 3, principal_id: 503, school_id: 10, username: "teacher.replacement", employee_code: "EMP-REPLACEMENT", full_name: "Replacement Teacher", designation: "Mathematics Teacher", mobile_number: "9876543217", employment_status: "active", profile_complete: true, status: "active", must_change_password: false },
  ];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.substitutions.read", "staff.substitutions.manage", "timetable.read"]);
  const today = schoolDateOffset(0);
  const daysUntilMonday = (1 - today.getDay() + 7) % 7 || 7;
  const coverDate = schoolDateISO(schoolDateOffset(daysUntilMonday));
  const originalCover = {
    id: 91, timetable_entry_id: 81, cover_date: coverDate,
    original_teacher_principal_id: 501, original_teacher_name: "Original Teacher",
    substitute_teacher_principal_id: 502, substitute_teacher_name: "Substitute Teacher",
    approved_leave_request_id: null, reason: "Original teacher unavailable", status: "active",
    section_name: "A", class_name: "Class 6", subject_name: "Mathematics",
    period_number: 2, period_name: "Period 2", starts_at: "09:40", ends_at: "10:20",
    room: "Room 12", created_by_principal_id: 101, created_at: "2026-12-10T08:00:00.000Z",
  };
  await page.route("**/api/school/staff-substitutions?*", async route => {
    const url = new URL(route.request().url());
    const pageNumber = Number(url.searchParams.get("page") ?? 1);
    const pageSize = Number(url.searchParams.get("page_size") ?? 50);
    await route.fulfill({ json: {
      substitutions: pageNumber === 1 ? [originalCover] : [],
      pagination: { page: pageNumber, page_size: pageSize, total: 1 },
    } });
  });

  let availabilityChanged = false;
  let candidateReads = 0;
  const candidateQueries: string[] = [];
  await page.route("**/api/school/staff-substitutions/eligible-candidates**", async route => {
    candidateReads += 1;
    const url = new URL(route.request().url());
    candidateQueries.push(url.search);
    await route.fulfill({ json: { candidates: availabilityChanged ? [] : [{
      principal_id: 503, full_name: "Replacement Teacher", designation: "Mathematics Teacher",
      daily_cover_count: 0, weekly_cover_count: 0,
    }] } });
  });
  let replacementWrites = 0;
  await page.route("**/api/school/staff-substitutions/91/replace", async route => {
    replacementWrites += 1;
    availabilityChanged = true;
    await route.fulfill({ status: 409, json: {
      status: "error", code: "staff_substitution_conflict",
      message: "The substitute is unavailable because of an existing class, approved leave, or another active coverage assignment in this period.",
    } });
  });

  await page.getByRole("button", { name: "Substitutions", exact: true }).click();
  await chooseDatePickerValue(page, "Substitution history start date", coverDate);
  await chooseDatePickerValue(page, "Substitution history end date", coverDate);
  const originalRecord = page.locator(".staff-substitution-record").filter({ hasText: "Substitute Teacher" });
  await expect(originalRecord).toContainText("Scheduled");
  await originalRecord.getByRole("button", { name: "Replace cover" }).click();
  await expect.poll(() => candidateReads).toBe(1);
  expect(candidateQueries[0]).toContain("timetable_entry_id=81");
  expect(candidateQueries[0]).toContain("exclude_substitution_id=91");
  expect(candidateQueries[0]).toContain("cover_date=" + coverDate);

  await page.getByRole("button", { name: "Substitute staff member" }).click();
  await page.getByRole("option", { name: /Replacement Teacher/ }).click();
  await page.getByRole("button", { name: "Replace substitute" }).click();
  const confirmation = page.getByRole("dialog", { name: "Confirm substitute replacement?" });
  await expect(confirmation).toContainText("Substitute Teacher");
  await expect(confirmation).toContainText("Replacement Teacher");
  await confirmation.getByRole("button", { name: "Replace substitute" }).click();

  await expect(page.getByText(/The substitute is unavailable because of an existing class/i)).toBeVisible();
  await expect(page.getByText("Availability changed. Select an updated eligible substitute.")).toBeVisible();
  await expect.poll(() => candidateReads).toBe(2);
  expect(candidateQueries[1]).toContain("exclude_substitution_id=91");
  expect(replacementWrites).toBe(1);
  await expect(originalRecord).toContainText("Scheduled");
  await expect(originalRecord).toContainText("Substitute Teacher");
  await expect(originalRecord).not.toContainText("Replacement Teacher");
  await expect(page.locator(".staff-substitution-record")).toHaveCount(1);
  await expect(page.getByRole("dialog", { name: "Confirm substitute replacement?" })).toHaveCount(0);
});

test("staff substitution clears a stale candidate after the server rejects an availability race", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [
    { id: 1, principal_id: 501, school_id: 10, username: "teacher.original", employee_code: "EMP-ORIGINAL", full_name: "Original Teacher", designation: "Mathematics Teacher", mobile_number: "9876543215", employment_status: "active", profile_complete: true, status: "active", must_change_password: false },
    { id: 2, principal_id: 502, school_id: 10, username: "teacher.substitute", employee_code: "EMP-SUBSTITUTE", full_name: "Substitute Teacher", designation: "Mathematics Teacher", mobile_number: "9876543216", employment_status: "active", profile_complete: true, status: "active", must_change_password: false },
    { id: 3, principal_id: 503, school_id: 10, username: "teacher.refreshed", employee_code: "EMP-REFRESHED", full_name: "Refreshed Substitute", designation: "Mathematics Teacher", mobile_number: "9876543217", employment_status: "active", profile_complete: true, status: "active", must_change_password: false },
  ];
  const permissions = ["users.read", "staff.substitutions.read", "staff.substitutions.manage", "timetable.read"];
  await signInAndOpenStaff(page, rows, undefined, permissions);
  let availabilityChanged = false;
  let candidateReads = 0;
  await page.route("**/api/school/staff-substitutions/eligible-candidates**", async route => {
    candidateReads += 1;
    const candidates = availabilityChanged ? [{
      principal_id: 503, full_name: "Refreshed Substitute", designation: "Mathematics Teacher",
      daily_cover_count: 0, weekly_cover_count: 0,
    }] : [{
      principal_id: 502, full_name: "Substitute Teacher", designation: "Mathematics Teacher",
      daily_cover_count: 0, weekly_cover_count: 0,
    }];
    await route.fulfill({ json: { candidates } });
  });
  await page.route("**/api/school/staff-substitutions", async route => {
    availabilityChanged = true;
    await route.fulfill({ status: 409, json: {
      status: "error", code: "staff_substitution_conflict",
      message: "The substitute is unavailable because of an existing class, approved leave, or another active coverage assignment in this period.",
    } });
  });
  await page.route("**/api/school/staff-substitutions?*", async route => {
    const url = new URL(route.request().url());
    const pageNumber = Number(url.searchParams.get("page") ?? 1);
    const pageSize = Number(url.searchParams.get("page_size") ?? 50);
    await route.fulfill({ json: { substitutions: [], pagination: { page: pageNumber, page_size: pageSize, total: 0 } } });
  });

  await page.getByRole("button", { name: "Substitutions" }).click();
  await page.getByRole("button", { name: "Add substitution" }).click();
  await page.getByRole("button", { name: "Recurring timetable lesson" }).click();
  await page.getByRole("option", { name: /Monday · Class 6 A · Mathematics/ }).click();
  const [year, month, day] = schoolDateValue().split("-").map(Number);
  const monday = new Date(year, month - 1, day, 12);
  const delta = (1 - monday.getDay() + 7) % 7 || 7;
  monday.setDate(monday.getDate() + delta);
  await page.getByLabel("Substitution cover date").click();
  const calendar = page.getByRole("dialog", { name: "Choose substitution cover date" });
  if (monday.getMonth() !== month - 1 || monday.getFullYear() !== year) await calendar.getByRole("button", { name: "Next month" }).click();
  await calendar.getByRole("button", { name: schoolDateLabel(monday) }).click();
  await page.getByLabel("Reason").fill("Original teacher unavailable");
  await page.getByRole("button", { name: "Substitute staff member" }).click();
  await page.getByRole("option", { name: /Substitute Teacher/ }).click();
  await expect.poll(() => candidateReads).toBeGreaterThan(0);
  await page.getByRole("button", { name: "Assign substitute" }).click();

  await expect(page.getByText(/selected teacher is no longer available; choose from the refreshed list/i)).toBeVisible();
  await expect(page.getByText("Availability changed. Select an updated eligible substitute.")).toBeVisible();
  await expect.poll(() => candidateReads).toBeGreaterThan(1);
  await expect(page.getByRole("button", { name: "Substitute staff member" })).toBeEnabled();
  await page.getByRole("button", { name: "Substitute staff member" }).click();
  await expect(page.getByRole("option", { name: /Refreshed Substitute/ })).toBeVisible();
  await expect(page.getByRole("option", { name: /Substitute Teacher/ })).toHaveCount(0);
  await expect(page.locator(".staff-substitution-record")).toHaveCount(0);
});

test("substitution history clamps to the last valid page when the server-side total shrinks", async ({ page }) => {
  const rows=Array.from({length:51},(_,index)=>({
    id:index+1,timetable_entry_id:700+index,cover_date:"2026-11-16",
    original_teacher_principal_id:501,original_teacher_name:"Original Teacher",
    substitute_teacher_principal_id:502,substitute_teacher_name:"Substitute Teacher",
    approved_leave_request_id:null,reason:"Coverage record "+(index+1),status:"cancelled",
    section_name:"A",class_name:"Class 6",subject_name:"Mathematics",
    period_number:2,period_name:"Period 2",starts_at:"09:40",ends_at:"10:20",
    room:"Room 12",created_by_principal_id:101,created_at:"2026-11-15T10:00:00.000Z",
  }));
  let total=51;
  await signInAndOpenStaff(page,[],undefined,["users.read","staff.substitutions.read"]);
  await page.route("**/api/school/staff-substitutions?*",async route=>{
    const url=new URL(route.request().url());
    const pageNumber=Number(url.searchParams.get("page")??1);
    const pageSize=Number(url.searchParams.get("page_size")??50);
    await route.fulfill({json:{
      substitutions:rows.slice((pageNumber-1)*pageSize,Math.min(pageNumber*pageSize,total)),
      pagination:{page:pageNumber,page_size:pageSize,total},
    }});
  });
  await page.getByRole("button",{name:"Substitutions",exact:true}).click();
  await expect(page.getByText("Showing 1–50 of 51")).toBeVisible();
  await page.getByRole("button",{name:"Next"}).click();
  await expect(page.getByText("Showing 51–51 of 51")).toBeVisible();
  await expect(page.getByText("Coverage record 51")).toBeVisible();
  total=50;
  await page.locator(".staff-substitution-list-heading").getByRole("button",{name:"Refresh",exact:true}).click();
  await expect(page.getByText("Showing 1–50 of 50")).toBeVisible();
  await expect(page.getByText("Coverage record 50")).toBeVisible();
  await expect(page.getByText("Coverage record 51")).toHaveCount(0);
  await expect(page.getByRole("button",{name:"Previous"})).toBeDisabled();
  await expect(page.getByRole("button",{name:"Next"})).toBeDisabled();
});

test("substitution list staff filter can be reset without changing the default date window", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [
    { id: 1, principal_id: 501, school_id: 10, username: "teacher.original", employee_code: "EMP-ORIGINAL", full_name: "Original Teacher", designation: "Mathematics Teacher", employment_status: "active", profile_complete: true, status: "active", must_change_password: false },
    { id: 2, principal_id: 502, school_id: 10, username: "teacher.substitute", employee_code: "EMP-SUBSTITUTE", full_name: "Substitute Teacher", designation: "Mathematics Teacher", employment_status: "active", profile_complete: true, status: "active", must_change_password: false },
  ];
  const requests: string[] = [];
  page.on("request", request => {
    const url = new URL(request.url());
    if (url.pathname.endsWith("/school/staff-substitutions") && request.method() === "GET") requests.push(url.search);
  });
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.substitutions.read"]);
  await page.getByRole("button", { name: "Substitutions" }).click();
  await page.getByRole("combobox", { name: "Search staff for substitution filter" }).fill("Original Teacher");
  await expect.poll(() => requests.some(query => query.includes("staff_principal_id=501"))).toBe(true);
  await page.getByRole("button", { name: "Clear filters" }).click();
  await expect(page.getByRole("button", { name: "Clear filters" })).toHaveCount(0);
  await expect.poll(() => requests.some(query => !query.includes("staff_principal_id"))).toBe(true);
});

test("substitution filters persist across tab switches without background history requests", async ({ page }) => {
  const staffRows: Array<Record<string, unknown>> = [
    { id: 1, principal_id: 501, school_id: 10, username: "teacher.original", employee_code: "EMP-ORIGINAL", full_name: "Original Teacher", designation: "Mathematics Teacher", employment_status: "active", profile_complete: true, status: "active", must_change_password: false },
    { id: 2, principal_id: 502, school_id: 10, username: "teacher.substitute", employee_code: "EMP-SUBSTITUTE", full_name: "Substitute Teacher", designation: "Mathematics Teacher", employment_status: "active", profile_complete: true, status: "active", must_change_password: false },
  ];
  const historyRequests: string[] = [];
  const substitutionRows = Array.from({ length: 51 }, (_, index) => ({
    id: index + 1, timetable_entry_id: 700 + index, cover_date: "2026-12-03",
    original_teacher_principal_id: 501, original_teacher_name: "Original Teacher",
    substitute_teacher_principal_id: 502, substitute_teacher_name: "Substitute Teacher",
    approved_leave_request_id: null, reason: "Substitution tab fixture " + (index + 1),
    status: "cancelled", section_name: "A", class_name: "Class 6", subject_name: "Mathematics",
    period_number: 2, period_name: "Period 2", starts_at: "09:40", ends_at: "10:20", room: "Room 12",
    created_by_principal_id: 101, created_at: "2026-11-15T10:00:00.000Z",
  }));
  await signInAndOpenStaff(page, staffRows, undefined, ["users.read", "staff.substitutions.read"]);
  await page.route("**/api/school/staff-substitutions?*", async route => {
    if (route.request().method() !== "GET") return route.fallback();
    const url = new URL(route.request().url());
    historyRequests.push(url.search);
    const pageNumber = Number(url.searchParams.get("page") ?? 1);
    const pageSize = Number(url.searchParams.get("page_size") ?? 50);
    const matching = url.searchParams.get("staff_principal_id") === "501" ? substitutionRows : [];
    await route.fulfill({ json: {
      substitutions: matching.slice((pageNumber - 1) * pageSize, pageNumber * pageSize),
      pagination: { page: pageNumber, page_size: pageSize, total: matching.length },
    } });
  });

  await page.getByRole("button", { name: "Substitutions", exact: true }).click();
  await expect.poll(() => historyRequests.length).toBe(1);
  await page.getByRole("combobox", { name: "Search staff for substitution filter" }).fill("Original Teacher");
  await expect.poll(() => historyRequests.length).toBe(2);
  expect(historyRequests[1]).toContain("staff_principal_id=501");

  await chooseDatePickerValue(page, "Substitution history start date", "2026-12-03");
  await expect.poll(() => historyRequests.length).toBe(3);
  expect(historyRequests[2]).toContain("from_date=2026-12-03");
  expect(historyRequests[2]).toContain("staff_principal_id=501");

  const pagination = page.locator('[aria-label="Substitution history pagination"]');
  await expect(pagination.getByText("Showing 1–50 of 51")).toBeVisible();
  await pagination.getByRole("button", { name: "Next" }).click();
  await expect(pagination.getByText("Showing 51–51 of 51")).toBeVisible();
  await expect(page.getByText("Substitution tab fixture 51")).toBeVisible();
  await expect.poll(() => historyRequests.length).toBe(4);

  await page.getByRole("button", { name: "Overview", exact: true }).click();
  await expect(page.getByRole("heading", { name: "People at a glance" })).toBeVisible();
  await expect.poll(() => historyRequests.length).toBe(4);

  await page.getByRole("button", { name: "Substitutions", exact: true }).click();
  await expect(page.getByRole("combobox", { name: "Search staff for substitution filter" })).toBeVisible();
  await expect(pagination.getByText("Showing 51–51 of 51")).toBeVisible();
  await expect(page.getByText("Substitution tab fixture 51")).toBeVisible();
  await expect.poll(() => historyRequests.length).toBe(4);
  expect(historyRequests[2]).toContain("staff_principal_id=501");
  expect(historyRequests[2]).toContain("from_date=2026-12-03");
});

test("completed substitute coverage remains visible without a cancellation action", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [
    {
      id: 1, principal_id: 501, school_id: 10, username: "teacher.original",
      employee_code: "EMP-ORIGINAL", full_name: "Original Teacher", designation: "Mathematics Teacher",
      mobile_number: "9876543215", employment_status: "active", profile_complete: true,
      status: "active", must_change_password: false,
    },
    {
      id: 2, principal_id: 502, school_id: 10, username: "teacher.substitute",
      employee_code: "EMP-SUBSTITUTE", full_name: "Substitute Teacher", designation: "Mathematics Teacher",
      mobile_number: "9876543216", employment_status: "active", profile_complete: true,
      status: "active", must_change_password: false,
    },
  ];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.substitutions.read", "staff.substitutions.manage"]);
  await page.route("**/api/school/staff-substitutions*", async route => {
    if (route.request().method() !== "GET") {
      await route.fallback();
      return;
    }
    await route.fulfill({
      json: {
        substitutions: [{
          id: 77, timetable_entry_id: 700, cover_date: "2026-11-16",
          original_teacher_principal_id: 501, original_teacher_name: "Original Teacher",
          substitute_teacher_principal_id: 502, substitute_teacher_name: "Substitute Teacher",
          reason: "Completed cover", status: "active", section_name: "A", class_name: "Class 6",
          subject_name: "Mathematics", period_number: 2, period_name: "Period 2",
          starts_at: "09:40", ends_at: "10:20", room: "Room 12",
          created_by_principal_id: 101, created_at: "2026-11-15T10:00:00.000Z",
        }],
      },
    });
  });
  await page.getByRole("button", { name: "Substitutions" }).click();
  const record = page.locator(".staff-substitution-record");
  await expect(record).toContainText("Completed");
  await expect(record).toContainText("Original Teacher");
  await expect(record).toContainText("Substitute Teacher");
  await expect(record.getByRole("button", { name: "Cancel cover" })).toHaveCount(0);
});


test("school-wide workload report shows scheduled periods without inferring availability", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [
    {
      id: 1, principal_id: 501, school_id: 10, username: "teacher.original",
      employee_code: "EMP-ORIGINAL", full_name: "Original Teacher", designation: "Mathematics Teacher",
      mobile_number: "9876543215", employment_status: "active", profile_complete: true,
      status: "active", must_change_password: false,
    },
    {
      id: 2, principal_id: 502, school_id: 10, username: "teacher.inactive",
      employee_code: "EMP-INACTIVE", full_name: "Inactive Teacher", designation: "Science Teacher",
      mobile_number: "9876543217", staff_type: "teaching", employment_status: "inactive", profile_complete: true,
      status: "disabled", must_change_password: false,
    },
    {
      id: 3, principal_id: 503, school_id: 10, username: "staff.non-teaching",
      employee_code: "EMP-NONTEACH", full_name: "Non-teaching Staff", designation: "Office Assistant",
      mobile_number: "9876543218", staff_type: "non_teaching", employment_status: "active", profile_complete: true,
      status: "active", must_change_password: false,
    },
    {
      id: 4, principal_id: 504, school_id: 10, username: "staff.unclassified",
      employee_code: "EMP-UNCLASSIFIED", full_name: "Unclassified Employee", designation: "Legacy Staff",
      mobile_number: "9876543219", employment_status: "inactive", profile_complete: true,
      status: "disabled", must_change_password: false,
    },
  ];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "timetable.read"]);
  await page.getByRole("button", { name: "Workload Report", exact: true }).click();
  await expect(page.getByRole("heading", { name: "School-wide Workload Report" })).toBeVisible();
  await expect(page.locator(".staff-workload-report-summary article").first()).toHaveAttribute("data-tone", "info");
  const row = page.locator(".staff-workload-report-row").filter({ hasText: "Original Teacher" });
  await expect(row).toContainText("6");
  await expect(row).toContainText("Monday (4)");
  await row.locator("summary").click();
  await expect(row).toContainText("Sections");
  await expect(row).toContainText("Subjects");
  await expect(row).toContainText("Wednesday");
  await expect(page.getByText(/does not infer working days, free-period availability or workload limits/)).toBeVisible();
  await expect(page.getByText("Inactive Teacher")).toBeVisible();
  await expect(page.getByText("Non-teaching Staff")).toBeVisible();
  await expect(page.getByText("Unclassified Employee")).toBeVisible();
  await expect(page.getByText("Staff profiles").locator("..")).toContainText("4");

  await page.getByLabel("Filter workload report by employment status").selectOption("active");
  const exportButton = page.getByRole("button", { name: "Export filtered CSV" });
  await expect(exportButton).toBeEnabled();
  const downloadPromise = page.waitForEvent("download");
  await exportButton.click();
  const download = await downloadPromise;
  expect(download.suggestedFilename()).toBe("staff-workload-report-2026.csv");
  const downloadPath = await download.path();
  expect(downloadPath).not.toBeNull();
  const csv = await readFile(downloadPath!, "utf8");
  expect(csv.startsWith("\uFEFF")).toBe(true);
  expect(csv).toContain("Original Teacher");
  expect(csv).toContain("Monday");
  expect(csv).toContain("Wednesday");
  expect(csv).toContain(`"6","Monday (4)","Monday","4"`);
  expect(csv).toContain("Non-teaching Staff");
  expect(csv).not.toContain("Inactive Teacher");
  expect(csv).not.toContain("Unclassified Employee");
  expect(csv).toContain(`'   =HYPERLINK(""x"")`);
  for (const viewport of [{ width: 390, height: 844 }, { width: 768, height: 900 }, { width: 1280, height: 900 }]) {
    await page.setViewportSize(viewport);
    await expect(page.getByLabel("Search workload report staff")).toBeVisible();
    await expect(page.getByLabel("Filter workload report by employment status")).toBeVisible();
    const dimensions = await page.evaluate(() => ({
      viewport: window.innerWidth,
      document: document.documentElement.scrollWidth,
    }));
    expect(dimensions.document).toBeLessThanOrEqual(dimensions.viewport);
  }
});



test("staff reports show school-scoped employment readiness and export approved fields only", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [
    {
      id: 1, principal_id: 501, school_id: 10, username: "teacher.active",
      employee_code: "EMP-ACTIVE", full_name: "Active Teacher", designation: "Mathematics Teacher",
      mobile_number: "9876543215", employment_status: "active", profile_complete: true,
      status: "active", must_change_password: false,
    },
    {
      id: 2, principal_id: 502, school_id: 10, username: "teacher.inactive",
      employee_code: "EMP-INACTIVE", full_name: "Inactive Teacher", designation: "Science Teacher",
      mobile_number: "9876543216", employment_status: "inactive", profile_complete: false,
      status: "disabled", must_change_password: false,
    },
    {
      id: 3, principal_id: 503, school_id: 10, username: "teacher.legacy",
      employee_code: "EMP-LEGACY", full_name: "Legacy Profile", designation: "Office Staff",
      mobile_number: "9876543217", employment_status: "active",
      status: "disabled", must_change_password: false,
    },
  ];
  await signInAndOpenStaff(page, rows, undefined, ["users.read"]);
  await page.getByRole("button", { name: "Reports", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Staff Reports" })).toBeVisible();
  await expect(page.getByText("Total staff").locator("..")).toContainText("3");
  await expect(page.locator(".staff-reports-summary article").filter({ has: page.getByText("Active employment", { exact: true }) }).locator("strong")).toHaveText("2");
  await expect(page.locator(".staff-reports-summary article").filter({ has: page.getByText("Inactive employment", { exact: true }) }).locator("strong")).toHaveText("1");
  await expect(page.locator(".staff-reports-summary article").filter({ has: page.getByText("Profile incomplete", { exact: true }) }).locator("strong")).toHaveText("2");
  await expect(page.locator(".staff-reports-summary article").filter({ has: page.getByText("Login disabled", { exact: true }) }).locator("strong")).toHaveText("2");
   await expect(page.locator(".staff-reports-summary article").filter({ has: page.getByText("Total staff", { exact: true }) })).toHaveAttribute("data-tone", "info");
   await expect(page.locator(".staff-reports-summary article").filter({ has: page.getByText("Active employment", { exact: true }) })).toHaveAttribute("data-tone", "success");
   await expect(page.locator(".staff-reports-summary article").filter({ has: page.getByText("Profile incomplete", { exact: true }) })).toHaveAttribute("data-tone", "warning");
  const downloadPromise = page.waitForEvent("download");
  await page.getByRole("button", { name: "Export staff report" }).click();
  const download = await downloadPromise;
  const path = await download.path();
  expect(path).toBeTruthy();
  const csv = await readFile(path!, "utf8");
  expect(csv.startsWith("\uFEFF")).toBe(true);
  expect(csv).toContain("EMP-ACTIVE");
  expect(csv).toContain("EMP-INACTIVE");
  expect(csv).toContain("EMP-LEGACY");
  expect(csv).not.toContain("9876543215");
  expect(csv).not.toContain("9876543216");
  expect(csv).not.toContain("9876543217");
});

test("staff reports show monthly attendance and leave summaries only with matching permissions", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [
    { id: 1, principal_id: 501, school_id: 10, username: "teacher.active", employee_code: "EMP-ACTIVE", full_name: "Active Teacher", designation: "Mathematics Teacher", employment_status: "active", profile_complete: true, status: "active", must_change_password: false },
  ];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.attendance.read", "staff.leave.read"]);
  await page.getByRole("button", { name: "Reports", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Attendance & leave reports" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Monthly staff attendance" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Leave requests" })).toBeVisible();
  await expect(page.getByRole("cell", { name: "Active Teacher" }).first()).toBeVisible();
  await expect(page.getByRole("cell", { name: "Leave Teacher" })).toBeVisible();

  const attendanceDownloadPromise = page.waitForEvent("download");
  await page.getByRole("button", { name: "Export attendance CSV" }).click();
  const attendanceDownload = await attendanceDownloadPromise;
  const attendancePath = await attendanceDownload.path();
  expect(attendancePath).toBeTruthy();
  const attendanceCSV = await readFile(attendancePath!, "utf8");
  expect(attendanceCSV.startsWith("\uFEFF")).toBe(true);
  expect(attendanceCSV).toContain("EMP-ACTIVE");
  expect(attendanceCSV).toContain("18");

  const leaveDownloadPromise = page.waitForEvent("download");
  await page.getByRole("button", { name: "Export leave CSV" }).click();
  const leaveDownload = await leaveDownloadPromise;
  const leavePath = await leaveDownload.path();
  expect(leavePath).toBeTruthy();
  const leaveCSV = await readFile(leavePath!, "utf8");
  expect(leaveCSV.startsWith("\uFEFF")).toBe(true);
  expect(leaveCSV).toContain("EMP-LEAVE-01");
  expect(leaveCSV).toContain("Casual Leave");
});

test("staff operational reports calculate month boundaries correctly for early years", async ({ page }) => {
  await signInAndOpenStaff(page, [], undefined, ["users.read", "staff.attendance.read", "staff.leave.read"]);
  const requested: string[] = [];
  let leaveTypeRequests = 0;
  await page.route("**/api/school/staff-leave/types", async route => {
    if (route.request().method() === "GET") leaveTypeRequests += 1;
    await route.fallback();
  });
  await page.route("**/api/school/staff-attendance/month?*", async route => {
    const url = new URL(route.request().url());
    if (url.searchParams.get("month") === "0001-02") requested.push("attendance:" + url.searchParams.get("month"));
    const limit = Number(url.searchParams.get("limit") ?? 50);
    const offset = Number(url.searchParams.get("offset") ?? 0);
    await route.fulfill({ json: { month: url.searchParams.get("month"), data: [], pagination: { limit, offset, total: 0 } } });
  });
  await page.route("**/api/school/staff-leave/requests?*", async route => {
    const url = new URL(route.request().url());
    if (url.searchParams.get("from_date") === "0001-02-01") {
      requested.push("leave:" + url.searchParams.get("from_date") + ":" + url.searchParams.get("to_date"));
    }
    const page = Number(url.searchParams.get("page") ?? 1);
    const pageSize = Number(url.searchParams.get("page_size") ?? 100);
    await route.fulfill({ json: { data: [], pagination: { page, page_size: pageSize, total: 0 } } });
  });
  await page.getByRole("button", { name: "Reports", exact: true }).click();
  const month = page.getByLabel("Select attendance and leave report month");
  await month.fill("0001-02");
  await expect.poll(() => requested.length).toBe(2);
  expect(requested).toContain("attendance:0001-02");
  expect(requested).toContain("leave:0001-02-01:0001-02-28");
  // Native input[type="month"] rejects year 0000 before the application can validate it.
  await expect.poll(() => requested.length).toBe(2);
});

test("staff monthly reports do not request data when the report month is cleared", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [];
  let attendanceRequests = 0;
  let leaveRequests = 0;
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.attendance.read", "staff.leave.read"]);
  page.on("request", request => {
    const url = new URL(request.url());
    if (request.method() !== "GET") return;
    if (url.pathname === "/api/school/staff-attendance/month") attendanceRequests += 1;
    if (url.pathname === "/api/school/staff-leave/requests") leaveRequests += 1;
  });
  await page.getByRole("button", { name: "Reports", exact: true }).click();
  const monthInput = page.locator('input[type="month"][aria-label="Select attendance and leave report month"]');
  await expect(monthInput).toHaveValue(/^\d{4}-\d{2}$/);
  await expect.poll(() => attendanceRequests).toBeGreaterThan(0);
  await expect.poll(() => leaveRequests).toBeGreaterThan(0);
  const initialAttendanceRequests = attendanceRequests;
  const initialLeaveRequests = leaveRequests;
  await monthInput.fill("");
  await expect(page.getByText("Select a valid report month to load attendance and leave records.")).toBeVisible();
  await expect.poll(() => attendanceRequests).toBe(initialAttendanceRequests);
  await expect.poll(() => leaveRequests).toBe(initialLeaveRequests);
});

test("staff reports include active academic assignments and export only permitted assignment fields", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [
    { id: 1, principal_id: 501, school_id: 10, username: "teacher.active", employee_code: "EMP-ACTIVE", full_name: "Active Teacher", designation: "Mathematics Teacher", employment_status: "active", profile_complete: true, status: "active", must_change_password: false },
  ];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "teacher_assignments.read", "class_incharge_assignments.read"]);
  await page.getByRole("button", { name: "Reports", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Academic assignments" })).toBeVisible();
  await expect(page.getByText("2026–27 · Active assignments only")).toBeVisible();
  await expect(page.getByText("teacher.active")).toBeVisible();
  await expect(page.getByText("Subject assignments").last()).toBeVisible();
  await expect(page.getByText("Class-in-charge assignments").last()).toBeVisible();

  const downloadPromise = page.waitForEvent("download");
  await page.getByRole("button", { name: "Export assignments CSV" }).click();
  const download = await downloadPromise;
  const path = await download.path();
  expect(path).toBeTruthy();
  const csv = await readFile(path!, "utf8");
  expect(csv.startsWith("\uFEFF")).toBe(true);
  expect(csv).toContain("teacher.active");
  expect(csv).toContain("2026–27");
  expect(csv).not.toContain("Science");
});

test("staff academic assignment report explains missing current academic year", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "teacher_assignments.read", "class_incharge_assignments.read"]);
  await page.route("**/api/school/timetable/current-year", route =>
    route.fulfill({ json: { academic_year: null } }),
  );
  await page.getByRole("button", { name: "Reports", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Academic assignments" })).toBeVisible();
  await expect(page.getByText("No current academic year is configured. Set a current academic year before viewing academic assignments.")).toBeVisible();
  await expect(page.getByText("Assigned teachers")).toHaveCount(0);
  await expect(page.getByText("Subject assignments")).toHaveCount(0);
  await expect(page.getByText("Class-in-charge assignments")).toHaveCount(0);
  await expect(page.getByText("No active academic assignments were found for this academic year.")).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Export assignments CSV" })).toBeDisabled();
  await expect(page.locator(".staff-operational-report-table-wrap")).toHaveCount(0);
});

test("staff assignment report only aggregates data allowed by each assignment permission", async ({ page }) => {
  await signInAndOpenStaff(page, [], undefined, ["users.read", "class_incharge_assignments.read"]);
  let subjectAssignmentRequests = 0;
  await page.route("**/api/school/timetable/current-year", route =>
    route.fulfill({ json: { academic_year: { id: 3, name: "2026–27" } } }),
  );
  await page.route("**/api/school/teacher-assignments**", route => {
    subjectAssignmentRequests += 1;
    return route.fulfill({ json: { assignments: [{
      id: 21, academic_year_id: 3, section_id: 80, section_name: "Class 8 A",
      subject_id: 9, subject_name: "Science", teacher_principal_id: 801,
      teacher_username: "teacher.subject-only", effective_from: "2026-04-01", effective_to: null, revoked_at: null,
    }] } });
  });
  await page.route("**/api/school/class-incharge-assignments**", route =>
    route.fulfill({ json: { assignments: [{
      id: 31, academic_year_id: 3, section_id: 81, section_name: "Class 7 B",
      class_name: "Class 7", teacher_principal_id: 802,
      teacher_username: "teacher.incharge-only", effective_from: "2026-04-01", effective_to: null, revoked_at: null,
    }] } }),
  );
  await page.getByRole("button", { name: "Reports", exact: true }).click();
  const report = page.locator(".staff-operational-report-section").filter({
    has: page.getByRole("heading", { name: "Academic assignments" }),
  });
  await expect(report.getByText("teacher.incharge-only")).toBeVisible();
  await expect(report.getByText("teacher.subject-only")).toHaveCount(0);
  await expect(report.getByText("1", { exact: true }).first()).toBeVisible();
  await expect.poll(() => subjectAssignmentRequests).toBe(0);
  const downloadPromise = page.waitForEvent("download");
  await report.getByRole("button", { name: "Export assignments CSV" }).click();
  const download = await downloadPromise;
  const csvPath = await download.path();
  expect(csvPath).toBeTruthy();
  const csv = await readFile(csvPath!, "utf8");
  expect(csv).toContain("teacher.incharge-only");
  expect(csv).not.toContain("teacher.subject-only");
  expect(csv).not.toContain("Science");
});

test("staff assignment report excludes class-incharge data without its permission", async ({ page }) => {
  await signInAndOpenStaff(page, [], undefined, ["users.read", "teacher_assignments.read"]);
  let inchargeAssignmentRequests = 0;
  await page.route("**/api/school/timetable/current-year", route =>
    route.fulfill({ json: { academic_year: { id: 3, name: "2026–27" } } }),
  );
  await page.route("**/api/school/teacher-assignments**", route =>
    route.fulfill({ json: { assignments: [{
      id: 41, academic_year_id: 3, section_id: 90, section_name: "Class 9 A",
      subject_id: 11, subject_name: "Mathematics", teacher_principal_id: 901,
      teacher_username: "teacher.subject-only", effective_from: "2026-04-01", effective_to: null, revoked_at: null,
    }] } }),
  );
  await page.route("**/api/school/class-incharge-assignments**", route => {
    inchargeAssignmentRequests += 1;
    return route.fulfill({ json: { assignments: [{
      id: 42, academic_year_id: 3, section_id: 91, section_name: "Class 10 B",
      class_name: "Class 10", teacher_principal_id: 902,
      teacher_username: "teacher.incharge-secret", effective_from: "2026-04-01", effective_to: null, revoked_at: null,
    }] } });
  });
  await page.getByRole("button", { name: "Reports", exact: true }).click();
  const report = page.locator(".staff-operational-report-section").filter({
    has: page.getByRole("heading", { name: "Academic assignments" }),
  });
  await expect(report.getByText("teacher.subject-only")).toBeVisible();
  await expect(report.getByText("teacher.incharge-secret")).toHaveCount(0);
  await expect(report.getByRole("columnheader", { name: "Class-in-charge" })).toHaveCount(0);
  await expect.poll(() => inchargeAssignmentRequests).toBe(0);

  const downloadPromise = page.waitForEvent("download");
  await report.getByRole("button", { name: "Export assignments CSV" }).click();
  const download = await downloadPromise;
  const csvPath = await download.path();
  expect(csvPath).toBeTruthy();
  const csv = await readFile(csvPath!, "utf8");
  expect(csv).toContain("teacher.subject-only");
  expect(csv).toContain("Subject assignments");
  expect(csv).not.toContain("Mathematics");
  expect(csv).not.toContain("teacher.incharge-secret");
  expect(csv).not.toContain("Class-in-charge assignments");
});

test("staff reports do not request attendance or leave data without their read permissions", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [];
  await signInAndOpenStaff(page, rows, undefined, ["users.read"]);
  await page.getByRole("button", { name: "Reports", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Staff Reports" })).toBeVisible();
  await expect(page.getByText("Attendance and leave reports are hidden because you do not have their read permissions.")).toBeVisible();
  await expect(page.getByRole("heading", { name: "Monthly staff attendance" })).toHaveCount(0);
  await expect(page.getByRole("heading", { name: "Leave requests" })).toHaveCount(0);
});

test("staff directory CSV export is filtered, UTF-8 compatible and safe from spreadsheet formulas", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [
    {
      id: 1, principal_id: 501, school_id: 10, username: "teacher.original", staff_type: "teaching",
      employee_code: "EMP-ORIGINAL", full_name: '\t=HYPERLINK("https://example.invalid","Click")', designation: "Teacher",
      mobile_number: "9876543215", employment_status: "active", profile_complete: true,
      status: "active", must_change_password: false,
    },
    {
      id: 2, principal_id: 502, school_id: 10, username: "teacher.filtered", staff_type: "non_teaching",
      employee_code: "EMP-FILTERED", full_name: "Filtered Out Teacher", designation: "Teacher",
      mobile_number: "9876543216", employment_status: "inactive", profile_complete: false,
      status: "disabled", must_change_password: false,
    },
  ];
  await signInAndOpenStaff(page, rows, undefined, ["users.read"]);
  await page.getByRole("button", { name: "Staff Directory", exact: true }).click();
  await page.getByRole("button", { name: "Advanced filters" }).click();
  await page.getByRole("button", { name: "Filter by staff type" }).click();
  await page.getByRole("option", { name: "Teaching", exact: true }).click();
  await page.getByLabel("Search staff by name, code, designation, mobile or username").fill("Teacher");
  await expect(page.getByText("Filtered Out Teacher")).toHaveCount(0);

  const exportButton = page.getByRole("button", { name: /Export CSV/ });
  await expect(exportButton).toBeEnabled();
  const downloadPromise = page.waitForEvent("download");
  await exportButton.click();
  const download = await downloadPromise;
  expect(download.suggestedFilename()).toMatch(/^staff-directory-\d{4}-\d{2}-\d{2}\.csv$/);
  const path = await download.path();
  expect(path).toBeTruthy();
  const csv = await readFile(path!, "utf8");
  expect(csv.charCodeAt(0)).toBe(0xfeff);
  expect(csv).toContain("'\t=HYPERLINK");
  expect(csv).toContain("EMP-ORIGINAL");
  expect(csv).not.toContain("EMP-FILTERED");
  expect(csv).not.toContain("Filtered Out Teacher");
});


test("staff directory export refuses a changed total instead of downloading partial rows", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = Array.from({ length: 51 }, (_, index) => ({
    id: index + 1, principal_id: 501 + index, school_id: 10, username: "directory." + (index + 1),
    employee_code: "EMP-DIR-" + String(index + 1).padStart(3, "0"), full_name: "Directory Teacher " + (index + 1),
    designation: "Teacher", employment_status: "active", profile_complete: true, status: "active",
    must_change_password: false,
  }));
  await signInAndOpenStaff(page, rows, undefined, ["users.read"]);
  await page.getByRole("button", { name: "Staff Directory", exact: true }).click();
  await expect(page.getByText("Directory Teacher 1", { exact: true })).toBeVisible();
  await page.route("**/api/school/staff?**", async route => {
    const url = new URL(route.request().url());
    const limit = Number(url.searchParams.get("limit") ?? "50");
    const offset = Number(url.searchParams.get("offset") ?? "0");
    await route.fulfill({
      json: {
        staff: rows.slice(offset, offset + limit),
        total: offset === 0 ? 51 : 52,
        limit,
        offset,
      },
    });
  });
  const noDownload = page.waitForEvent("download", { timeout: 1000 }).catch(() => null);
  await page.getByRole("button", { name: "Export CSV" }).click();
  await expect(page.getByRole("alert").filter({ hasText: "No partial CSV was created" })).toBeVisible();
  expect(await noDownload).toBeNull();
});

test("staff directory filters stay locked while the complete CSV is being prepared", async ({ page }) => {
  const rows:Array<Record<string,unknown>>=Array.from({length:51},(_,index)=>({
    id:index+1,principal_id:801+index,school_id:10,username:"directory.lock."+index,
    employee_code:"EMP-LOCK-"+index,full_name:"Directory Lock "+index,designation:"Teacher",
    employment_status:"active",profile_complete:true,status:"active",must_change_password:false,
  }));
  await signInAndOpenStaff(page,rows,undefined,["users.read"]);
  await page.getByRole("button", { name: "Staff Directory",exact:true}).click();
  await page.getByRole("button", { name: /Advanced filters/i }).click();
  await page.getByLabel("Filter by employment status").click();
  await page.getByRole("option",{name:"Active",exact:true}).click();
  await page.route("**/api/school/staff?**",async route=>{
    const url=new URL(route.request().url());
    const limit=Number(url.searchParams.get("limit")??50);
    const offset=Number(url.searchParams.get("offset")??0);
    if(offset===50)await new Promise(resolve=>setTimeout(resolve,250));
    await route.fulfill({json:{staff:rows.slice(offset,offset+limit),total:51,limit,offset}});
  });
  const secondPage=page.waitForRequest(request=>new URL(request.url()).searchParams.get("offset")==="50");
  const downloadPromise=page.waitForEvent("download");
  await page.getByRole("button",{name:"Export CSV"}).click();
  await secondPage;
  await expect(page.getByLabel("Search staff by name, code, designation, mobile or username")).toBeDisabled();
  await expect(page.getByLabel("Filter by employment status")).toBeDisabled();
  await expect(page.getByRole("button",{name:"Clear filters"})).toBeDisabled();
  const download=await downloadPromise;
  expect(download.suggestedFilename()).toMatch(/^staff-directory-\d{4}-\d{2}-\d{2}\.csv$/);
  await expect(page.getByLabel("Search staff by name, code, designation, mobile or username")).toBeEnabled();
});

test("staff qualifications report uses one paginated aggregate endpoint and exports approved fields only", async ({ page }) => {
  const staffRows: Array<Record<string, unknown>> = [
    { id: 1, principal_id: 501, school_id: 10, username: "teacher.active", employee_code: "EMP-ACTIVE", full_name: "Active Teacher", designation: "Mathematics Teacher", employment_status: "active", profile_complete: true, status: "active", must_change_password: false },
  ];
  await signInAndOpenStaff(page, staffRows, undefined, ["users.read"]);
  const requests: string[] = [];
  await page.route("**/api/school/staff/qualifications-report**", async route => {
    const url = new URL(route.request().url());
    requests.push(url.pathname + url.search);
    const certificationOnly = url.searchParams.get("record_type") === "certification";
    const rows = certificationOnly ? [{
      record_type: "certification", record_id: 22, staff_principal_id: 501, employee_code: "EMP-ACTIVE",
      staff_name: "Active Teacher", record_name: "Child Safety Training", organization: "\t=HYPERLINK(\"x\")",
      record_date: "2025-04-01", expiry_date: "2027-04-01", verification_status: "pending",
    }] : [{
      record_type: "qualification", record_id: 11, staff_principal_id: 501, employee_code: "EMP-ACTIVE",
      staff_name: "Active Teacher", record_name: "B.Ed.", organization: "State University",
      record_date: "2022", expiry_date: "", verification_status: "verified",
    }, {
      record_type: "certification", record_id: 22, staff_principal_id: 501, employee_code: "EMP-ACTIVE",
      staff_name: "Active Teacher", record_name: "Child Safety Training", organization: "\t=HYPERLINK(\"x\")",
      record_date: "2025-04-01", expiry_date: "2027-04-01", verification_status: "pending",
    }];
    await route.fulfill({ json: { report: {
      rows, limit: Number(url.searchParams.get("limit") ?? 50), offset: Number(url.searchParams.get("offset") ?? 0), total: certificationOnly ? 1 : 2,
      counts: certificationOnly ? [{ record_type: "certification", verification_status: "pending", count: 1 }] : [
        { record_type: "qualification", verification_status: "verified", count: 1 },
        { record_type: "certification", verification_status: "pending", count: 1 },
      ],
    } } });
  });
  await page.getByRole("button", { name: "Reports", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Qualifications & certifications" })).toBeVisible();
  await expect(page.getByText("B.Ed.")).toBeVisible();
  await expect(page.getByText("Child Safety Training")).toBeVisible();
  const qualificationSection=page.locator(".staff-operational-report-section").filter({has:page.getByRole("heading",{name:"Qualifications & certifications"})});
  await expect(qualificationSection.getByText("Matching records").locator("..")).toContainText("2");
  expect(requests.length).toBeGreaterThanOrEqual(1);
  expect(requests.every(request => request.includes("record_type=all"))).toBe(true);

  await page.getByLabel("Record type").selectOption("certification");
  await expect(page.getByText("B.Ed.")).toHaveCount(0);
  await expect(page.getByText("Child Safety Training")).toBeVisible();
  expect(requests.some(request => request.includes("record_type=certification"))).toBe(true);
  expect(requests.every(request => request.startsWith("/api/school/staff/qualifications-report?"))).toBe(true);

  const downloadPromise = page.waitForEvent("download");
  await qualificationSection.getByRole("button", { name: "Export all matching CSV" }).click();
  const download = await downloadPromise;
  const path = await download.path();
  expect(path).toBeTruthy();
  const csv = await readFile(path!, "utf8");
  expect(csv.startsWith("\uFEFF")).toBe(true);
  expect(csv).toContain("Child Safety Training");
  expect(csv).toContain("'\t=HYPERLINK(");
  expect(csv).not.toContain("credential");
  expect(csv).not.toContain("verification_notes");
  expect(requests.some(request => request.includes("limit=200") && request.includes("offset=0"))).toBe(true);
});


test("staff experience report uses one paginated school aggregate endpoint and exports safe history fields", async ({ page }) => {
  const staffRows:Array<Record<string,unknown>>=[
    {id:1,principal_id:501,school_id:10,username:"teacher.active",employee_code:"EMP-ACTIVE",full_name:"Active Teacher",designation:"Mathematics Teacher",employment_status:"active",profile_complete:true,status:"active",must_change_password:false},
  ];
  await signInAndOpenStaff(page,staffRows,undefined,["users.read"]);
  const requests:string[]=[];
  await page.route("**/api/school/staff/experience-report**",async route=>{
    const url=new URL(route.request().url());requests.push(url.pathname+url.search);
    const current=url.searchParams.get("current_only")==="true";
    const rows=current?[{
      record_id:33,staff_principal_id:501,employee_code:"EMP-ACTIVE",staff_name:"Active Teacher",designation:"Mathematics Teacher",employment_status:"active",
      employer_name:"Current School",previous_designation:"Senior Teacher",employment_type:"permanent",start_date:"2024-04-01",end_date:"",is_current:true,
    }]:[{
      record_id:32,staff_principal_id:501,employee_code:"EMP-ACTIVE",staff_name:"Active Teacher",designation:"Mathematics Teacher",employment_status:"active",
      employer_name:"Previous School",previous_designation:"Teacher",employment_type:"contract",start_date:"2020-04-01",end_date:"2023-03-31",is_current:false,
    },{
      record_id:33,staff_principal_id:501,employee_code:"EMP-ACTIVE",staff_name:"Active Teacher",designation:"Mathematics Teacher",employment_status:"active",
      employer_name:"Current School",previous_designation:"Senior Teacher",employment_type:"permanent",start_date:"2024-04-01",end_date:"",is_current:true,
    }];
    await route.fulfill({json:{report:{rows,limit:Number(url.searchParams.get("limit")??50),offset:Number(url.searchParams.get("offset")??0),total:current?1:2,counts:current?[{employment_type:"permanent",is_current:true,count:1}]:[
      {employment_type:"contract",is_current:false,count:1},{employment_type:"permanent",is_current:true,count:1},
    ]}}});
  });
  await page.getByRole("button",{name:"Reports",exact:true}).click();
  await expect(page.getByRole("heading",{name:"Staff experience history"})).toBeVisible();
  const experienceSection=page.locator(".staff-operational-report-section").filter({has:page.getByRole("heading",{name:"Staff experience history"})});
  await expect(experienceSection.getByRole("cell",{name:"Previous School"})).toBeVisible();
  await expect(experienceSection.getByRole("cell",{name:"Current School"})).toBeVisible();
  expect(requests.length).toBeGreaterThanOrEqual(1);
  expect(requests.every(request=>request.startsWith("/api/school/staff/experience-report?"))).toBe(true);
  await page.getByLabel("Experience status").selectOption("current");
  await expect(experienceSection.getByRole("cell",{name:"Previous School"})).toHaveCount(0);
  await expect(experienceSection.getByRole("cell",{name:"Current School"})).toBeVisible();
  expect(requests.some(request=>request.includes("current_only=true"))).toBe(true);
  const downloadPromise=page.waitForEvent("download");
  await page.getByRole("button",{name:"Export all matching CSV"}).last().click();
  const download=await downloadPromise;const path=await download.path();expect(path).toBeTruthy();
  const csv=await readFile(path!,"utf8");
  expect(csv.startsWith("\uFEFF")).toBe(true);
  expect(csv).toContain("Current School");
  expect(csv).not.toContain("description");
  expect(requests.some(request => request.includes("limit=200") && request.includes("offset=0"))).toBe(true);
});


test("staff qualification and experience exports reject duplicate records without partial downloads", async ({ page }) => {
  const staffRows:Array<Record<string,unknown>>=[
    {id:1,principal_id:501,school_id:10,username:"teacher.active",employee_code:"EMP-ACTIVE",full_name:"Active Teacher",designation:"Mathematics Teacher",employment_status:"active",profile_complete:true,status:"active",must_change_password:false},
  ];
  await signInAndOpenStaff(page,staffRows,undefined,["users.read"]);
  await page.route("**/api/school/staff/qualifications-report**",async route=>{
    const url=new URL(route.request().url());
    const row={record_type:"qualification",record_id:71,staff_principal_id:501,employee_code:"EMP-ACTIVE",staff_name:"Active Teacher",record_name:"B.Ed.",organization:"University",record_date:"2022",expiry_date:"",verification_status:"verified"};
    await route.fulfill({json:{report:{rows:[row,{...row}],limit:Number(url.searchParams.get("limit")??50),offset:Number(url.searchParams.get("offset")??0),total:2,counts:[]}}});
  });
  await page.route("**/api/school/staff/experience-report**",async route=>{
    const url=new URL(route.request().url());
    const row={record_id:81,staff_principal_id:501,employee_code:"EMP-ACTIVE",staff_name:"Active Teacher",designation:"Teacher",employment_status:"active",employer_name:"School",previous_designation:"Teacher",employment_type:"permanent",start_date:"2020-04-01",end_date:"",is_current:true};
    await route.fulfill({json:{report:{rows:[row,{...row}],limit:Number(url.searchParams.get("limit")??50),offset:Number(url.searchParams.get("offset")??0),total:2,counts:[]}}});
  });
  await page.getByRole("button",{name:"Reports",exact:true}).click();
  const qualificationSection=page.locator(".staff-operational-report-section").filter({has:page.getByRole("heading",{name:"Qualifications & certifications"})});
  const noQualificationDownload=page.waitForEvent("download",{timeout:1000}).catch(()=>null);
  await qualificationSection.getByRole("button",{name:"Export all matching CSV"}).click();
  await expect(qualificationSection.getByRole("alert").filter({hasText:"No partial CSV was created"})).toBeVisible();
  expect(await noQualificationDownload).toBeNull();

  const experienceSection=page.locator(".staff-operational-report-section").filter({has:page.getByRole("heading",{name:"Staff experience history"})});
  const noExperienceDownload=page.waitForEvent("download",{timeout:1000}).catch(()=>null);
  await experienceSection.getByRole("button",{name:"Export all matching CSV"}).click();
  await expect(experienceSection.getByRole("alert").filter({hasText:"No partial CSV was created"})).toBeVisible();
  expect(await noExperienceDownload).toBeNull();
});

test("staff ID cards select complete active employees regardless of login status and expose approved print fields", async ({ page }) => {
  const rows:Array<Record<string,unknown>>=[
    {id:1,principal_id:501,school_id:10,username:"active.teacher",employee_code:"EMP-501",full_name:"Active Teacher",designation:"Mathematics Teacher",mobile_number:"9876543210",email:"private@example.test",joining_date:"2024-04-01",employment_status:"active",profile_complete:true,status:"active",must_change_password:false},
    {id:2,principal_id:502,school_id:10,username:"inactive.teacher",employee_code:"EMP-502",full_name:"Inactive Teacher",designation:"Former Teacher",employment_status:"inactive",profile_complete:true,status:"disabled",must_change_password:false},
    {id:3,principal_id:503,school_id:10,username:"incomplete.teacher",employee_code:"",full_name:"Incomplete Teacher",designation:"",employment_status:"active",profile_complete:false,status:"active",must_change_password:false},
    {id:4,principal_id:504,school_id:10,username:"unknown.profile",employee_code:"EMP-504",full_name:"Unknown Profile",designation:"Teacher",employment_status:"active",status:"active",must_change_password:false},
    {id:5,principal_id:505,school_id:10,username:"disabled.login.active.employee",employee_code:"EMP-505",full_name:"Disabled Login Teacher",designation:"English Teacher",joining_date:"2025-06-01",employment_status:"active",profile_complete:true,status:"disabled",must_change_password:false},
  ];
  await signInAndOpenStaff(page,rows,undefined,["users.read"]);
  await page.getByRole("button",{name:"ID Cards",exact:true}).click();
  await expect(page.getByRole("heading",{name:"Staff ID cards"})).toBeVisible();
  await expect(page.getByLabel(/Inactive Teacher/)).toHaveCount(0);
  await expect(page.getByLabel(/Incomplete Teacher/)).toHaveCount(0);
  await expect(page.getByLabel(/Unknown Profile/)).toHaveCount(0);
  await expect(page.getByLabel(/Disabled Login Teacher/)).toBeVisible();
  await page.getByRole("button",{name:"Select all eligible"}).click();
  const preview = page.locator(".staff-id-print-area");
  await expect(preview.getByText("Active Teacher",{exact:true})).toBeVisible();
  await expect(preview.getByText("EMP-501",{exact:true})).toBeVisible();
  await expect(preview.getByText("Disabled Login Teacher",{exact:true})).toBeVisible();
  await expect(preview.getByText("EMP-505",{exact:true})).toBeVisible();
  await expect(preview.locator(".staff-id-card")).toHaveCount(2);
  await expect(preview.getByText("1 Apr 2024",{exact:true})).toBeVisible();
  await expect(preview.getByText("Active",{exact:true}).first()).toBeVisible();
  await expect(preview.getByText("Mathematics Teacher",{exact:true})).toBeVisible();
  await expect(preview.locator(".staff-id-avatar")).toHaveText(["AT", "DL"]);
  const validUntilPicker = page.getByRole("button", { name: "ID card valid until" });
  await expect(validUntilPicker).toContainText("No expiry date");
  await expect(page.locator('.staff-id-controls input[type="date"]')).toHaveCount(0);
  await validUntilPicker.click();
  const expiryCalendar = page.getByRole("dialog", { name: "Choose id card valid until" });
  const yesterday = schoolDateOffset(-1);
  const today = new Date(schoolDateValue() + "T12:00:00");
  if (yesterday.getFullYear() === today.getFullYear() && yesterday.getMonth() === today.getMonth()) {
    await expect(expiryCalendar.getByRole("button", { name: schoolDateLabel(yesterday) })).toBeDisabled();
  } else {
    await expect(expiryCalendar.getByRole("button", { name: "Previous month" })).toBeDisabled();
  }
  await expiryCalendar.getByRole("button", { name: "Today", exact: true }).click();
  await expect(validUntilPicker).toContainText(new Date(schoolDateValue() + "T12:00:00").toLocaleDateString("en-IN", { day: "2-digit", month: "short", year: "numeric" }));
  await expect(page.getByText("private@example.test")).toHaveCount(0);
  await expect(page.getByText("9876543210")).toHaveCount(0);
  await expect(preview.getByText("active.teacher")).toHaveCount(0);
  await expect(preview.locator("canvas, svg, img, [data-qr]")).toHaveCount(0);
  await expect(preview).not.toContainText(/password|credential|login status/i);
  await page.getByLabel("Card template").selectOption("modern");
  await expect(page.locator(".staff-id-card--modern")).toHaveCount(2);
  await page.setViewportSize({width:390,height:844});
  await expect.poll(() => page.locator(".staff-id-selection").evaluate(element => getComputedStyle(element).gridTemplateColumns.trim().split(/\s+/).length)).toBe(1);
  await expect(page.locator(".staff-id-card")).toHaveCount(2);
  await expect(page.locator(".staff-id-card").nth(0)).toBeVisible();
  await expect(page.locator(".staff-id-card").nth(1)).toBeVisible();
  await page.setViewportSize({width:768,height:900});
  await expect.poll(() => page.locator(".staff-id-selection").evaluate(element => getComputedStyle(element).gridTemplateColumns.trim().split(/\s+/).length)).toBe(2);
  await page.setViewportSize({width:1280,height:900});
  await expect.poll(() => page.locator(".staff-id-selection").evaluate(element => getComputedStyle(element).gridTemplateColumns.trim().split(/\s+/).length)).toBe(3);
  await page.evaluate(() => {
    Object.defineProperty(window,"__staffPrintCalled",{value:false,writable:true,configurable:true});
    window.print = () => { (window as Window & {__staffPrintCalled?:boolean}).__staffPrintCalled = true; };
  });
  await page.getByRole("button",{name:"Print 2 cards"}).click();
  await expect.poll(() => page.evaluate(() => Boolean((window as Window & {__staffPrintCalled?:boolean}).__staffPrintCalled))).toBe(true);
  await page.emulateMedia({media:"print"});
  await expect(page.locator(".staff-workspace-tabs")).toHaveCSS("visibility", "hidden");
  await expect(preview).toHaveCSS("visibility","visible");
  await expect(preview).toHaveCSS("display","grid");
  await expect(page.locator(".staff-id-card")).toHaveCount(2);
  await expect(page.locator(".staff-id-card").nth(0)).toHaveCSS("box-sizing","border-box");
  await expect(page.locator(".staff-id-card").nth(1)).toHaveCSS("box-sizing","border-box");
  await expect.poll(() => page.locator(".staff-id-card").nth(0).evaluate(element => Number.parseFloat(getComputedStyle(element).width))).toBeGreaterThan(321);
  await expect.poll(() => page.locator(".staff-id-card").nth(1).evaluate(element => Number.parseFloat(getComputedStyle(element).width))).toBeGreaterThan(321);
  await page.emulateMedia({media:"screen"});
  await page.getByRole("button",{name:"Clear selection"}).click();
  await expect(page.getByText("Select one or more employees to preview their cards.")).toBeVisible();
  await expect(page.getByRole("button",{name:/Print/})).toBeDisabled();
});


test("holiday-only leave access does not expose write-only leave request data or actions", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 501, school_id: 10, username: "leave.holidayonly",
    employee_code: "EMP-HOLIDAY-01", full_name: "Holiday Only", designation: "Staff Manager",
    mobile_number: "9876543215", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  const leaveRequestCalls: string[] = [];
  page.on("request", request => {
    if (request.url().includes("/api/school/staff-leave/requests")) leaveRequestCalls.push(request.url());
  });
  const permissions = ["users.read", "staff.leave.manage_requests", "staff.holidays.read"];
  await signInAndOpenStaff(page, rows, undefined, permissions);
  await page.getByRole("button", { name: "Holidays", exact: true }).click();

  const leaveWorkspace = page.locator(".staff-leave-workspace");
  await expect(page.getByRole("button", { name: "Holidays", exact: true })).toBeVisible();
  await expect(page.getByRole("button", { name: "Leave", exact: true })).toHaveCount(0);
  await expect(leaveWorkspace.getByRole("heading", { name: /School holiday calendar/ })).toBeVisible();
  await expect(leaveWorkspace.getByRole("heading", { name: "Applications" })).toHaveCount(0);
  await expect(leaveWorkspace.getByRole("heading", { name: "New request on behalf of staff" })).toHaveCount(0);
  expect(leaveRequestCalls).toHaveLength(0);
});


test("staff leave and holiday workspace remains usable without horizontal overflow on mobile, tablet and desktop", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 501, school_id: 10, username: "responsive.staff",
    employee_code: "EMP-RESP-01", full_name: "Responsive Staff", designation: "Teacher",
    employment_status: "active", profile_complete: true, status: "active", must_change_password: false,
  }];
  await signInAndOpenStaff(page, rows, undefined, [
    "users.read", "staff.leave.read", "staff.leave.manage_requests",
    "staff.leave.decide", "staff.holidays.read",
  ]);
  await page.getByRole("button", { name: "Leave", exact: true }).click();
  const workspace = page.locator(".staff-leave-workspace");
  await expect(workspace.getByRole("heading", { name: "Leave applications" })).toBeVisible();
  const grid = workspace.locator(".staff-leave-grid");
  await expect(grid).toBeVisible();

  for (const viewport of [
    { width: 390, height: 844, columns: 1 },
    { width: 768, height: 900, columns: 1 },
    { width: 1280, height: 900, columns: 1 },
  ]) {
    await page.setViewportSize({ width: viewport.width, height: viewport.height });
    await expect.poll(async () => page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
    await expect.poll(async () => grid.evaluate(element =>
      getComputedStyle(element).gridTemplateColumns.trim().split(/\s+/).length,
    )).toBe(viewport.columns);
    const gridBox = await grid.boundingBox();
    const applicationsPanelBox = await workspace.locator(".staff-leave-list-panel").boundingBox();
    expect(gridBox).not.toBeNull();
    expect(applicationsPanelBox).not.toBeNull();
    expect(applicationsPanelBox!.width).toBeGreaterThanOrEqual(gridBox!.width - 2);
    await expect(page.getByRole("button", { name: "Leave", exact: true })).toBeVisible();
    await expect(page.getByRole("button", { name: "Holidays", exact: true })).toBeVisible();
  }
});

test("attendance-only staff access does not request or expose the staff directory", async ({ page }) => {
  const staffListRequests: string[] = [];
  page.on("request", request => {
    const url = new URL(request.url());
    if (url.pathname === "/api/school/staff" && request.method() === "GET") {
      staffListRequests.push(request.method() + " " + url.pathname);
    }
  });
  await signInAndOpenStaff(page, [], undefined, ["staff.attendance.read"]);
  await page.route("**/api/school/staff-attendance?*", async route => {
    const date = new URL(route.request().url()).searchParams.get("date");
    await route.fulfill({ json: { date, data: [] } });
  });

  await expect(page.getByRole("heading", { name: "Staff attendance" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Overview", exact: true })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Staff Directory", exact: true })).toHaveCount(0);
  expect(staffListRequests).toEqual([]);
});

test("leave-only staff access opens leave applications without requesting the staff directory", async ({ page }) => {
  const staffListRequests: string[] = [];
  page.on("request", request => {
    const url = new URL(request.url());
    if (url.pathname === "/api/school/staff" && request.method() === "GET") {
      staffListRequests.push(request.method() + " " + url.pathname);
    }
  });
  await signInAndOpenStaff(page, [], undefined, ["staff.leave.read"]);

  const workspace = page.locator(".staff-leave-workspace");
  await expect(workspace.getByRole("heading", { name: "Leave applications" })).toBeVisible();
  await expect(workspace.locator(".staff-leave-list-panel").getByRole("heading", { name: "Applications", exact: true })).toBeVisible();
  await expect(workspace.getByText("Leave Teacher")).toBeVisible();
  await expect(page.getByRole("button", { name: "Overview", exact: true })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Staff Directory", exact: true })).toHaveCount(0);
  expect(staffListRequests).toEqual([]);
});

test("leave request managers without staff-directory access get a clear employee-selection gate", async ({ page }) => {
  const staffListRequests: string[] = [];
  page.on("request", request => {
    const url = new URL(request.url());
    if (url.pathname === "/api/school/staff" && request.method() === "GET") {
      staffListRequests.push(request.method() + " " + url.pathname);
    }
  });
  await signInAndOpenStaff(page, [], undefined, ["staff.leave.read", "staff.leave.manage_requests"]);

  const workspace = page.locator(".staff-leave-workspace");
  await expect(workspace.getByRole("heading", { name: "Leave applications" })).toBeVisible();
  await expect(workspace.getByRole("heading", { name: "Applications", exact: true })).toBeVisible();
  await expect(workspace.getByRole("status").filter({ hasText: "Creating a leave request on behalf of an employee also requires Staff Directory read access" })).toBeVisible();
  await expect(workspace.getByRole("heading", { name: "New request on behalf of staff" })).toHaveCount(0);
  expect(staffListRequests).toEqual([]);
});

test("leave request employee selector includes only active staff with explicitly complete profiles", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [
    { id: 1, principal_id: 581, school_id: 10, username: "leave.complete", employee_code: "EMP-LEAVE-OK-01", full_name: "Complete Profile Staff", designation: "Science Teacher", employment_status: "active", profile_complete: true, status: "active", must_change_password: false },
    { id: 2, principal_id: 582, school_id: 10, username: "leave.incomplete", employee_code: "EMP-LEAVE-NO-01", full_name: "Incomplete Profile Staff", designation: "Teacher", employment_status: "active", profile_complete: false, status: "active", must_change_password: false },
    { id: 3, principal_id: 583, school_id: 10, username: "leave.unknown", employee_code: "EMP-LEAVE-UNKNOWN-01", full_name: "Unknown Profile Staff", designation: "Teacher", employment_status: "active", status: "active", must_change_password: false },
    { id: 4, principal_id: 584, school_id: 10, username: "leave.inactive", employee_code: "EMP-LEAVE-INACTIVE-01", full_name: "Inactive Complete Staff", designation: "Teacher", employment_status: "inactive", profile_complete: true, status: "active", must_change_password: false },
  ];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.leave.read", "staff.leave.manage_requests"]);
  await page.getByRole("button", { name: "Leave", exact: true }).click();
  const workspace = page.locator(".staff-leave-workspace");
  await workspace.getByRole("button", { name: "New request on behalf of staff", exact: true }).click();
  const requestDialog = page.getByRole("dialog", { name: "New request on behalf of staff" });
  await expect(requestDialog).toBeVisible();
  const employeeSearch = requestDialog.getByRole("combobox", { name: "Staff member" });
  await employeeSearch.fill("EMP-LEAVE-OK-01");
  let employeeOptions = requestDialog.getByRole("listbox", { name: "Staff members" }).getByRole("option");
  await expect(employeeOptions).toHaveCount(1);
  await expect(employeeOptions.first()).toHaveText(/Complete Profile Staff/);
  await employeeSearch.fill("Complete Profile Staff");
  await expect(employeeOptions).toHaveCount(1);
  await employeeSearch.fill("Science");
  await expect(employeeOptions).toHaveCount(1);
  await employeeSearch.fill("Incomplete Profile Staff");
  await expect(requestDialog.getByText("No matching staff members found.")).toBeVisible();
  await employeeSearch.fill("Unknown Profile Staff");
  await expect(requestDialog.getByText("No matching staff members found.")).toBeVisible();
  await employeeSearch.fill("Inactive Complete Staff");
  await expect(requestDialog.getByText("No matching staff members found.")).toBeVisible();
});

test("leave request managers see an empty-state gate when no eligible staff exist", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [
    { id: 1, principal_id: 585, school_id: 10, username: "leave.incompleteonly", employee_code: "EMP-LEAVE-NO-02", full_name: "Incomplete Only Staff", designation: "Teacher", employment_status: "active", profile_complete: false, status: "active", must_change_password: false },
    { id: 2, principal_id: 586, school_id: 10, username: "leave.unknownonly", employee_code: "EMP-LEAVE-UNKNOWN-02", full_name: "Unknown Only Staff", designation: "Teacher", employment_status: "active", status: "active", must_change_password: false },
  ];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.leave.read", "staff.leave.manage_requests"]);
  await page.getByRole("button", { name: "Leave", exact: true }).click();
  await expect(page.locator(".staff-leave-workspace")).toBeVisible();

  const workspace = page.locator(".staff-leave-workspace");
  await expect(workspace.getByRole("status").filter({ hasText: "No eligible active staff members are available for a new leave request" })).toBeVisible();
  await expect(workspace.getByRole("heading", { name: "New request on behalf of staff" })).toHaveCount(0);
});

test("staff daily attendance search and status filters apply across the full roster before pagination", async ({ page }) => {
  const directoryRows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 590, school_id: 10, username: "attendance.search.admin",
    employee_code: "EMP-ATT-SEARCH-ADMIN", full_name: "Attendance Search Admin", designation: "Administrator",
    employment_status: "active", profile_complete: true, status: "active", must_change_password: false,
  }];
  await signInAndOpenStaff(page, directoryRows, undefined, ["users.read", "staff.attendance.read"]);
  const requestedSearches: string[] = [];
  const all = Array.from({ length: 121 }, (_, index) => ({
    id: index === 0 ? 900 : null,
    school_id: 10,
    staff_principal_id: 600 + index,
    employee_code: `EMP-ATT-${String(index + 1).padStart(3, "0")}`,
    full_name: `Attendance Staff ${String(index + 1).padStart(3, "0")}`,
    designation: "Teacher",
    attendance_date: "2026-11-26",
    status: index === 0 ? "present" : null,
  }));
  await page.route("**/api/school/staff-attendance?*", async route => {
    const url = new URL(route.request().url());
    const search = (url.searchParams.get("search") ?? "").toLocaleLowerCase();
    requestedSearches.push(search);
    const status = url.searchParams.get("status") ?? "all";
    const filtered = all.filter(item => {
      const matchesSearch = !search || [item.full_name, item.employee_code, item.designation].some(value => value.toLocaleLowerCase().includes(search));
      const matchesStatus = status === "all" || (status === "unmarked" ? !item.status : item.status === status);
      return matchesSearch && matchesStatus;
    });
    const limit = Number(url.searchParams.get("limit") ?? 50);
    const offset = Number(url.searchParams.get("offset") ?? 0);
    await route.fulfill({ json: { date: url.searchParams.get("date"), data: filtered.slice(offset, offset + limit), pagination: { limit, offset, total: filtered.length } } });
  });
  await page.getByRole("button", { name: "Attendance", exact: true }).click();
  await switchStaffAttendanceView(page, "daily");
  await expect(page.getByText("Showing 1–50 of 121 staff matching filters")).toBeVisible();
  requestedSearches.length = 0;
  await page.getByLabel("Search staff attendance").pressSequentially("Attendance Staff 120", { delay: 1 });
  await expect(page.getByRole("row").filter({ hasText: "Attendance Staff 120" })).toBeVisible();
  await expect.poll(() => requestedSearches.filter(Boolean)).toEqual(["attendance staff 120"]);
  await expect(page.getByLabel("Daily attendance pagination")).toHaveCount(0);
  await expect(page.getByRole("row").filter({ hasText: "Attendance Staff 001" })).toHaveCount(0);
  await chooseStaffSelect(page, "Filter staff attendance status", "Present");
  await expect(page.getByText("No staff match these filters.")).toBeVisible();
  await chooseStaffSelect(page, "Filter staff attendance status", "Not marked");
  await expect(page.getByRole("row").filter({ hasText: "Attendance Staff 120" })).toBeVisible();
  await expect(page.getByLabel("Daily attendance pagination")).toHaveCount(0);
});

test("staff daily attendance paginates a 1,000-person roster in stable 50-person pages", async ({ page }) => {
  test.setTimeout(60_000);
  const directoryRows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 591, school_id: 10, username: "attendance.large.admin",
    employee_code: "EMP-ATT-LARGE-ADMIN", full_name: "Large Attendance Admin", designation: "Administrator",
    employment_status: "active", profile_complete: true, status: "active", must_change_password: false,
  }];
  await signInAndOpenStaff(page, directoryRows, undefined, ["users.read", "staff.attendance.read"]);
  const all = Array.from({ length: 1000 }, (_, index) => ({
    id: index % 4 === 0 ? 10_000 + index : null,
    school_id: 10,
    staff_principal_id: 10_000 + index,
    employee_code: `EMP-LARGE-${String(index + 1).padStart(4, "0")}`,
    full_name: `Large Roster Staff ${String(index + 1).padStart(4, "0")}`,
    designation: "Teacher",
    status: index % 4 === 0 ? "present" : null,
  }));
  const requestedPages: Array<{ limit: number; offset: number }> = [];
  await page.route("**/api/school/staff-attendance?*", async route => {
    const url = new URL(route.request().url());
    const limit = Number(url.searchParams.get("limit") ?? 0);
    const offset = Number(url.searchParams.get("offset") ?? 0);
    requestedPages.push({ limit, offset });
    const data = all.slice(offset, offset + limit).map(item => ({
      ...item,
      attendance_date: url.searchParams.get("date") ?? "",
    }));
    await route.fulfill({
      json: {
        date: url.searchParams.get("date"),
        data,
        pagination: { limit, offset, total: all.length },
      },
    });
  });

  await page.getByRole("button", { name: "Attendance", exact: true }).click();
  await switchStaffAttendanceView(page, "daily");
  const pagination = page.getByLabel("Daily attendance pagination");
  await expect(pagination).toContainText("Showing 1–50 of 1000 staff matching filters");
  await expect(page.getByRole("row").filter({ hasText: "Large Roster Staff 0001" })).toBeVisible();
  await expect(page.getByRole("row").filter({ hasText: "Large Roster Staff 0050" })).toBeVisible();
  await expect(page.getByRole("row").filter({ hasText: "Large Roster Staff 0051" })).toHaveCount(0);

  const next = pagination.getByRole("button", { name: "Next", exact: true });
  await next.click();
  await expect(pagination).toContainText("Showing 51–100 of 1000 staff matching filters");
  await expect(page.getByRole("row").filter({ hasText: "Large Roster Staff 0051" })).toBeVisible();

  for (let offset = 100; offset <= 950; offset += 50) {
    await next.click();
    await expect(pagination).toContainText(`Showing ${offset + 1}–${Math.min(offset + 50, 1000)} of 1000 staff matching filters`);
  }

  await expect(page.getByRole("row").filter({ hasText: "Large Roster Staff 0951" })).toBeVisible();
  await expect(page.getByRole("row").filter({ hasText: "Large Roster Staff 1000" })).toBeVisible();
  await expect(page.getByRole("row").filter({ hasText: "Large Roster Staff 0001" })).toHaveCount(0);
  await expect(next).toBeDisabled();
  const uniqueRequestedPages = [...new Map(requestedPages.map(request => [request.offset, request])).values()]
    .sort((left, right) => left.offset - right.offset);
  expect(uniqueRequestedPages).toEqual(Array.from({ length: 20 }, (_, index) => ({ limit: 50, offset: index * 50 })));
  const initialPageRequests = requestedPages.filter(request => request.offset === 0).length;
  expect(initialPageRequests).toBeGreaterThanOrEqual(1);
  expect(initialPageRequests).toBeLessThanOrEqual(2);
  expect(requestedPages.filter(request => request.offset !== 0)).toHaveLength(19);
});

test("staff attendance bulk marking submits only unmarked staff on the current page", async ({ page }) => {
 const all=Array.from({length:51},(_,index)=>({
  id:null as number|null,school_id:10,staff_principal_id:700+index,
  employee_code:"EMP-PAGE-"+String(index+1).padStart(3,"0"),
  full_name:"Page Staff "+String(index+1).padStart(3,"0"),designation:"Teacher",
  attendance_date:"",status:null as string|null,
 }));
 let submittedEntries:Array<{staff_principal_id:number;status:string}>=[];
 await signInAndOpenStaff(page,[],undefined,["users.read","staff.attendance.read","staff.attendance.mark"]);
 await page.route("**/api/school/staff-attendance**",async route=>{
  const request=route.request();const url=new URL(request.url());
  if(request.method()==="GET"){
   for(const item of all)item.attendance_date=url.searchParams.get("date")??"";
   const limit=Number(url.searchParams.get("limit")??50),offset=Number(url.searchParams.get("offset")??0);
   await route.fulfill({json:{date:url.searchParams.get("date"),data:all.slice(offset,offset+limit),pagination:{limit,offset,total:all.length}}});return;
  }
  if(request.method()==="POST"&&url.pathname.endsWith("/bulk")){
   const body=request.postDataJSON() as {entries:Array<{staff_principal_id:number;status:string}>};
   submittedEntries=body.entries;
   for(const entry of body.entries){const item=all.find(row=>row.staff_principal_id===entry.staff_principal_id);if(item){item.id=900+entry.staff_principal_id;item.status=entry.status;}}
   await route.fulfill({status:201,json:{created:body.entries.length}});return;
  }
  await route.fulfill({status:404,json:{message:"Unexpected attendance request"}});
 });
 await page.getByRole("button",{name:"Attendance",exact:true}).click();
 await switchStaffAttendanceView(page, "daily");
 await expect(page.getByText("Showing 1–50 of 51 staff matching filters")).toBeVisible();
 await page.getByRole("button",{name:"Bulk status Present"}).click();
 expect(submittedEntries).toHaveLength(0);
 await page.getByRole("button",{name:"Submit"}).click();
 const dialog=page.getByRole("dialog",{name:"Confirm bulk staff attendance"});
 await expect(dialog).toContainText("50 unmarked staff on this page");
 await dialog.getByRole("button",{name:"Mark 50 staff"}).click();
 await expect.poll(()=>submittedEntries.length).toBe(50);
 expect(submittedEntries.map(item=>item.staff_principal_id)).toEqual(Array.from({length:50},(_,index)=>700+index));
 expect(submittedEntries.every(item=>item.status==="present")).toBe(true);
});

test("staff attendance workspace remains usable on mobile, tablet and desktop", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [
    { id: 1, principal_id: 521, school_id: 10, username: "attendance.responsive", employee_code: "EMP-RESP-ATT-01", full_name: "Responsive Attendance Teacher", designation: "Science Teacher", employment_status: "active", profile_complete: true, status: "active", must_change_password: false },
    { id: 2, principal_id: 522, school_id: 10, username: "attendance.responsive2", employee_code: "EMP-RESP-ATT-02", full_name: "Second Attendance Teacher", designation: "English Teacher", employment_status: "active", profile_complete: true, status: "active", must_change_password: false },
  ];
  await signInAndOpenStaff(page, rows, undefined, [
    "users.read", "staff.attendance.read", "staff.attendance.mark",
  ]);
  await page.route("**/api/school/staff-attendance?*", async route => {
    const url = new URL(route.request().url());
    const all = rows.map(row => ({
      id: null, school_id: 10, staff_principal_id: row.principal_id,
      employee_code: row.employee_code, full_name: row.full_name, designation: row.designation,
      attendance_date: url.searchParams.get("date"), status: null,
    }));
    const search = (url.searchParams.get("search") ?? "").toLocaleLowerCase();
    const filtered = all.filter(item => !search || [item.full_name, item.employee_code, item.designation].some(value => value.toLocaleLowerCase().includes(search)));
    const limit = Number(url.searchParams.get("limit") ?? 50);
    const offset = Number(url.searchParams.get("offset") ?? 0);
    await route.fulfill({ json: { date: url.searchParams.get("date"), data: filtered.slice(offset, offset + limit), pagination: { limit, offset, total: filtered.length } } });
  });
  await page.getByRole("button", { name: "Attendance", exact: true }).click();
  await switchStaffAttendanceView(page, "daily");
  const workspace = page.locator(".staff-attendance-panel");
  await expect(workspace.getByRole("heading", { name: "Staff attendance" })).toBeVisible();
  const tableWrap = workspace.locator(".staff-attendance-table-wrap");
  await expect(tableWrap).toBeVisible();

  for (const viewport of [
    { width: 320, height: 720 },
    { width: 360, height: 800 },
    { width: 390, height: 844 },
    { width: 768, height: 900 },
    { width: 1280, height: 900 },
  ]) {
    await page.setViewportSize({ width: viewport.width, height: viewport.height });
    await expect.poll(() => page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
    await expect(workspace.getByLabel("Search staff attendance")).toBeVisible();
    await expect(workspace.getByLabel("Filter staff attendance status")).toBeVisible();
    await expect(workspace.getByRole("group", { name: "Attendance status for Responsive Attendance Teacher" })).toBeVisible();
    await expect(tableWrap).toHaveCSS("overflow-x", "auto");
    if (viewport.width <= 768) {
      await expect.poll(() => tableWrap.evaluate(element => element.scrollWidth > element.clientWidth)).toBe(true);
    } else {
      await expect.poll(() => tableWrap.evaluate(element => element.scrollWidth <= element.clientWidth)).toBe(true);
    }
  }
  await workspace.getByLabel("Search staff attendance").fill("Second Attendance");
  await expect(workspace.getByRole("row").filter({ hasText: "Second Attendance Teacher" })).toBeVisible();
  await expect(workspace.getByRole("row").filter({ hasText: "Responsive Attendance Teacher" })).toHaveCount(0);
});

test("staff monthly attendance summary remains contained and readable across viewports", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 531, school_id: 10, username: "attendance.monthlyresponsive",
    employee_code: "EMP-MONTH-RESP-01", full_name: "Monthly Responsive Teacher", designation: "Teacher",
    employment_status: "active", profile_complete: true, status: "active", must_change_password: false,
  }];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.attendance.read"]);
  await page.route("**/api/school/staff-attendance/month?*", async route => {
    const url = new URL(route.request().url());
    const limit = Number(url.searchParams.get("limit") ?? 50);
    const offset = Number(url.searchParams.get("offset") ?? 0);
    const data = [{
      staff_principal_id: 531, employee_code: "EMP-MONTH-RESP-01", full_name: "Monthly Responsive Teacher",
      designation: "Teacher", present_days: 18, absent_days: 1, late_days: 2, half_days: 0, leave_days: 0, records: [],
    }];
    await route.fulfill({ json: { month: url.searchParams.get("month"), data: data.slice(offset, offset + limit), pagination: { limit, offset, total: data.length } } });
  });
  await page.getByRole("button", { name: "Attendance", exact: true }).click();
  await switchStaffAttendanceView(page, "daily");
  const workspace = page.locator(".staff-attendance-panel");
  await page.getByRole("button", { name: "Attendance", exact: true }).click();
  await switchStaffAttendanceView(page, "monthly");
  await expect(workspace.getByRole("cell", { name: "Monthly Responsive Teacher" })).toBeVisible();
  const tableWrap = workspace.locator(".staff-attendance-table-wrap");
  for (const viewport of [
    { width: 320, height: 720 },
    { width: 360, height: 800 },
    { width: 390, height: 844 },
    { width: 768, height: 900 },
    { width: 1280, height: 900 },
  ]) {
    await page.setViewportSize({ width: viewport.width, height: viewport.height });
    await expect.poll(() => page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
    await expect(workspace.getByLabel("Attendance month")).toBeVisible();
    await expect(workspace.getByRole("button", { name: "Download complete monthly report" })).toBeVisible();
    const monthlyActions = workspace.locator(".staff-attendance-monthly-toolbar > button");
    await expect(monthlyActions.nth(0)).toHaveClass(/staff-attendance-monthly-download/);
    await expect(monthlyActions.nth(1)).toHaveClass(/staff-attendance-monthly-refresh/);
    await expect(tableWrap).toBeVisible();
    await expect.poll(() => tableWrap.evaluate(element => element.scrollWidth > element.clientWidth)).toBe(true);
  }
});

test("staff monthly summary renders compact day-by-day status cells and month-specific day columns", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 533, school_id: 10, username: "attendance.monthgrid",
    employee_code: "EMP-MONTH-GRID", full_name: "Monthly Grid Teacher", designation: "Teacher",
    employment_status: "active", profile_complete: true, status: "active", must_change_password: false,
  }];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.attendance.read", "staff.holidays.read"]);
  await page.route("**/api/school/holidays?*", async route => {
    const url = new URL(route.request().url());
    const from = url.searchParams.get("from") ?? "";
    await route.fulfill({ json: { data: from.endsWith("-11-01") ? [{ id: 91, holiday_date: "2026-11-05", name: "Foundation Day", is_active: true }] : [] } });
  });
  await page.route("**/api/school/staff-attendance/month?*", async route => {
    const url = new URL(route.request().url());
    const month = url.searchParams.get("month") ?? "2026-11";
    const records = [
      { id: 1, date: `${month}-01`, status: "present" },
      { id: 2, date: `${month}-02`, status: "absent" },
      { id: 3, date: `${month}-03`, status: "leave", leave_type_code: "CL", leave_duration_type: "full_day" },
      { id: 4, date: `${month}-04`, status: "half_day" },
      { id: 5, date: `${month}-06`, status: "present" },
    ];
    await route.fulfill({ json: { month, data: [{
      staff_principal_id: 533, employee_code: "EMP-MONTH-GRID", full_name: "Monthly Grid Teacher",
      designation: "Teacher", present_days: 2, absent_days: 1, late_days: 0, half_days: 1, leave_days: 1, records,
    }], pagination: { limit: 50, offset: 0, total: 1 } } });
  });
  await page.getByRole("button", { name: "Attendance", exact: true }).click();
  await switchStaffAttendanceView(page, "monthly");
  const workspace = page.locator(".staff-attendance-panel");
  await chooseMonthPickerValue(workspace, "Attendance month", "2026-11");
  const table = workspace.locator(".staff-attendance-monthly-table");
  await expect(table).toBeVisible();
  await expect(table.locator("thead tr").first().locator("th").nth(1)).toHaveAttribute("colspan", "30");
  await expect(table.locator("thead tr").nth(1).locator("th")).toHaveCount(37);
  await expect.poll(() => table.locator(".staff-attendance-monthly-day-heading").first().evaluate(element => element.getBoundingClientRect().width)).toBeGreaterThanOrEqual(27);
  await expect.poll(() => table.locator(".staff-attendance-monthly-total-heading").first().evaluate(element => element.getBoundingClientRect().width)).toBeGreaterThanOrEqual(60);
  await expect(table.locator(".staff-attendance-monthly-total-heading")).toHaveCount(7);
  for (const [day, status] of [[1, "E"], [2, "A"], [3, "L"], [4, "HD"], [6, "P"]] as const) {
    const cell = table.locator("tbody tr").locator("td").nth(day);
    await expect(cell.locator(".staff-attendance-monthly-status")).toHaveText(status);
  }
  await expect(table.locator("tbody tr").locator("td").nth(5).locator(".staff-attendance-monthly-status")).toHaveText("H");
  await expect(table.locator("tbody tr").locator("td").nth(8).locator(".staff-attendance-monthly-status")).toHaveText("S");
  await expect(table.locator("tbody tr").locator("td").nth(9).locator(".staff-attendance-monthly-status")).toHaveText("—");
  await expect(table.getByText("Monthly Grid Teacher")).toBeVisible();
  await expect(table.locator("tbody tr").locator("td").nth(31)).toContainText("20%");
  await expect(table.locator("tbody tr").locator("td").nth(32)).toContainText("20%");
  await expect(table.locator("tbody tr").locator("td").nth(35)).toContainText("1");
  await expect(table.locator("tbody tr").locator("td").nth(36)).toContainText("1");
  await expect(table.locator("tbody tr").locator("td").nth(37)).toContainText("5");
  await expect(table.locator("tbody tr details")).toHaveCount(0);
  const legendToggle = workspace.getByRole("group", { name: "Attendance status legend" });
  await expect(legendToggle).toHaveCount(0);
  const legendDisclosure = workspace.locator(".staff-attendance-monthly-legend-popover");
  const legendButton = legendDisclosure.locator('summary[aria-label="Show attendance codes"]');
  await expect(legendButton).toBeVisible();
  await expect(legendDisclosure).not.toHaveAttribute("open", "");
  await legendButton.click();
  const legend = workspace.getByLabel("Attendance status legend");
  await expect(legend).toBeVisible();
  for (const label of ["Present", "Absent", "Leave", "Half day", "Exceptional attendance", "School holiday", "Sunday", "Not recorded"]) {
    await expect(legend).toContainText(label);
  }
  await expect(legend).toContainText("Percentages are calculated from recorded attendance days");
  await expect(legend).not.toContainText("Legacy late");
  await expect(legendDisclosure).toHaveAttribute("open", "");

  await page.locator("body").click({ position: { x: 8, y: 8 } });
  await expect(legendDisclosure).not.toHaveAttribute("open", "");
  await legendButton.click();
  await expect(legend).toBeVisible();
  await page.locator("body").press("Escape");
  await expect(legendDisclosure).not.toHaveAttribute("open", "");

  const monthPicker = workspace.getByRole("button", { name: "Attendance month" });
  await expect(monthPicker).toHaveText("Nov 2026");
  await monthPicker.click();
  await expect(workspace.getByRole("group", { name: "Months" })).toBeVisible();
  await expect(workspace.getByRole("grid")).toHaveCount(0);
  await expect(workspace.getByRole("button", { name: "Today" })).toHaveCount(0);
  await workspace.getByRole("button", { name: "Choose month" }).click();
  await workspace.getByRole("button", { name: "Feb", exact: true }).click();
  await expect(monthPicker).toHaveText("Feb 2026");
  await expect(table.locator("thead tr").first().locator("th").nth(1)).toHaveAttribute("colspan", "28");
  await expect(table.locator("thead tr").nth(1).locator("th")).toHaveCount(35);
  await monthPicker.click();
  await workspace.getByRole("button", { name: "Choose year" }).click();
  await workspace.getByRole("button", { name: "2025", exact: true }).click();
  await expect(workspace.getByRole("group", { name: "Months" })).toBeVisible();
  await workspace.getByRole("button", { name: "Feb", exact: true }).click();
  await expect(monthPicker).toHaveText("Feb 2025");
  await expect(table.locator("thead tr").first().locator("th").nth(1)).toHaveAttribute("colspan", "28");
});

test("staff attendance month picker enforces supported month boundaries", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 532, school_id: 10, username: "attendance.invalidmonth",
    employee_code: "EMP-MONTH-INVALID", full_name: "Invalid Month Teacher", designation: "Teacher",
    employment_status: "active", profile_complete: true, status: "active", must_change_password: false,
  }];
  let monthlyRequests = 0;
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.attendance.read"]);
  await page.route("**/api/school/staff-attendance/month?*", async route => {
    monthlyRequests += 1;
    const url = new URL(route.request().url());
    const limit = Number(url.searchParams.get("limit") ?? 50);
    const offset = Number(url.searchParams.get("offset") ?? 0);
    const data = [{
      staff_principal_id: 532, employee_code: "EMP-MONTH-INVALID", full_name: "Invalid Month Teacher",
      designation: "Teacher", present_days: 18, absent_days: 0, late_days: 0, half_days: 0, records: [],
    }];
    await route.fulfill({ json: { month: url.searchParams.get("month"), data: data.slice(offset, offset + limit), pagination: { limit, offset, total: data.length } } });
  });
  await page.getByRole("button", { name: "Attendance", exact: true }).click();
  await switchStaffAttendanceView(page, "monthly");
  const workspace = page.locator(".staff-attendance-panel");
  await expect(workspace.getByRole("cell", { name: "Invalid Month Teacher" })).toBeVisible();
  await expect.poll(() => monthlyRequests).toBe(1);

  const monthPicker = workspace.getByLabel("Attendance month");
  await monthPicker.click();
  const calendar = workspace.getByRole("dialog", { name: "Choose attendance month" });
  await calendar.getByRole("button", { name: "Choose year" }).click();
  await expect(calendar.getByRole("button", { name: "2027", exact: true })).toBeDisabled();
  await calendar.getByRole("button", { name: "Previous decade" }).click();
  await calendar.getByRole("button", { name: "Previous decade" }).click();
  await expect(calendar.getByRole("button", { name: "2000", exact: true })).toBeEnabled();
  await expect(calendar.getByRole("button", { name: "Previous decade" })).toBeDisabled();
  expect(monthlyRequests).toBe(1);
});

test("staff monthly calendar context renders every approved leave record responsively with only required page requests", async ({ page }) => {
  await signInAndOpenStaff(page, [], undefined, [
    "staff.attendance.read", "staff.leave.read", "staff.holidays.read",
  ]);
  const leaveRequests: Array<{ page: number; pageSize: number; from: string | null; to: string | null }> = [];
  const approvedLeaves = Array.from({ length: 120 }, (_, index) => ({
    id: 7000 + index,
    staff_principal_id: 8000 + index,
    staff_name: `Calendar Context Staff ${String(index + 1).padStart(3, "0")}`,
    leave_type_name: index % 2 === 0 ? "Sick / Medical Leave" : "Duty Leave",
    start_date: "2026-11-10",
    end_date: "2026-11-10",
    status: "approved",
  }));
  await page.route("**/api/school/staff-attendance/month?*", async route => {
    const url = new URL(route.request().url());
    const limit = Number(url.searchParams.get("limit") ?? 50);
    const offset = Number(url.searchParams.get("offset") ?? 0);
    await route.fulfill({ json: { month: url.searchParams.get("month"), data: [], pagination: { limit, offset, total: 0 } } });
  });
  await page.route("**/api/school/staff-leave/requests?*", async route => {
    const url = new URL(route.request().url());
    const pageNumber = Number(url.searchParams.get("page") ?? 1);
    const pageSize = Number(url.searchParams.get("page_size") ?? 100);
    const from = url.searchParams.get("from_date");
    const to = url.searchParams.get("to_date");
    // Daily Register has a separate on_date context query; count only Monthly Summary range requests here.
    if (from === "2026-11-01" && to === "2026-11-30") {
      leaveRequests.push({ page: pageNumber, pageSize, from, to });
    }
    await route.fulfill({
      json: {
        data: approvedLeaves.slice((pageNumber - 1) * pageSize, pageNumber * pageSize),
        pagination: { page: pageNumber, page_size: pageSize, total: approvedLeaves.length },
      },
    });
  });
  await page.route("**/api/school/holidays?*", async route => {
    await route.fulfill({ json: { data: [] } });
  });

  await page.getByRole("button", { name: "Attendance", exact: true }).click();
  await switchStaffAttendanceView(page, "monthly");
  const workspace = page.locator(".staff-attendance-panel");
  await chooseMonthPickerValue(workspace, "Attendance month", "2026-11");
  const context = workspace.getByRole("region", { name: "Monthly leave and holiday context" });
  await expect(context.getByText("Calendar Context Staff 001")).toBeVisible();
  await expect(context.getByText("Calendar Context Staff 120")).toBeVisible();
  await expect(context.locator(".staff-attendance-calendar-context-list li time").first()).toHaveText("10-11-2026");
  await expect(context.locator(".staff-attendance-calendar-context-list li time").first()).not.toHaveText("2026-11-10");
  await expect(context.locator(".staff-attendance-calendar-context-list li")).toHaveCount(120);
  await expect.poll(() => leaveRequests.length).toBe(2);
  expect(leaveRequests.map(item => item.page)).toEqual([1, 2]);
  expect(leaveRequests.every(item => item.pageSize === 100)).toBe(true);
  expect(leaveRequests[0].from).toBe(leaveRequests[1].from);
  expect(leaveRequests[0].to).toBe(leaveRequests[1].to);

  for (const viewport of [
    { width: 320, height: 720 },
    { width: 390, height: 844 },
    { width: 768, height: 900 },
    { width: 1280, height: 900 },
  ]) {
    await page.setViewportSize({ width: viewport.width, height: viewport.height });
    await expect.poll(() => page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
    await expect(context.getByText("Calendar Context Staff 120")).toBeVisible();
  }
});

test("staff monthly calendar context shows clear empty states when no approved leave or holidays exist", async ({ page }) => {
  await signInAndOpenStaff(page, [], undefined, [
    "staff.attendance.read", "staff.leave.read", "staff.holidays.read",
  ]);
  await page.route("**/api/school/staff-attendance/month?*", async route => {
    const url = new URL(route.request().url());
    const limit = Number(url.searchParams.get("limit") ?? 50);
    const offset = Number(url.searchParams.get("offset") ?? 0);
    await route.fulfill({ json: { month: url.searchParams.get("month"), data: [], pagination: { limit, offset, total: 0 } } });
  });
  await page.route("**/api/school/staff-leave/requests?*", async route => {
    const url = new URL(route.request().url());
    const pageNumber = Number(url.searchParams.get("page") ?? 1);
    const pageSize = Number(url.searchParams.get("page_size") ?? 100);
    await route.fulfill({ json: { data: [], pagination: { page: pageNumber, page_size: pageSize, total: 0 } } });
  });
  await page.route("**/api/school/holidays?*", async route => {
    await route.fulfill({ json: { data: [] } });
  });

  await page.getByRole("button", { name: "Attendance", exact: true }).click();
  await switchStaffAttendanceView(page, "monthly");
  const context = page.getByRole("region", { name: "Monthly leave and holiday context" });
  await expect(context.getByText("No approved leave overlaps this month.", { exact: true })).toBeVisible();
  await expect(context.getByText("No active school holidays in this month.", { exact: true })).toBeVisible();
  await expect(context.locator(".staff-attendance-calendar-context-list li")).toHaveCount(0);
  await expect(context.getByText("Loading approved leave…", { exact: true })).toHaveCount(0);
  await expect(context.getByText("Loading school holidays…", { exact: true })).toHaveCount(0);
  await expect(context.getByText("Approved leave context could not be loaded. Attendance totals remain unchanged.", { exact: true })).toHaveCount(0);
  await expect(context.getByText("School holiday context could not be loaded.", { exact: true })).toHaveCount(0);
});

test("staff attendance monthly context uses the selected month boundaries", async ({ page }) => {
  await signInAndOpenStaff(page, [], undefined, [
    "staff.attendance.read", "staff.leave.read", "staff.holidays.read",
  ]);
  // This test deliberately browses February/March 2025. Provide a matching
  // school-configured Academic Year so holiday context is fetched for those dates.
  await page.route("**/api/school/holidays/academic-years", async route => {
    await route.fulfill({ json: { data: [{
      id: 2025, name: "Custom 2025", starts_on: "2025-01-01", ends_on: "2025-12-31",
      status: "active", is_current: false,
    }] } });
  });
  const requested: string[] = [];
  let leaveTypeRequests = 0;
  await page.route("**/api/school/staff-leave/types", async route => {
    leaveTypeRequests += 1;
    await route.fulfill({ json: { data: [] } });
  });
  await page.route("**/api/school/staff-attendance/month?*", async route => {
    const url = new URL(route.request().url());
    if (url.searchParams.get("month") === "2025-02") requested.push("attendance:" + url.searchParams.get("month"));
    const limit = Number(url.searchParams.get("limit") ?? 50);
    const offset = Number(url.searchParams.get("offset") ?? 0);
    await route.fulfill({ json: { month: url.searchParams.get("month"), data: [], pagination: { limit, offset, total: 0 } } });
  });
  await page.route("**/api/school/staff-leave/requests?*", async route => {
    const url = new URL(route.request().url());
    if (url.searchParams.get("from_date") === "2025-02-01") {
      requested.push("leave:" + url.searchParams.get("from_date") + ":" + url.searchParams.get("to_date"));
    }
    const page = Number(url.searchParams.get("page") ?? 1);
    const pageSize = Number(url.searchParams.get("page_size") ?? 100);
    await route.fulfill({ json: { data: [], pagination: { page, page_size: pageSize, total: 0 } } });
  });
  await page.route("**/api/school/holidays?*", async route => {
    const url = new URL(route.request().url());
    if (url.searchParams.get("from") === "2025-02-01") {
      requested.push("holiday:" + url.searchParams.get("from") + ":" + url.searchParams.get("to"));
    }
    await route.fulfill({ json: { data: [] } });
  });
  await page.getByRole("button", { name: "Attendance", exact: true }).click();
  await expect.poll(() => leaveTypeRequests).toBeGreaterThan(0);
  const dailyLeaveTypeRequestCount = leaveTypeRequests;
  await switchStaffAttendanceView(page, "monthly");
  const workspace = page.locator(".staff-attendance-panel");
  const monthPicker = workspace.getByLabel("Attendance month");
  await monthPicker.click();
  const calendar = workspace.getByRole("dialog", { name: "Choose attendance month" });
  await calendar.getByRole("button", { name: "Choose year" }).click();
  await calendar.getByRole("button", { name: "2025", exact: true }).click();
  await calendar.getByRole("button", { name: "Feb", exact: true }).click();

  await expect.poll(() => requested.length).toBe(3);
  expect(requested).toContain("attendance:2025-02");
  expect(requested).toContain("leave:2025-02-01:2025-02-28");
  expect(requested).toContain("holiday:2025-02-01:2025-02-28");
  expect(leaveTypeRequests).toBe(dailyLeaveTypeRequestCount);
});


test("staff monthly calendar context shows loading states until leave and holiday data arrives", async ({ page }) => {
  await signInAndOpenStaff(page, [], undefined, [
    "staff.attendance.read", "staff.leave.read", "staff.holidays.read",
  ]);
  let releaseContext!: () => void;
  const contextGate = new Promise<void>(resolve => { releaseContext = resolve; });
  let leaveRequested = false;
  let holidayRequested = false;

  await page.route("**/api/school/staff-attendance/month?*", async route => {
    const url = new URL(route.request().url());
    const limit = Number(url.searchParams.get("limit") ?? 50);
    const offset = Number(url.searchParams.get("offset") ?? 0);
    await route.fulfill({ json: { month: url.searchParams.get("month"), data: [], pagination: { limit, offset, total: 0 } } });
  });
  await page.route("**/api/school/staff-leave/requests?*", async route => {
    const url = new URL(route.request().url());
    if (url.searchParams.has("from_date")) {
      leaveRequested = true;
      await contextGate;
      const from = url.searchParams.get("from_date")!;
      await route.fulfill({
        json: {
          data: [{
            id: 9101, staff_principal_id: 910, staff_name: "Loading Context Teacher",
            leave_type_name: "Casual Leave", start_date: from, end_date: from, status: "approved",
          }],
          pagination: { page: 1, page_size: 100, total: 1 },
        },
      });
      return;
    }
    await route.fulfill({ json: { data: [], pagination: { page: 1, page_size: 100, total: 0 } } });
  });
  await page.route("**/api/school/holidays?*", async route => {
    holidayRequested = true;
    await contextGate;
    const url = new URL(route.request().url());
    const from = url.searchParams.get("from") ?? "2026-11-01";
    await route.fulfill({ json: { data: [{
      id: 9102, holiday_date: from, name: "Loading Context Holiday", is_active: true,
    }] } });
  });

  await page.getByRole("button", { name: "Attendance", exact: true }).click();
  await switchStaffAttendanceView(page, "monthly");
  const context = page.getByRole("region", { name: "Monthly leave and holiday context" });
  await expect.poll(() => leaveRequested && holidayRequested).toBe(true);
  await expect(context.getByText("Loading approved leave…", { exact: true })).toBeVisible();
  await expect(context.getByText("Loading school holidays…", { exact: true })).toBeVisible();
  await expect(context.getByText("Loading Context Teacher")).toHaveCount(0);
  await expect(context.getByText("Loading Context Holiday")).toHaveCount(0);

  releaseContext();
  await expect(context.getByText("Loading Context Teacher", { exact: true })).toBeVisible();
  await expect(context.getByText("Loading Context Holiday", { exact: true })).toBeVisible();
  await expect(context.getByText("Loading approved leave…", { exact: true })).toHaveCount(0);
  await expect(context.getByText("Loading school holidays…", { exact: true })).toHaveCount(0);
});


test("staff monthly calendar context isolates approved leave API errors from holidays and attendance totals", async ({ page }) => {
  await signInAndOpenStaff(page, [], undefined, [
    "staff.attendance.read", "staff.leave.read", "staff.holidays.read",
  ]);
  await page.route("**/api/school/staff-attendance/month?*", async route => {
    const url = new URL(route.request().url());
    const limit = Number(url.searchParams.get("limit") ?? 50);
    const offset = Number(url.searchParams.get("offset") ?? 0);
    await route.fulfill({
      json: {
        month: url.searchParams.get("month"),
        data: [{
          staff_principal_id: 911, employee_code: "EMP-CONTEXT-ERROR", full_name: "Context Error Teacher",
          designation: "Teacher", present_days: 4, absent_days: 1, late_days: 0, half_days: 0,
          leave_days: 0, records: [],
        }],
        pagination: { limit, offset, total: 1 },
      },
    });
  });
  await page.route("**/api/school/staff-leave/requests?*", async route => {
    const url = new URL(route.request().url());
    if (url.searchParams.has("from_date")) {
      await route.fulfill({ status: 500, json: { message: "Leave context unavailable" } });
      return;
    }
    await route.fulfill({ json: { data: [], pagination: { page: 1, page_size: 100, total: 0 } } });
  });
  await page.route("**/api/school/holidays?*", async route => {
    const url = new URL(route.request().url());
    await route.fulfill({ json: { data: [{
      id: 9111, holiday_date: url.searchParams.get("from") ?? "2026-11-01",
      name: "Holiday Still Available", is_active: true,
    }] } });
  });

  await page.getByRole("button", { name: "Attendance", exact: true }).click();
  await switchStaffAttendanceView(page, "monthly");
  const workspace = page.locator(".staff-attendance-panel");
  const context = workspace.getByRole("region", { name: "Monthly leave and holiday context" });
  await expect(context.getByText("Approved leave context could not be loaded. Attendance totals remain unchanged.", { exact: true })).toBeVisible({ timeout: 20000 });
  await expect(context.getByText("Holiday Still Available", { exact: true })).toBeVisible();
  await expect(context.getByText("School holiday context could not be loaded.", { exact: true })).toHaveCount(0);
  await expect(workspace.getByRole("cell", { name: "Context Error Teacher" })).toBeVisible();
  await expect(workspace.locator(".staff-attendance-monthly-total-cell").last()).toHaveText("5");
});

test("staff monthly calendar context isolates holiday API errors from approved leave and attendance totals", async ({ page }) => {
  await signInAndOpenStaff(page, [], undefined, [
    "staff.attendance.read", "staff.leave.read", "staff.holidays.read",
  ]);
  await page.route("**/api/school/staff-attendance/month?*", async route => {
    const url = new URL(route.request().url());
    const limit = Number(url.searchParams.get("limit") ?? 50);
    const offset = Number(url.searchParams.get("offset") ?? 0);
    await route.fulfill({
      json: {
        month: url.searchParams.get("month"),
        data: [{
          staff_principal_id: 912, employee_code: "EMP-HOLIDAY-ERROR", full_name: "Holiday Error Teacher",
          designation: "Teacher", present_days: 4, absent_days: 1, late_days: 0, half_days: 0,
          leave_days: 0, records: [],
        }],
        pagination: { limit, offset, total: 1 },
      },
    });
  });
  await page.route("**/api/school/staff-leave/requests?*", async route => {
    const url = new URL(route.request().url());
    if (url.searchParams.has("from_date")) {
      await route.fulfill({
        json: {
          data: [{
            id: 9121, staff_principal_id: 912, staff_name: "Leave Still Available",
            leave_type_name: "Casual Leave", start_date: "2026-11-12", end_date: "2026-11-12", status: "approved",
          }],
          pagination: { page: 1, page_size: 100, total: 1 },
        },
      });
      return;
    }
    await route.fulfill({ json: { data: [], pagination: { page: 1, page_size: 100, total: 0 } } });
  });
  await page.route("**/api/school/holidays?*", async route => {
    await route.fulfill({ status: 500, json: { message: "Holiday context unavailable" } });
  });

  await page.getByRole("button", { name: "Attendance", exact: true }).click();
  await switchStaffAttendanceView(page, "monthly");
  const workspace = page.locator(".staff-attendance-panel");
  const context = workspace.getByRole("region", { name: "Monthly leave and holiday context" });
  await expect(context.getByText("School holiday context could not be loaded.", { exact: true })).toBeVisible({ timeout: 20000 });
  await expect(context.getByText("Leave Still Available", { exact: true })).toBeVisible();
  await expect(context.getByText("Approved leave context could not be loaded. Attendance totals remain unchanged.", { exact: true })).toHaveCount(0);
  await expect(workspace.getByRole("cell", { name: "Holiday Error Teacher" })).toBeVisible();
  await expect(workspace.locator(".staff-attendance-monthly-total-cell").last()).toHaveText("5");
});

test("staff monthly calendar context reports both context failures without hiding monthly attendance", async ({ page }) => {
  await signInAndOpenStaff(page, [], undefined, [
    "staff.attendance.read", "staff.leave.read", "staff.holidays.read",
  ]);
  await page.route("**/api/school/staff-attendance/month?*", async route => {
    const url = new URL(route.request().url());
    const limit = Number(url.searchParams.get("limit") ?? 50);
    const offset = Number(url.searchParams.get("offset") ?? 0);
    await route.fulfill({
      json: {
        month: url.searchParams.get("month"),
        data: [{
          staff_principal_id: 913, employee_code: "EMP-BOTH-ERROR", full_name: "Both Error Teacher",
          designation: "Teacher", present_days: 4, absent_days: 1, late_days: 0, half_days: 0,
          leave_days: 0, records: [],
        }],
        pagination: { limit, offset, total: 1 },
      },
    });
  });
  await page.route("**/api/school/staff-leave/requests?*", async route => {
    const url = new URL(route.request().url());
    if (url.searchParams.has("from_date")) {
      await route.fulfill({ status: 500, json: { message: "Leave context unavailable" } });
      return;
    }
    await route.fulfill({ json: { data: [], pagination: { page: 1, page_size: 100, total: 0 } } });
  });
  await page.route("**/api/school/holidays?*", async route => {
    await route.fulfill({ status: 500, json: { message: "Holiday context unavailable" } });
  });

  await page.getByRole("button", { name: "Attendance", exact: true }).click();
  await switchStaffAttendanceView(page, "monthly");
  const workspace = page.locator(".staff-attendance-panel");
  const context = workspace.getByRole("region", { name: "Monthly leave and holiday context" });
  await expect(context.getByText("Approved leave context could not be loaded. Attendance totals remain unchanged.", { exact: true })).toBeVisible({ timeout: 20000 });
  await expect(context.getByText("School holiday context could not be loaded.", { exact: true })).toBeVisible({ timeout: 20000 });
  await expect(context.locator(".staff-attendance-calendar-context-list li")).toHaveCount(0);
  await expect(workspace.getByRole("cell", { name: "Both Error Teacher" })).toBeVisible();
  await expect(workspace.locator(".staff-attendance-monthly-total-cell").last()).toHaveText("5");
});


test("staff monthly calendar context refreshes to the newly selected month without showing stale records", async ({ page }) => {
  await signInAndOpenStaff(page, [], undefined, [
    "staff.attendance.read", "staff.leave.read", "staff.holidays.read",
  ]);
  // This test deliberately browses February/March 2025. Provide a matching
  // school-configured Academic Year so holiday context is fetched for those dates.
  await page.route("**/api/school/holidays/academic-years", async route => {
    await route.fulfill({ json: { data: [{
      id: 2025, name: "Custom 2025", starts_on: "2025-01-01", ends_on: "2025-12-31",
      status: "active", is_current: false,
    }] } });
  });
  const requested: string[] = [];
  await page.route("**/api/school/staff-attendance/month?*", async route => {
    const url = new URL(route.request().url());
    const limit = Number(url.searchParams.get("limit") ?? 50);
    const offset = Number(url.searchParams.get("offset") ?? 0);
    await route.fulfill({ json: { month: url.searchParams.get("month"), data: [], pagination: { limit, offset, total: 0 } } });
  });
  await page.route("**/api/school/staff-leave/requests?*", async route => {
    const url = new URL(route.request().url());
    const from = url.searchParams.get("from_date");
    const to = url.searchParams.get("to_date");
    if (from) {
      requested.push("leave:" + from + ":" + to);
      const monthName = from === "2025-02-01" ? "February Context Teacher" : from === "2025-03-01" ? "March Context Teacher" : "Other Month Context Teacher";
      await route.fulfill({
        json: {
          data: [{
            id: from === "2025-02-01" ? 9201 : from === "2025-03-01" ? 9202 : 9203,
            staff_principal_id: 920, staff_name: monthName, leave_type_name: "Casual Leave",
            start_date: from, end_date: from, status: "approved",
          }],
          pagination: { page: 1, page_size: 100, total: 1 },
        },
      });
      return;
    }
    await route.fulfill({ json: { data: [], pagination: { page: 1, page_size: 100, total: 0 } } });
  });
  await page.route("**/api/school/holidays?*", async route => {
    const url = new URL(route.request().url());
    const from = url.searchParams.get("from") ?? "";
    requested.push("holiday:" + from + ":" + (url.searchParams.get("to") ?? ""));
    const name = from === "2025-02-01" ? "February Context Holiday" : from === "2025-03-01" ? "March Context Holiday" : "Other Month Context Holiday";
    await route.fulfill({ json: { data: [{
      id: from === "2025-02-01" ? 9211 : from === "2025-03-01" ? 9212 : 9213,
      holiday_date: from, name, is_active: true,
    }] } });
  });

  await page.getByRole("button", { name: "Attendance", exact: true }).click();
  await switchStaffAttendanceView(page, "monthly");
  const workspace = page.locator(".staff-attendance-panel");
  const context = workspace.getByRole("region", { name: "Monthly leave and holiday context" });
  const monthPicker = workspace.getByLabel("Attendance month");

  await monthPicker.click();
  let calendar = workspace.getByRole("dialog", { name: "Choose attendance month" });
  await calendar.getByRole("button", { name: "Choose year" }).click();
  await calendar.getByRole("button", { name: "2025", exact: true }).click();
  await calendar.getByRole("button", { name: "Feb", exact: true }).click();
  await expect(context.getByText("February Context Teacher", { exact: true })).toBeVisible();
  await expect(context.getByText("February Context Holiday", { exact: true })).toBeVisible();

  await monthPicker.click();
  calendar = workspace.getByRole("dialog", { name: "Choose attendance month" });
  await calendar.getByRole("button", { name: "Choose year" }).click();
  await calendar.getByRole("button", { name: "2025", exact: true }).click();
  await calendar.getByRole("button", { name: "Mar", exact: true }).click();

  await expect(context.getByText("March Context Teacher", { exact: true })).toBeVisible();
  await expect(context.getByText("March Context Holiday", { exact: true })).toBeVisible();
  await expect(context.getByText("February Context Teacher", { exact: true })).toHaveCount(0);
  await expect(context.getByText("February Context Holiday", { exact: true })).toHaveCount(0);
  expect(requested).toContain("leave:2025-02-01:2025-02-28");
  expect(requested).toContain("holiday:2025-02-01:2025-02-28");
  expect(requested).toContain("leave:2025-03-01:2025-03-31");
  expect(requested).toContain("holiday:2025-03-01:2025-03-31");
});


test("staff monthly calendar context is hidden and makes no context requests without leave or holiday read permissions", async ({ page }) => {
  const requests: string[] = [];
  page.on("request", request => {
    if (request.url().includes("/api/school/staff-leave/requests") || request.url().includes("/api/school/holidays")) requests.push(request.url());
  });
  await signInAndOpenStaff(page, [], undefined, ["staff.attendance.read"]);
  await page.getByRole("button", { name: "Attendance", exact: true }).click();
  await switchStaffAttendanceView(page, "monthly");
  const workspace = page.locator(".staff-attendance-panel");
  await expect(workspace.getByRole("region", { name: "Monthly leave and holiday context" })).toHaveCount(0);
  await expect.poll(() => requests.length).toBe(0);
});

test("staff monthly calendar context shows only approved leave when holiday read permission is absent", async ({ page }) => {
  const requests: string[] = [];
  page.on("request", request => {
    if (request.url().includes("/api/school/staff-leave/requests") || request.url().includes("/api/school/holidays")) requests.push(request.url());
  });
  await signInAndOpenStaff(page, [], undefined, ["staff.attendance.read", "staff.leave.read"]);
  await page.route("**/api/school/staff-attendance/month?*", async route => {
    const url = new URL(route.request().url());
    const limit = Number(url.searchParams.get("limit") ?? 50);
    const offset = Number(url.searchParams.get("offset") ?? 0);
    await route.fulfill({ json: { month: url.searchParams.get("month"), data: [], pagination: { limit, offset, total: 0 } } });
  });
  await page.route("**/api/school/staff-leave/requests?*", async route => {
    const url = new URL(route.request().url());
    if (url.searchParams.has("from_date")) {
      await route.fulfill({
        json: {
          data: [{
            id: 9301, staff_principal_id: 930, staff_name: "Permission Scoped Teacher",
            leave_type_name: "Casual Leave", start_date: url.searchParams.get("from_date"),
            end_date: url.searchParams.get("from_date"), status: "approved",
          }],
          pagination: { page: 1, page_size: 100, total: 1 },
        },
      });
      return;
    }
    await route.fulfill({ json: { data: [], pagination: { page: 1, page_size: 100, total: 0 } } });
  });
  await page.getByRole("button", { name: "Attendance", exact: true }).click();
  await switchStaffAttendanceView(page, "monthly");
  const context = page.locator(".staff-attendance-panel").getByRole("region", { name: "Monthly leave and holiday context" });
  await expect(context.getByRole("heading", { name: "Approved leave" })).toBeVisible();
  await expect(context.getByText("Permission Scoped Teacher", { exact: true })).toBeVisible();
  await expect(context.getByRole("heading", { name: "School holidays" })).toHaveCount(0);
  await expect.poll(() => requests.some(url => url.includes("/api/school/holidays"))).toBe(false);
  expect(requests.some(url => url.includes("/api/school/staff-leave/requests") && new URL(url).searchParams.has("from_date"))).toBe(true);
});

test("staff monthly calendar context shows only holidays when leave read permission is absent", async ({ page }) => {
  const requests: string[] = [];
  page.on("request", request => {
    if (request.url().includes("/api/school/staff-leave/requests") || request.url().includes("/api/school/holidays")) requests.push(request.url());
  });
  await signInAndOpenStaff(page, [], undefined, ["staff.attendance.read", "staff.holidays.read"]);
  await page.route("**/api/school/staff-attendance/month?*", async route => {
    const url = new URL(route.request().url());
    const limit = Number(url.searchParams.get("limit") ?? 50);
    const offset = Number(url.searchParams.get("offset") ?? 0);
    await route.fulfill({ json: { month: url.searchParams.get("month"), data: [], pagination: { limit, offset, total: 0 } } });
  });
  await page.route("**/api/school/holidays?*", async route => {
    const url = new URL(route.request().url());
    await route.fulfill({ json: { data: [{
      id: 9302, holiday_date: url.searchParams.get("from") ?? "2026-11-01",
      name: "Permission Scoped Holiday", is_active: true,
    }] } });
  });
  await page.getByRole("button", { name: "Attendance", exact: true }).click();
  await switchStaffAttendanceView(page, "monthly");
  const context = page.locator(".staff-attendance-panel").getByRole("region", { name: "Monthly leave and holiday context" });
  await expect(context.getByRole("heading", { name: "School holidays" })).toBeVisible();
  await expect(context.getByText("Permission Scoped Holiday", { exact: true })).toBeVisible();
  await expect(context.getByRole("heading", { name: "Approved leave" })).toHaveCount(0);
  await expect.poll(() => requests.some(url => url.includes("/api/school/staff-leave/requests"))).toBe(false);
  expect(requests.some(url => url.includes("/api/school/holidays"))).toBe(true);
});

test("staff experience cannot be marked current while an end date is entered", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 616, school_id: 10, username: "teacher.current-experience",
    employee_code: "EMP-EXP-02", full_name: "Current Experience Teacher", designation: "Teacher",
    mobile_number: "9876543218", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false, created_at: "2026-04-01T00:00:00.000Z",
  }];
  const savedPayloads: Array<Record<string, unknown>> = [];
  const recordRows: Record<"qualifications" | "certifications" | "experience", Array<Record<string, unknown>>> = {
    qualifications: [], certifications: [], experience: [],
  };
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "users.create", "users.update"], async (collection, route) => {
    expect(collection).toBe("experience");
    const payload = route.request().postDataJSON() as Record<string, unknown>;
    savedPayloads.push(payload);
    const saved = {
      ...payload, id: 1, staff_principal_id: 616, verification_status: "pending",
      created_at: "2026-11-21T00:00:00.000Z", updated_at: "2026-11-21T00:00:00.000Z",
    };
    recordRows.experience.push(saved);
    await route.fulfill({ status: 201, json: { experience: saved } });
  }, undefined, recordRows);
  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.current-experience" }).click();
  const dialog = page.getByRole("dialog", { name: "Current Experience Teacher" });
  await dialog.getByRole("button", { name: "Qualifications & Experience" }).click();
  await dialog.getByRole("button", { name: "Add experience" }).click();
  await dialog.locator('input[name="employer_name"]').fill("Current School");
  await dialog.locator('input[name="record_designation"]').fill("Science Teacher");
  await chooseDatePickerValue(dialog, "Previous employment start date", "2020-04-01");
  await chooseDatePickerValue(dialog, "Previous employment end date", "2024-03-31");
  await dialog.locator('input[name="is_current"]').check();
  await dialog.getByRole("button", { name: "Save record" }).click();
  await expect(dialog.getByText("A current role cannot have an end date.")).toBeVisible();
  expect(savedPayloads).toHaveLength(0);
  await expect(dialog.locator('input[name="employer_name"]')).toHaveValue("Current School");
  await dialog.locator('input[name="is_current"]').uncheck();
  await dialog.getByRole("button", { name: "Save record" }).click();
  await expect(dialog.getByText("Current School")).toBeVisible();
  expect(savedPayloads).toHaveLength(1);
  expect(savedPayloads[0]).toMatchObject({ start_date: "2020-04-01", end_date: "2024-03-31", is_current: false });
});


test("staff current experience saves without an end date and remains marked current", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 617, school_id: 10, username: "teacher.current-role",
    employee_code: "EMP-EXP-03", full_name: "Current Role Teacher", designation: "Teacher",
    mobile_number: "9876543219", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false, created_at: "2026-04-01T00:00:00.000Z",
  }];
  const savedPayloads: Array<Record<string, unknown>> = [];
  const recordRows: Record<"qualifications" | "certifications" | "experience", Array<Record<string, unknown>>> = {
    qualifications: [], certifications: [], experience: [],
  };
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "users.create", "users.update"], async (collection, route) => {
    expect(collection).toBe("experience");
    const payload = route.request().postDataJSON() as Record<string, unknown>;
    savedPayloads.push(payload);
    const saved = {
      ...payload, id: 1, staff_principal_id: 617, verification_status: "pending",
      created_at: "2026-11-21T00:00:00.000Z", updated_at: "2026-11-21T00:00:00.000Z",
    };
    recordRows.experience.push(saved);
    await route.fulfill({ status: 201, json: { experience: saved } });
  }, undefined, recordRows);
  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.current-role" }).click();
  const dialog = page.getByRole("dialog", { name: "Current Role Teacher" });
  await dialog.getByRole("button", { name: "Qualifications & Experience" }).click();
  await dialog.getByRole("button", { name: "Add experience" }).click();
  await dialog.locator('input[name="employer_name"]').fill("Present School");
  await dialog.locator('input[name="record_designation"]').fill("Mathematics Teacher");
  await chooseDatePickerValue(dialog, "Previous employment start date", "2021-04-01");
  await dialog.locator('input[name="is_current"]').check();
  await expect(dialog.locator('input[name="end_date"]')).toHaveValue("");
  await dialog.getByRole("button", { name: "Save record" }).click();
  await expect(dialog.getByText("Present School")).toBeVisible();
  expect(savedPayloads).toHaveLength(1);
  expect(savedPayloads[0]).toMatchObject({ employer_name: "Present School", designation: "Mathematics Teacher", start_date: "2021-04-01", end_date: "", is_current: true });
  const experienceCard = dialog.locator(".staff-record-card").filter({ hasText: "Present School" });
  await expect(experienceCard).toContainText("Present");
});

test("staff qualification scores reject negatives and accept zero and the exact 100 percent boundary", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 618, school_id: 10, username: "teacher.score-boundaries",
    employee_code: "EMP-QUAL-03", full_name: "Score Boundary Teacher", designation: "Teacher",
    mobile_number: "9876543220", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false, created_at: "2026-04-01T00:00:00.000Z",
  }];
  const recordRows: Record<"qualifications" | "certifications" | "experience", Array<Record<string, unknown>>> = {
    qualifications: [], certifications: [], experience: [],
  };
  const submitted: Array<Record<string, unknown>> = [];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "users.create", "users.update"], async (collection, route) => {
    expect(collection).toBe("qualifications");
    const payload = route.request().postDataJSON() as Record<string, unknown>;
    submitted.push(payload);
    const saved = {
      ...payload, id: recordRows.qualifications.length + 1, staff_principal_id: 618,
      verification_status: "pending", created_at: "2026-11-21T00:00:00.000Z",
      updated_at: "2026-11-21T00:00:00.000Z",
    };
    recordRows.qualifications.push(saved);
    await route.fulfill({ status: 201, json: { qualification: saved } });
  }, undefined, recordRows);

  await page.getByRole("button", { name: /Staff Directory/ }).click();
  await page.getByRole("button", { name: "View profile for teacher.score-boundaries" }).click();
  const dialog = page.getByRole("dialog", { name: "Score Boundary Teacher" });
  await dialog.getByRole("button", { name: "Qualifications & Experience" }).click();

  await dialog.getByRole("button", { name: "Add qualification" }).click();
  await dialog.locator('input[name="qualification_name"]').fill("Bachelor of Science");
  await dialog.locator('input[name="institution"]').fill("State University");
  await dialog.locator('input[name="score"]').fill("-0.001");
  await dialog.locator('select[name="score_scale"]').selectOption("percentage");
  await dialog.getByRole("button", { name: "Save record" }).click();
  await expect(dialog.getByText("Enter a score from 0 to 99,999.999.")).toBeVisible();
  expect(submitted).toHaveLength(0);

  await dialog.locator('input[name="score"]').fill("0");
  await dialog.getByRole("button", { name: "Save record" }).click();
  await expect(dialog.getByText("Bachelor of Science")).toBeVisible();
  expect(submitted).toHaveLength(1);
  expect(submitted[0]).toMatchObject({ qualification_name: "Bachelor of Science", completion_year: null, score: 0, score_scale: "percentage" });

  await dialog.getByRole("button", { name: "Add qualification" }).click();
  await dialog.locator('input[name="qualification_name"]').fill("Master of Science");
  await dialog.locator('input[name="institution"]').fill("State University");
  await dialog.locator('input[name="score"]').fill("100.000");
  await dialog.locator('select[name="score_scale"]').selectOption("percentage");
  await dialog.getByRole("button", { name: "Save record" }).click();
  await expect(dialog.getByText("Master of Science")).toBeVisible();
  expect(submitted).toHaveLength(2);
  expect(submitted[1]).toMatchObject({ qualification_name: "Master of Science", completion_year: null, score: 100, score_scale: "percentage" });
});


test("staff leave request requires confirmation and protects unsaved form details", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 591, school_id: 10, username: "leave.confirm",
    employee_code: "EMP-LEAVE-CONFIRM", full_name: "Confirmation Teacher", designation: "Teacher",
    employment_status: "active", profile_complete: true, status: "active", must_change_password: false,
  }];
  let createAttempts = 0;
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.leave.read", "staff.leave.manage_requests"]);
  await page.route("**/api/school/staff-leave/requests", async route => {
    if (route.request().method() === "POST") createAttempts += 1;
    await route.fallback();
  });
  await page.getByRole("button", { name: "Leave", exact: true }).click();
  await page.getByRole("button", { name: "New request on behalf of staff", exact: true }).click();
  const employeeSearch = page.getByRole("combobox", { name: "Staff member" });
  await employeeSearch.fill("Confirmation Teacher");
  await page.getByRole("listbox", { name: "Staff members" }).getByRole("option", { name: /Confirmation Teacher/ }).click();
  await page.getByLabel("Leave type").click();
  await page.getByRole("option", { name: "Casual Leave", exact: true }).click();
  await chooseDatePickerValue(page, "Leave start date", schoolDateValue());
  await chooseDatePickerValue(page, "Leave end date", schoolDateValue());
  await page.getByLabel("Reason").fill("Confirm before sending");
  const requestForm = page.locator("form.staff-leave-form");
  await expect(requestForm.getByRole("button", { name: "Submit request", exact: true })).toHaveCount(1);
  await expect(requestForm.getByRole("button", { name: "Submit for approval", exact: true })).toHaveCount(0);
  await requestForm.getByRole("button", { name: "Submit request", exact: true }).click();

  const confirmation = page.getByRole("dialog", { name: "Submit leave request?" });
  await expect(confirmation).toContainText("Confirmation Teacher");
  await expect(confirmation).toContainText("Casual Leave");
  await expect(confirmation).toContainText("Your request will be sent to the school for approval.");
  await expect(confirmation.locator(".staff-leave-confirm-value")).toHaveCount(3);
  await expect(confirmation.locator(".staff-leave-confirm-value").first()).toHaveCSS("font-weight", "600");
  await confirmation.getByRole("button", { name: "Cancel", exact: true }).click();
  expect(createAttempts).toBe(0);
  await expect(page.getByRole("dialog", { name: "New request on behalf of staff" })).toBeVisible();

  await requestForm.getByRole("button", { name: "Cancel", exact: true }).click();
  const discard = page.getByRole("dialog", { name: "Discard leave request details?" });
  await expect(discard).toBeVisible();
  await discard.getByRole("button", { name: "Cancel", exact: true }).click();
  await expect(page.getByRole("dialog", { name: "New request on behalf of staff" })).toBeVisible();
  await requestForm.getByRole("button", { name: "Cancel", exact: true }).click();
  await page.getByRole("dialog", { name: "Discard leave request details?" }).getByRole("button", { name: "Discard details" }).click();
  await expect(page.getByRole("dialog", { name: "New request on behalf of staff" })).toHaveCount(0);
  expect(createAttempts).toBe(0);
});


test("staff leave confirmation shows one existing pending request without expanding the dialog", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 591, school_id: 10, username: "leave.pending.one",
    employee_code: "EMP-LEAVE-PENDING-ONE", full_name: "Pending One Teacher", designation: "Teacher",
    employment_status: "active", profile_complete: true, status: "active", must_change_password: false,
  }];
  const existing = [{
    id: 701, staff_principal_id: 591, employee_code: "EMP-LEAVE-PENDING-ONE", staff_name: "Pending One Teacher",
    leave_type_id: 1, leave_type_name: "Existing Casual Leave", start_date: schoolDateOffset(10).toISOString().slice(0, 10),
    end_date: schoolDateOffset(12).toISOString().slice(0, 10), duration_type: "full_day", reason: "Earlier plan",
    status: "pending", created_at: "2026-12-01T00:00:00.000Z",
  }];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.leave.read", "staff.leave.manage_requests"], undefined, existing);
  await page.getByRole("button", { name: "Leave", exact: true }).click();
  await page.getByRole("button", { name: "New request on behalf of staff", exact: true }).click();
  const employeeSearch = page.getByRole("combobox", { name: "Staff member" });
  await employeeSearch.fill("Pending One Teacher");
  await page.getByRole("listbox", { name: "Staff members" }).getByRole("option", { name: /Pending One Teacher/ }).click();
  await expect(page.getByRole("listbox", { name: "Staff members" })).toBeHidden();
  await expect(employeeSearch).toHaveValue(/Pending One Teacher/);
  await page.getByLabel("Leave type").click();
  await page.getByRole("option", { name: "Casual Leave", exact: true }).click();
  const proposedDate = schoolDateOffset(2).toISOString().slice(0, 10);
  await chooseDatePickerValue(page, "Leave start date", proposedDate);
  await chooseDatePickerValue(page, "Leave end date", proposedDate);
  await page.getByLabel("Reason").fill("A separate request");
  await page.locator("form.staff-leave-form").getByRole("button", { name: "Submit request", exact: true }).click();

  const confirmation = page.getByRole("dialog", { name: "Submit leave request?" });
  await expect(confirmation).toContainText("One other request is waiting for approval:");
  await expect(confirmation).toContainText("Your request will be sent to the school for approval.");
  await expect(confirmation).toContainText("Existing Casual Leave");
  await expect(confirmation).toContainText(new Intl.DateTimeFormat("en-IN", { day: "numeric", month: "short", year: "numeric" }).format(schoolDateOffset(10)));
  await expect(confirmation).toContainText("You can still submit this request because the dates are different.");
});

test("staff leave confirmation summarizes multiple existing pending requests without listing them", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 592, school_id: 10, username: "leave.pending.multiple",
    employee_code: "EMP-LEAVE-PENDING-MULTI", full_name: "Pending Multiple Teacher", designation: "Teacher",
    employment_status: "active", profile_complete: true, status: "active", must_change_password: false,
  }];
  const existing = [0, 1, 2].map((offset) => ({
    id: 710 + offset, staff_principal_id: 592, employee_code: "EMP-LEAVE-PENDING-MULTI", staff_name: "Pending Multiple Teacher",
    leave_type_id: offset + 1, leave_type_name: "Private Existing Type " + offset,
    start_date: schoolDateValue(schoolDateOffset(10 + offset * 3)), end_date: schoolDateValue(schoolDateOffset(10 + offset * 3)),
    duration_type: "full_day", reason: "Earlier plan", status: "pending", created_at: "2026-12-01T00:00:00.000Z",
  }));
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.leave.read", "staff.leave.manage_requests"], undefined, existing);
  await page.getByRole("button", { name: "Leave", exact: true }).click();
  await page.getByRole("button", { name: "New request on behalf of staff", exact: true }).click();
  const employeeSearch = page.getByRole("combobox", { name: "Staff member" });
  await employeeSearch.fill("Pending Multiple Teacher");
  await page.getByRole("listbox", { name: "Staff members" }).getByRole("option", { name: /Pending Multiple Teacher/ }).click();
  await expect(page.getByRole("listbox", { name: "Staff members" })).toBeHidden();
  await expect(employeeSearch).toHaveValue(/Pending Multiple Teacher/);
  await page.getByLabel("Leave type").click();
  await page.getByRole("option", { name: "Casual Leave", exact: true }).click();
  const proposedDate = schoolDateOffset(2).toISOString().slice(0, 10);
  await chooseDatePickerValue(page, "Leave start date", proposedDate);
  await chooseDatePickerValue(page, "Leave end date", proposedDate);
  await page.getByLabel("Reason").fill("A separate request");
  await page.locator("form.staff-leave-form").getByRole("button", { name: "Submit request", exact: true }).click();

  const confirmation = page.getByRole("dialog", { name: "Submit leave request?" });
  await expect(confirmation).toContainText("You already have 3 requests waiting for approval.");
  await expect(confirmation).not.toContainText("Private Existing Type");
  await expect(confirmation).toContainText("You can still submit this request because the dates are different.");
});

test("staff leave request is blocked before confirmation when an existing pending request overlaps", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 593, school_id: 10, username: "leave.pending.overlap",
    employee_code: "EMP-LEAVE-PENDING-OVERLAP", full_name: "Pending Overlap Teacher", designation: "Teacher",
    employment_status: "active", profile_complete: true, status: "active", must_change_password: false,
  }];
  const existing = [{
    id: 720, staff_principal_id: 593, employee_code: "EMP-LEAVE-PENDING-OVERLAP", staff_name: "Pending Overlap Teacher",
    leave_type_id: 1, leave_type_name: "Existing Casual Leave", start_date: schoolDateValue(),
    end_date: schoolDateOffset(2).toISOString().slice(0, 10), duration_type: "full_day", reason: "Earlier plan",
    status: "pending", created_at: "2026-12-01T00:00:00.000Z",
  }];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.leave.read", "staff.leave.manage_requests"], undefined, existing);
  await page.getByRole("button", { name: "Leave", exact: true }).click();
  await page.getByRole("button", { name: "New request on behalf of staff", exact: true }).click();
  const employeeSearch = page.getByRole("combobox", { name: "Staff member" });
  await employeeSearch.fill("Pending Overlap Teacher");
  await page.getByRole("listbox", { name: "Staff members" }).getByRole("option", { name: /Pending Overlap Teacher/ }).click();
  await page.getByLabel("Leave type").click();
  await page.getByRole("option", { name: "Casual Leave", exact: true }).click();
  const proposedDate = schoolDateOffset(1).toISOString().slice(0, 10);
  await chooseDatePickerValue(page, "Leave start date", proposedDate);
  await chooseDatePickerValue(page, "Leave end date", proposedDate);
  await page.getByLabel("Reason").fill("Conflicting request");
  await page.locator("form.staff-leave-form").getByRole("button", { name: "Submit request", exact: true }).click();

  await expect(page.getByText("This employee already has a pending leave request for overlapping dates. Review or cancel that request before applying for these dates.")).toBeVisible();
  await expect(page.getByRole("dialog", { name: "Submit leave request?" })).toHaveCount(0);
});

test("staff leave requests are ordered by submission time with descending ID as a stable tie-breaker", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 594, school_id: 10, username: "leave.sorting",
    employee_code: "EMP-LEAVE-SORT-01", full_name: "Sorting Fixture Teacher", designation: "Teacher",
    employment_status: "active", profile_complete: true, status: "active", must_change_password: false,
  }];
  const requests = [
    {
      id: 7, staff_principal_id: 594, employee_code: "EMP-LEAVE-SORT-07", staff_name: "Older Submission",
      leave_type_id: 1, leave_type_name: "Casual Leave",
      start_date: schoolDateOffset(30).toISOString().slice(0, 10), end_date: schoolDateOffset(30).toISOString().slice(0, 10),
      duration_type: "full_day", reason: "Submitted first but leave date is latest", status: "pending",
      created_at: "2026-12-04T10:00:00.000Z",
    },
    {
      id: 9, staff_principal_id: 594, employee_code: "EMP-LEAVE-SORT-09", staff_name: "Same Time Lower ID",
      leave_type_id: 1, leave_type_name: "Casual Leave",
      start_date: schoolDateOffset(10).toISOString().slice(0, 10), end_date: schoolDateOffset(10).toISOString().slice(0, 10),
      duration_type: "full_day", reason: "Same submission timestamp", status: "pending",
      created_at: "2026-12-04T12:00:00.000Z",
    },
    {
      id: 10, staff_principal_id: 594, employee_code: "EMP-LEAVE-SORT-10", staff_name: "Same Time Higher ID",
      leave_type_id: 1, leave_type_name: "Casual Leave",
      start_date: schoolDateOffset(2).toISOString().slice(0, 10), end_date: schoolDateOffset(2).toISOString().slice(0, 10),
      duration_type: "full_day", reason: "Same submission timestamp", status: "pending",
      created_at: "2026-12-04T12:00:00.000Z",
    },
  ];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.leave.read"], undefined, requests);
  await page.getByRole("button", { name: "Leave", exact: true }).click();

  const requestRows = page.locator(".staff-leave-requests-table tbody tr");
  await expect(requestRows).toHaveCount(3);
  const renderedRows = await requestRows.allTextContents();
  expect(renderedRows[0]).toContain("Same Time Higher ID");
  expect(renderedRows[1]).toContain("Same Time Lower ID");
  expect(renderedRows[2]).toContain("Older Submission");
});

test("staff leave date pickers block past dates and enforce joining and last working dates", async ({ page }) => {
  const joiningDate = schoolDateOffset(2);
  const lastWorkingDate = schoolDateOffset(6);
  const rows: Array<Record<string, unknown>> = [{
    id: 1, principal_id: 595, school_id: 10, username: "leave.employment.bounds",
    employee_code: "EMP-LEAVE-BOUNDS", full_name: "Employment Bounds Teacher", designation: "Teacher",
    joining_date: schoolDateValue(joiningDate),
    employment_end_date: schoolDateValue(lastWorkingDate),
    employment_end_reason: "relieved",
    employment_status: "active", profile_complete: true, status: "active", must_change_password: false,
  }];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.leave.read", "staff.leave.manage_requests"]);
  await page.getByRole("button", { name: "Leave", exact: true }).click();
  await page.getByRole("button", { name: "New request on behalf of staff", exact: true }).click();
  const employeeSearch = page.getByRole("combobox", { name: "Staff member" });
  await employeeSearch.fill("Employment Bounds Teacher");
  await page.getByRole("listbox", { name: "Staff members" }).getByRole("option", { name: /Employment Bounds Teacher/ }).click();

  await page.getByRole("button", { name: "Leave start date" }).click();
  const startCalendar = page.getByRole("dialog", { name: "Choose leave start date" });
  await expect(startCalendar.getByRole("button", { name: schoolDateLabel(schoolDateOffset(-1)) })).toBeDisabled();
  await expect(startCalendar.getByRole("button", { name: schoolDateLabel(schoolDateOffset(0)) })).toBeDisabled();
  await expect(startCalendar.getByRole("button", { name: schoolDateLabel(joiningDate) })).toBeEnabled();
  await expect(startCalendar.getByRole("button", { name: schoolDateLabel(schoolDateOffset(7)) })).toBeDisabled();
  await chooseCalendarDate(startCalendar, joiningDate);

  await page.getByRole("button", { name: "Leave end date" }).click();
  const endCalendar = page.getByRole("dialog", { name: "Choose leave end date" });
  await expect(endCalendar.getByRole("button", { name: schoolDateLabel(schoolDateOffset(1)) })).toBeDisabled();
  await expect(endCalendar.getByRole("button", { name: schoolDateLabel(lastWorkingDate) })).toBeEnabled();
  await expect(endCalendar.getByRole("button", { name: schoolDateLabel(schoolDateOffset(7)) })).toBeDisabled();
  await chooseCalendarDate(endCalendar, lastWorkingDate);
});

test("staff substitution explains when no eligible substitute is available", async ({ page }) => {
  const rows: Array<Record<string, unknown>> = [
    { id: 1, principal_id: 501, school_id: 10, username: "teacher.original", employee_code: "EMP-ORIGINAL", full_name: "Original Teacher", designation: "Mathematics Teacher", employment_status: "active", profile_complete: true, status: "active", must_change_password: false },
    { id: 2, principal_id: 502, school_id: 10, username: "teacher.substitute", employee_code: "EMP-SUBSTITUTE", full_name: "Substitute Teacher", designation: "Mathematics Teacher", employment_status: "active", profile_complete: true, status: "active", must_change_password: false },
  ];
  await signInAndOpenStaff(page, rows, undefined, ["users.read", "staff.substitutions.manage", "staff.substitutions.read", "timetable.read"]);
  const lessonLookupRequests: string[] = [];
  const timetableYearRequests: string[] = [];
  const candidateLookupResponses: string[] = [];
  page.on("request", request => {
    const requestURL = new URL(request.url());
    if (requestURL.pathname.endsWith("/school/timetable/substitution-lesson-options")) lessonLookupRequests.push(requestURL.search);
    if (requestURL.pathname.endsWith("/school/timetable/current-year")) timetableYearRequests.push(requestURL.pathname);
  });
  page.on("response", response => {
    const request = response.request();
    const responseURL = new URL(response.url());
    if (request.method() === "GET" && responseURL.pathname.endsWith("/school/staff-substitutions/eligible-candidates")) {
      candidateLookupResponses.push(responseURL.search);
    }
  });
  await page.route("**/api/school/staff-substitutions/eligible-candidates**", route => route.fulfill({ json: { candidates: [] } }));
  await page.getByRole("button", { name: "Substitutions", exact: true }).click();
  await page.getByRole("button", { name: "Add substitution" }).click();
  await expect.poll(() => timetableYearRequests.length).toBe(1);
  await page.getByRole("button", { name: "Recurring timetable lesson" }).click();
  await page.getByRole("option", { name: /Monday · Class 6 A · Mathematics/ }).click();
  const [year, month, day] = schoolDateValue().split("-").map(Number);
  const nextMonday = new Date(year, month - 1, day, 12);
  const daysUntilMonday = (1 - nextMonday.getDay() + 7) % 7 || 7;
  nextMonday.setDate(nextMonday.getDate() + daysUntilMonday);
  const coverDate = [nextMonday.getFullYear(), String(nextMonday.getMonth() + 1).padStart(2, "0"), String(nextMonday.getDate()).padStart(2, "0")].join("-");
  await chooseDatePickerValue(page, "Substitution cover date", coverDate);
  await expect(page.getByText("No eligible substitute is available for this lesson on the selected date.")).toBeVisible();
  await expect(page.getByRole("button", { name: "Substitute staff member" })).toBeDisabled();
  await expect.poll(() => candidateLookupResponses.length).toBe(1);
  const lessonLookupCountBeforeDecision = lessonLookupRequests.length;

  const uncoveredItem = {
    id: 701, timetable_entry_id: 101, cover_date: coverDate, class_name: "Class 6",
    section_name: "A", subject_name: "Mathematics", original_teacher_principal_id: 501,
    original_teacher_name: "Original Teacher", period_number: 1, period_name: "Period 1",
    starts_at: "09:00", ends_at: "09:40", reason: "No eligible teacher accepted this cover",
    status: "open", recorded_by_principal_id: 900, recorded_at: "2026-12-10T05:00:00Z",
  };
  await page.route("**/api/school/staff-substitutions/uncovered**", route => route.fulfill({
    json: { uncovered_periods: [uncoveredItem], pagination: { page: 1, page_size: 50, total: 1 } },
  }));
  await page.route("**/api/school/staff-substitutions/uncovered", async route => {
    if (route.request().method() === "POST") {
      await route.fulfill({ status: 201, json: { uncovered_period: uncoveredItem } });
      return;
    }
    await route.fulfill({ json: { uncovered_periods: [], pagination: { page: 1, page_size: 50, total: 0 } } });
  });
  await page.getByLabel("Reason").fill("No eligible teacher accepted this cover");
  await page.getByRole("button", { name: "Mark lesson uncovered" }).click();
  await expect(page.getByRole("dialog", { name: "Mark lesson as uncovered?" })).toBeVisible();
  await page.getByRole("button", { name: "Mark uncovered", exact: true }).click();
  await expect(page.getByText("Uncovered", { exact: true })).toBeVisible();
  await expect(page.getByText("No eligible teacher accepted this cover")).toBeVisible();
  await expect.poll(() => lessonLookupRequests.length).toBe(lessonLookupCountBeforeDecision);
  await expect.poll(() => timetableYearRequests.length).toBe(1);
  await expect.poll(() => candidateLookupResponses.length).toBe(1);
});

test("uncovered history resets to the first page when its date filter changes", async ({ page }) => {
  const month = new Date().toISOString().slice(0, 7);
  const coverDate = month + "-02";
  const rows = Array.from({ length: 51 }, (_, index) => ({
    id: index + 1,
    timetable_entry_id: 700 + index,
    cover_date: coverDate,
    class_name: "Class 6",
    section_name: "A",
    subject_name: "Mathematics",
    original_teacher_principal_id: 501,
    original_teacher_name: "Original Teacher",
    period_number: 2,
    period_name: "Period 2",
    starts_at: "09:40",
    ends_at: "10:20",
    room: "Room 12",
    reason: "Uncovered filter fixture " + (index + 1),
    status: "open",
    recorded_by_principal_id: 101,
    recorded_at: "2026-12-01T08:00:00.000Z",
    resolved_by_principal_id: null,
    resolved_at: null,
    resolved_substitution_id: null,
  }));
  const requests: Array<{ page: number; from: string }> = [];
  let releaseSecondPage: (() => void) | undefined;
  let secondPageStarted = false;
  let secondPageAborted = false;
  page.on("requestfailed", request => {
    const url = new URL(request.url());
    if (url.pathname.endsWith("/school/staff-substitutions/uncovered") && url.searchParams.get("page") === "2") secondPageAborted = true;
  });
  await signInAndOpenStaff(page, [], undefined, ["users.read", "staff.substitutions.read"]);
  await page.route("**/api/school/staff-substitutions/uncovered?*", async route => {
    const url = new URL(route.request().url());
    const pageNumber = Number(url.searchParams.get("page") ?? 1);
    const pageSize = Number(url.searchParams.get("page_size") ?? 50);
    const from = url.searchParams.get("from_date") ?? "";
    requests.push({ page: pageNumber, from });
    if (pageNumber === 2) {
      secondPageStarted = true;
      await new Promise<void>(resolve => { releaseSecondPage = resolve; });
    }
    const narrowed = from.endsWith("-02");
    const total = narrowed ? 1 : 51;
    try {
      await route.fulfill({ json: {
        uncovered_periods: rows.slice((pageNumber - 1) * pageSize, Math.min(pageNumber * pageSize, total)),
        pagination: { page: pageNumber, page_size: pageSize, total },
      } });
    } catch (error) {
      if (pageNumber !== 2) throw error;
    }
  });
  await page.getByRole("button", { name: "Substitutions", exact: true }).click();
  const uncoveredPagination = page.locator('[aria-label="Uncovered-period history pagination"]');
  await expect(uncoveredPagination.getByText("Showing 1–50 of 51")).toBeVisible();
  await uncoveredPagination.getByRole("button", { name: "Next" }).click();
  await expect.poll(() => secondPageStarted).toBe(true);

  await page.getByRole("button", { name: "Substitution history start date" }).click();
  const calendar = page.getByRole("dialog", { name: "Choose substitution history start date" });
  await calendar.getByRole("button", { name: schoolDateLabel(new Date(Number(month.slice(0, 4)), Number(month.slice(5, 7)) - 1, 2, 12)) }).click();
  await expect(uncoveredPagination.getByText("Showing 1–1 of 1")).toBeVisible();
  await expect(page.getByText("Uncovered filter fixture 1")).toBeVisible();
  await expect(page.getByText("Uncovered filter fixture 51")).toHaveCount(0);
  await expect.poll(() => requests.some(item => item.page === 1 && item.from.endsWith("-02"))).toBe(true);
  await expect.poll(() => secondPageAborted).toBe(true);
  releaseSecondPage?.();
  await expect(uncoveredPagination.getByRole("button", { name: "Previous" })).toBeDisabled();
  await expect(uncoveredPagination.getByRole("button", { name: "Next" })).toBeDisabled();
});

test("substitution staff lookup uses debounced 50-row directory search", async ({ page }) => {
  const staffRows = Array.from({ length: 60 }, (_, index) => ({
    id: index + 1,
    principal_id: 700 + index,
    school_id: 10,
    username: "teacher." + (index + 1),
    employee_code: "EMP-" + String(index + 1).padStart(3, "0"),
    full_name: "Teacher " + (index + 1),
    designation: "Mathematics Teacher",
    employment_status: "active",
    profile_complete: true,
    status: "active",
    must_change_password: false,
  }));
  const searches: string[] = [];
  const limits: number[] = [];
  const offsets: number[] = [];
  const unboundedRequests: string[] = [];
  page.on("request", request => {
    const url = new URL(request.url());
    if (url.pathname === "/api/school/staff" && !url.searchParams.has("limit")) {
      unboundedRequests.push(request.url());
    }
  });
  await signInAndOpenStaff(page, [], undefined, ["users.read", "staff.substitutions.read"]);
  await page.route("**/api/school/staff?*", async route => {
    const url = new URL(route.request().url());
    const search = url.searchParams.get("search") ?? "";
    const limit = Number(url.searchParams.get("limit") ?? 0);
    const offset = Number(url.searchParams.get("offset") ?? 0);
    searches.push(search);
    limits.push(limit);
    offsets.push(offset);
    const matching = staffRows.filter(item => !search || item.full_name.toLowerCase().includes(search.toLowerCase()) || item.employee_code.toLowerCase().includes(search.toLowerCase()));
    await route.fulfill({ json: { staff: matching.slice(offset, offset + limit), total: matching.length, limit, offset } });
  });
  await page.getByRole("button", { name: "Substitutions", exact: true }).click();
  await expect.poll(() => searches.length).toBeGreaterThan(0);
  expect(unboundedRequests).toEqual([]);
  expect(searches[0]).toBe("");
  expect(limits.every(limit => limit === 50)).toBe(true);
  expect(offsets.every(offset => offset === 0)).toBe(true);
  const searchInput = page.getByRole("combobox", { name: "Search staff for substitution filter" });
  await searchInput.pressSequentially("Teacher 57", { delay: 5 });
  await expect.poll(() => searches.includes("Teacher 57")).toBe(true);
  expect(searches.filter(value => value !== "")).toEqual(["Teacher 57"]);
  await expect(page.getByRole("listbox", { name: "Matching staff" }).getByRole("option", { name: /Teacher 57/ })).toBeVisible();
});


test("substitution history resets pagination when the staff filter narrows", async ({ page }) => {
  const coverDate = schoolDateValue();
  const [year, month] = coverDate.split("-").map(Number);
  const monthFrom = `${year}-${String(month).padStart(2, "0")}-01`;
  const monthTo = `${year}-${String(month).padStart(2, "0")}-${String(new Date(Date.UTC(year, month, 0)).getUTCDate()).padStart(2, "0")}`;
  const rows = Array.from({ length: 51 }, (_, index) => ({
    id: index + 1,
    timetable_entry_id: 700 + index,
    cover_date: coverDate,
    original_teacher_principal_id: index === 50 ? 501 : 502,
    original_teacher_name: index === 50 ? "Original Teacher" : "Other Teacher",
    substitute_teacher_principal_id: 503,
    substitute_teacher_name: "Substitute Teacher",
    approved_leave_request_id: null,
    reason: "Staff-filter pagination fixture " + (index + 1),
    status: "cancelled",
    section_name: "A",
    class_name: "Class 6",
    subject_name: "Mathematics",
    period_number: 2,
    period_name: "Period 2",
    starts_at: "09:40",
    ends_at: "10:20",
    room: "Room 12",
    created_by_principal_id: 101,
    created_at: "2026-11-15T10:00:00.000Z",
  }));
  const staffRows = [
    { id: 1, principal_id: 501, school_id: 10, username: "teacher.original", employee_code: "EMP-ORIGINAL", full_name: "Original Teacher", designation: "Mathematics Teacher", employment_status: "active", profile_complete: true, status: "active", must_change_password: false },
    { id: 2, principal_id: 502, school_id: 10, username: "teacher.other", employee_code: "EMP-OTHER", full_name: "Other Teacher", designation: "Mathematics Teacher", employment_status: "active", profile_complete: true, status: "active", must_change_password: false },
  ];
  const requests: Array<{ page: number; staff: string; from: string; to: string }> = [];
  await signInAndOpenStaff(page, staffRows, undefined, ["users.read", "staff.substitutions.read"]);
  await page.route("**/api/school/staff-substitutions?*", async route => {
    const url = new URL(route.request().url());
    const pageNumber = Number(url.searchParams.get("page") ?? 1);
    const pageSize = Number(url.searchParams.get("page_size") ?? 50);
    const staff = url.searchParams.get("staff_principal_id") ?? "";
    const from = url.searchParams.get("from_date") ?? "";
    const to = url.searchParams.get("to_date") ?? "";
    requests.push({ page: pageNumber, staff, from, to });
    const matching = staff === "501" ? rows.filter(item => item.original_teacher_principal_id === 501) : rows;
    const start = (pageNumber - 1) * pageSize;
    await route.fulfill({ json: {
      substitutions: matching.slice(start, start + pageSize),
      pagination: { page: pageNumber, page_size: pageSize, total: matching.length },
    } });
  });

  await page.getByRole("button", { name: "Substitutions", exact: true }).click();
  const pagination = page.locator('[aria-label="Substitution history pagination"]');
  await expect(pagination.getByText("Showing 1–50 of 51")).toBeVisible();
  await pagination.getByRole("button", { name: "Next" }).click();
  await expect(pagination.getByText("Showing 51–51 of 51")).toBeVisible();
  await page.getByRole("combobox", { name: "Search staff for substitution filter" }).fill("Original Teacher");

  await expect(pagination.getByText("Showing 1–1 of 1")).toBeVisible();
  await expect(page.getByText("Staff-filter pagination fixture 51")).toBeVisible();
  await expect(page.getByText("Staff-filter pagination fixture 1")).toHaveCount(0);
  await expect.poll(() => requests.some(item => item.page === 1 && item.staff === "501")).toBe(true);
  const filteredRequest = requests.find(item => item.page === 1 && item.staff === "501");
  expect(filteredRequest).toEqual({ page: 1, staff: "501", from: monthFrom, to: monthTo });
  await expect(pagination.getByRole("button", { name: "Previous" })).toBeDisabled();
  await expect(pagination.getByRole("button", { name: "Next" })).toBeDisabled();
});

test("substitution history refresh recovers to the last valid page when the total shrinks", async ({ page }) => {
  const coverDate = schoolDateValue();
  const rows = Array.from({ length: 51 }, (_, index) => ({
    id: index + 1,
    timetable_entry_id: 700 + index,
    cover_date: coverDate,
    original_teacher_principal_id: 501,
    original_teacher_name: "Original Teacher",
    substitute_teacher_principal_id: 502,
    substitute_teacher_name: "Substitute Teacher",
    approved_leave_request_id: null,
    reason: "Refresh pagination fixture " + (index + 1),
    status: "cancelled",
    section_name: "A",
    class_name: "Class 6",
    subject_name: "Mathematics",
    period_number: 2,
    period_name: "Period 2",
    starts_at: "09:40",
    ends_at: "10:20",
    room: "Room 12",
    created_by_principal_id: 101,
    created_at: "2026-11-15T10:00:00.000Z",
  }));
  let total = 51;
  let shrinkOnRefresh = false;
  let holdRecoveryPageOne = false;
  let releaseRecoveryPageOne: (() => void) | undefined;
  let signalRecoveryPageOne: (() => void) | undefined;
  const recoveryPageOneReached = new Promise<void>(resolve => { signalRecoveryPageOne = resolve; });
  const requests: Array<{ page: number; total: number }> = [];
  await signInAndOpenStaff(page, [], undefined, ["users.read", "staff.substitutions.read"]);
  await page.route("**/api/school/staff-substitutions/uncovered**", async route => {
    await route.fulfill({ json: {
      uncovered_periods: [],
      pagination: { page: 1, page_size: 50, total: 0 },
    } });
  });
  await page.route("**/api/school/staff-substitutions?*", async route => {
    const url = new URL(route.request().url());
    const pageNumber = Number(url.searchParams.get("page") ?? 1);
    const pageSize = Number(url.searchParams.get("page_size") ?? 50);
    if (shrinkOnRefresh) total = 50;
    requests.push({ page: pageNumber, total });
    if (holdRecoveryPageOne && pageNumber === 1 && total === 50) {
      signalRecoveryPageOne?.();
      await new Promise<void>(resolve => { releaseRecoveryPageOne = resolve; });
    }
    const matching = rows.slice(0, total);
    const start = (pageNumber - 1) * pageSize;
    await route.fulfill({ json: {
      substitutions: matching.slice(start, start + pageSize),
      pagination: { page: pageNumber, page_size: pageSize, total },
    } });
  });

  await page.getByRole("button", { name: "Substitutions", exact: true }).click();
  const pagination = page.locator('[aria-label="Substitution history pagination"]');
  await expect(pagination.getByText("Showing 1–50 of 51")).toBeVisible();
  await pagination.getByRole("button", { name: "Next" }).click();
  await expect(pagination.getByText("Showing 51–51 of 51")).toBeVisible();
  await expect(page.getByText("Refresh pagination fixture 51")).toBeVisible();

  shrinkOnRefresh = true;
  holdRecoveryPageOne = true;
  await page.getByRole("button", { name: "Refresh" }).click();
  await recoveryPageOneReached;
  await expect(page.getByText("Refresh pagination fixture 1", { exact: true })).toBeVisible();
  await expect(page.getByText("Refresh pagination fixture 51", { exact: true })).toHaveCount(0);
  await expect(page.getByText("No substitute coverage records in this date range.")).toHaveCount(0);
  releaseRecoveryPageOne?.();
  holdRecoveryPageOne = false;

  await expect(pagination.getByText("Showing 1–50 of 50")).toBeVisible();
  await expect(page.getByText("Refresh pagination fixture 1", { exact: true })).toBeVisible();
  await expect(page.getByText("Refresh pagination fixture 51", { exact: true })).toHaveCount(0);
  await expect(pagination.getByRole("button", { name: "Previous" })).toBeDisabled();
  await expect(pagination.getByRole("button", { name: "Next" })).toBeDisabled();
  expect(requests.some(item => item.page === 2 && item.total === 50)).toBe(true);
  expect(requests.some(item => item.page === 1 && item.total === 50)).toBe(true);
});

test("substitution history resets to the first page when its date range narrows", async ({ page }) => {
  const [year, month] = schoolDateValue().split("-").map(Number);
  const monthPrefix = `${year}-${String(month).padStart(2, "0")}`;
  const earlierDate = monthPrefix + "-02";
  const narrowedDate = monthPrefix + "-03";
  const rows = Array.from({ length: 51 }, (_, index) => ({
    id: index + 1,
    timetable_entry_id: 700 + index,
    cover_date: index === 0 ? narrowedDate : earlierDate,
    original_teacher_principal_id: 501,
    original_teacher_name: "Original Teacher",
    substitute_teacher_principal_id: 502,
    substitute_teacher_name: "Substitute Teacher",
    approved_leave_request_id: null,
    reason: "Date-filter fixture " + (index + 1),
    status: "cancelled",
    section_name: "A",
    class_name: "Class 6",
    subject_name: "Mathematics",
    period_number: 2,
    period_name: "Period 2",
    starts_at: "09:40",
    ends_at: "10:20",
    room: "Room 12",
    created_by_principal_id: 101,
    created_at: "2026-12-01T10:00:00.000Z",
  }));
  const requests: Array<{ page: number; from: string; pageSize: number }> = [];
  let releaseSecondPage: (() => void) | undefined;
  let secondPageStarted = false;
  let secondPageAborted = false;
  page.on("requestfailed", request => {
    const url = new URL(request.url());
    if (url.pathname.endsWith("/school/staff-substitutions") && url.searchParams.get("page") === "2") secondPageAborted = true;
  });
  await signInAndOpenStaff(page, [], undefined, ["users.read", "staff.substitutions.read"]);
  await page.route("**/api/school/staff-substitutions?*", async route => {
    const url = new URL(route.request().url());
    const pageNumber = Number(url.searchParams.get("page") ?? 1);
    const pageSize = Number(url.searchParams.get("page_size") ?? 50);
    const from = url.searchParams.get("from_date") ?? "";
    requests.push({ page: pageNumber, from, pageSize });
    if (pageNumber === 2) {
      secondPageStarted = true;
      await new Promise<void>(resolve => { releaseSecondPage = resolve; });
    }
    const matching = rows.filter(item => item.cover_date >= from);
    try {
      await route.fulfill({
        json: {
          substitutions: matching.slice((pageNumber - 1) * pageSize, pageNumber * pageSize),
          pagination: { page: pageNumber, page_size: pageSize, total: matching.length },
        },
      });
    } catch (error) {
      if (pageNumber !== 2) throw error;
    }
  });

  await page.getByRole("button", { name: "Substitutions", exact: true }).click();
  const pagination = page.locator('[aria-label="Substitution history pagination"]');
  await expect(pagination.getByText("Showing 1–50 of 51")).toBeVisible();
  await pagination.getByRole("button", { name: "Next" }).click();
  await expect.poll(() => secondPageStarted).toBe(true);
  await chooseDatePickerValue(page, "Substitution history start date", narrowedDate);
  await expect(pagination.getByText("Showing 1–1 of 1")).toBeVisible();
  await expect(page.getByText("Date-filter fixture 1")).toBeVisible();
  await expect(page.getByText("Date-filter fixture 51")).toHaveCount(0);
  await expect.poll(() => secondPageAborted).toBe(true);
  releaseSecondPage?.();
  await expect.poll(() => requests.some(item => item.page === 1 && item.from === narrowedDate && item.pageSize === 50)).toBe(true);
  await expect(pagination.getByRole("button", { name: "Previous" })).toBeDisabled();
  await expect(pagination.getByRole("button", { name: "Next" })).toBeDisabled();
});


test("leaving the substitutions tab aborts an in-progress multi-page CSV export", async ({ page }) => {
  const coverDate = schoolDateValue();
  const rows = Array.from({ length: 51 }, (_, index) => ({
    id: index + 1, timetable_entry_id: 700 + index, cover_date: coverDate,
    original_teacher_principal_id: 501, original_teacher_name: "Original Teacher",
    substitute_teacher_principal_id: 502, substitute_teacher_name: "Substitute Teacher",
    approved_leave_request_id: null, reason: "Export cancellation fixture " + (index + 1), status: "cancelled",
    section_name: "A", class_name: "Class 6", subject_name: "Mathematics",
    period_number: 2, period_name: "Period 2", starts_at: "09:40", ends_at: "10:20",
    room: "Room 12", created_by_principal_id: 101, created_at: "2026-11-15T10:00:00.000Z",
  }));
  let secondPageStarted = false;
  let secondPageAborted = false;
  let releaseSecondPage: (() => void) | undefined;
  let downloadCount = 0;
  page.on("download", () => { downloadCount += 1; });
  page.on("requestfailed", request => {
    const url = new URL(request.url());
    if (url.pathname.endsWith("/school/staff-substitutions") && url.searchParams.get("page") === "2") secondPageAborted = true;
  });
  await signInAndOpenStaff(page, [], undefined, ["users.read", "staff.substitutions.read"]);
  await page.route("**/api/school/staff-substitutions?*", async route => {
    const url = new URL(route.request().url());
    const pageNumber = Number(url.searchParams.get("page") ?? 1);
    const pageSize = Number(url.searchParams.get("page_size") ?? 50);
    if (pageNumber === 2) {
      secondPageStarted = true;
      await new Promise<void>(resolve => { releaseSecondPage = resolve; });
    }
    try {
      await route.fulfill({
        json: {
          substitutions: rows.slice((pageNumber - 1) * pageSize, pageNumber * pageSize),
          pagination: { page: pageNumber, page_size: pageSize, total: rows.length },
        },
      });
    } catch {
      if (pageNumber !== 2) throw new Error("Unexpected substitution history route failure.");
    }
  });

  await page.getByRole("button", { name: "Substitutions", exact: true }).click();
  await expect(page.getByText("Showing 1–50 of 51")).toBeVisible();
  await page.getByRole("button", { name: "Export all CSV" }).click();
  await expect.poll(() => secondPageStarted).toBe(true);

  await page.getByRole("button", { name: "Overview", exact: true }).click();
  await expect(page.getByRole("heading", { name: "People at a glance" })).toBeVisible();
  await expect.poll(() => secondPageAborted).toBe(true);
  releaseSecondPage?.();

  await page.getByRole("button", { name: "Substitutions", exact: true }).click();
  await expect(page.getByRole("button", { name: "Export all CSV" })).toBeEnabled();
  expect(downloadCount).toBe(0);
});

test("substitution history filters stay locked while the complete CSV is being prepared", async ({ page }) => {
  const coverDate = schoolDateValue();
  const rows = Array.from({ length: 51 }, (_, index) => ({
    id: index + 1, timetable_entry_id: 700 + index, cover_date: coverDate,
    original_teacher_principal_id: 501, original_teacher_name: "Original Teacher",
    substitute_teacher_principal_id: 502, substitute_teacher_name: "Substitute Teacher",
    approved_leave_request_id: null, reason: "Export lock fixture " + (index + 1), status: "active",
    section_name: "A", class_name: "Class 6", subject_name: "Mathematics",
    period_number: 2, period_name: "Period 2", starts_at: "09:40", ends_at: "10:20",
    room: "Room 12", created_by_principal_id: 101, created_at: "2026-11-15T10:00:00.000Z",
  }));
  const staffRows = [{
    id: 1, principal_id: 501, school_id: 10, username: "teacher.export.lock",
    employee_code: "EMP-EXPORT-LOCK", full_name: "Export Lock Teacher",
    designation: "Teacher", employment_status: "active", profile_complete: true,
    status: "active", must_change_password: false,
  }];
  let releaseSecondPage: (() => void) | undefined;
  const requestedPages: number[] = [];
  await signInAndOpenStaff(page, [], undefined, ["users.read", "staff.substitutions.read"]);
  await page.route("**/api/school/staff?*", async route => {
    const url = new URL(route.request().url());
    const search = url.searchParams.get("search") ?? "";
    await route.fulfill({
      json: {
        staff: staffRows.filter(item => !search || item.full_name.toLowerCase().includes(search.toLowerCase())),
        total: staffRows.length,
        limit: Number(url.searchParams.get("limit") ?? 50),
        offset: Number(url.searchParams.get("offset") ?? 0),
      },
    });
  });
  await page.route("**/api/school/staff-substitutions?*", async route => {
    const url = new URL(route.request().url());
    const pageNumber = Number(url.searchParams.get("page") ?? 1);
    const pageSize = Number(url.searchParams.get("page_size") ?? 50);
    requestedPages.push(pageNumber);
    if (pageNumber === 2) {
      await new Promise<void>(resolve => { releaseSecondPage = resolve; });
    }
    await route.fulfill({
      json: {
        substitutions: rows.slice((pageNumber - 1) * pageSize, pageNumber * pageSize),
        pagination: { page: pageNumber, page_size: pageSize, total: rows.length },
      },
    });
  });

  await page.getByRole("button", { name: "Substitutions", exact: true }).click();
  await expect(page.getByText("Showing 1–50 of 51")).toBeVisible();
  const staffSearch = page.getByRole("combobox", { name: "Search staff for substitution filter" });
  await expect(staffSearch).toBeEnabled();
  const downloadPromise = page.waitForEvent("download");
  await page.getByRole("button", { name: "Export all CSV" }).click();
  await expect.poll(() => requestedPages.includes(2)).toBe(true);
  await expect(staffSearch).toBeDisabled();
  releaseSecondPage?.();
  const download = await downloadPromise;
  expect(download.suggestedFilename()).toBe("staff-substitution-history.csv");
  await expect(staffSearch).toBeEnabled();
});
