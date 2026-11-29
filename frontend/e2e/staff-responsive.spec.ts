import { expect, test } from "@playwright/test";

test("Staff Management sidebar navigation remains usable without page overflow on mobile, tablet, desktop and landscape", async ({ page }) => {
  const permissions = [
    "users.read",
    "staff.attendance.read",
    "staff.leave.read",
    "staff.holidays.read",
    "staff.holidays.manage",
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
        username: "staff-responsive-admin",
        permissions,
      } });
      return;
    }
    if (path === "/school/staff" && request.method() === "GET") {
      await route.fulfill({ json: { staff: [] } });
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
    if (path === "/school/holidays" && request.method() === "GET") {
      await route.fulfill({ json: { data: [{
        id: 901,
        holiday_date: "2026-12-25",
        name: "Annual School Foundation and Community Celebration Day",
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
  await page.getByRole("button", { name: "Staff Management", exact: true }).click();
  await expect(firstMobileMenu).toHaveAttribute("aria-expanded", "true");
  await expect(page.getByRole("link", { name: "Overview", exact: true })).toBeVisible();
  await page.getByRole("button", { name: "Attendance", exact: true }).click();
  await expect(firstMobileMenu).toHaveAttribute("aria-expanded", "true");
  await expect(page.getByRole("link", { name: "Daily register", exact: true })).toBeVisible();
  await page.getByRole("button", { name: "Attendance", exact: true }).click();
  await expect(page.getByRole("link", { name: "Daily register", exact: true })).toHaveCount(0);
  await page.getByRole("button", { name: "Attendance", exact: true }).click();
  await page.getByRole("link", { name: "Daily register", exact: true }).click();
  await expect(firstMobileMenu).toHaveAttribute("aria-expanded", "false");
  await page.setViewportSize({ width: 1440, height: 900 });
  await expect(page.getByRole("link", { name: "Overview", exact: true })).toBeVisible();
  await expect(page.getByRole("link", { name: "Staff Directory", exact: true })).toBeVisible();
  await expect(page.getByRole("link", { name: "Daily register", exact: true })).toBeVisible();
  await expect(page.getByRole("link", { name: "Leave requests", exact: true })).toBeVisible();
  await expect(page).toHaveURL(/\/staff\/attendance$/);
  await expect(page.getByRole("heading", { name: "Staff attendance" })).toBeVisible();

  const widths = [320, 360, 390, 768, 1024, 1440];
  for (const width of widths) {
    await page.setViewportSize({ width, height: 900 });
    await expect(page.getByRole("heading", { name: "Staff Management" })).toBeVisible();
    await expect.poll(
      () => page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
      { message: `Staff Management should not cause page-level horizontal overflow at ${width}px` },
    ).toBe(true);

    await expect(page.locator(".staff-workspace-tabs")).toHaveCount(0);
  }

  for (const navigationCase of [
    { width: 390, group: "Leave & Holidays", link: "Leave requests", heading: "Leave & Holidays" },
    { width: 768, group: "Attendance", link: "Daily register", heading: "Staff attendance" },
  ]) {
    await page.setViewportSize({ width: navigationCase.width, height: 900 });
    const openNavigation = page.getByRole("button", { name: "Open navigation" });
    await expect(openNavigation).toBeVisible();
    await openNavigation.click();
    await expect(openNavigation).toHaveAttribute("aria-expanded", "true");
    await expect(page.getByRole("button", { name: "Staff Management", exact: true })).toBeVisible();
    await expect(page.getByRole("link", { name: "Overview", exact: true })).toBeVisible();
    await page.getByRole("button", { name: "Staff Management", exact: true }).click();
    await expect(openNavigation).toHaveAttribute("aria-expanded", "true");
    await expect(page.getByRole("link", { name: "Overview", exact: true })).toHaveCount(0);
    await page.getByRole("button", { name: "Staff Management", exact: true }).click();
    await expect(openNavigation).toHaveAttribute("aria-expanded", "true");
    await expect(page.getByRole("link", { name: "Overview", exact: true })).toBeVisible();
    await expect(page.getByRole("link", { name: navigationCase.link, exact: true })).toBeVisible();
    await page.getByRole("button", { name: navigationCase.group, exact: true }).click();
    await expect(openNavigation).toHaveAttribute("aria-expanded", "true");
    await expect(page.getByRole("link", { name: navigationCase.link, exact: true })).toHaveCount(0);
    await page.getByRole("button", { name: navigationCase.group, exact: true }).click();
    await expect(openNavigation).toHaveAttribute("aria-expanded", "true");
    await expect(page.getByRole("link", { name: navigationCase.link, exact: true })).toBeVisible();
    await page.getByRole("link", { name: navigationCase.link, exact: true }).click();
    await expect(page.getByRole("heading", { name: navigationCase.heading })).toBeVisible();
    await expect(openNavigation).toHaveAttribute("aria-expanded", "false");
  }
  await page.setViewportSize({ width: 1440, height: 900 });

  await page.getByRole("link", { name: "Staff Directory", exact: true }).click();
  await expect(page.getByRole("heading", { name: "All staff" })).toBeVisible();
  await expect(page.getByRole("textbox", { name: "Search staff by name, code, designation, mobile or username" })).toBeVisible();

  await page.getByRole("link", { name: "Daily register", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Staff attendance" })).toBeVisible();

  await page.getByRole("link", { name: "Leave requests", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Leave & Holidays" })).toBeVisible();
  await page.getByRole("link", { name: "Holiday calendar", exact: true }).click();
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
    { link: "Overview", heading: "People at a glance" },
    { link: "Staff Directory", heading: "All staff" },
    { link: "Daily register", heading: "Staff attendance" },
    { link: "Leave requests", heading: "Leave & Holidays" },
  ]) {
    await page.getByRole("link", { name: section.link, exact: true }).click();
    await expect(page.getByRole("heading", { name: section.heading })).toBeVisible();
    await expect.poll(
      () => page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
      { message: `Staff Management ${section.link} should not overflow in landscape` },
    ).toBe(true);
  }
});
