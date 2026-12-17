import { expect, test } from "@playwright/test";

test.use({ timezoneId: "Asia/Kolkata" });

test("appearance, visual theme style, accent palette and schedule persist independently", async ({ page }) => {
  test.setTimeout(120_000);
  await page.route("**/api/**", async route => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.replace(/^\/api/, "");
    const method = request.method();
    if (path === "/auth/refresh") { await route.fulfill({ status: 401, json: { message: "No active session" } }); return; }
    if (path === "/auth/login" && method === "POST") {
      await route.fulfill({ json: { access_token: "e2e-settings-token", token_type: "Bearer", principal: { principal_id: 141, principal_type: "staff", status: "active", school_id: 10 } } }); return;
    }
    if (path === "/auth/me") {
      await route.fulfill({ json: { principal_id: 141, principal_type: "staff", school_id: 10, username: "e2e-settings", permissions: [] } }); return;
    }
    await route.fulfill({ status: 404, json: { message: `Unmocked E2E API request: ${method} ${path}` } });
  });

  await page.addInitScript(() => {
    localStorage.setItem("schooldesk.theme", JSON.stringify({
      state: { preference: "light", palette: "alpine", darkStart: "19:00", lightStart: "06:00" },
      version: 7,
    }));
  });
  await page.goto("/");
  await page.getByLabel("Username").fill("e2e-settings");
  await page.getByLabel("Password").fill("E2E-only-password");
  await page.getByRole("button", { name: /Continue/ }).click();
  await page.getByRole("button", { name: "Settings" }).click();
  await expect(page.getByRole("heading", { name: "Settings", exact: true })).toBeVisible();
  const themeToggle = page.getByRole("button", { name: /Switch to dark mode/ });
  await expect(themeToggle).toHaveAttribute("data-tooltip", "Switch to dark mode");
  await themeToggle.hover();
  const globalTooltip = page.locator("body > .app-tooltip");
  await expect(globalTooltip).toHaveText("Switch to dark mode");
  const tooltipStyle = await globalTooltip.evaluate(element => {
    const style = getComputedStyle(element);
    return { background: style.backgroundColor, color: style.color, radius: style.borderRadius, shadow: style.boxShadow };
  });
  expect(tooltipStyle.background).not.toBe("rgba(0, 0, 0, 0)");
  expect(tooltipStyle.color).not.toBe(tooltipStyle.background);
  expect(tooltipStyle.radius).toBe("8px");
  expect(tooltipStyle.shadow).not.toBe("none");
  await page.mouse.move(0, 0);
  await expect(globalTooltip).toBeHidden();

  // Native title attributes must never fall back to browser-default tooltip UI.
  await page.evaluate(() => {
    const trigger = document.createElement("button");
    trigger.type = "button";
    trigger.textContent = "Native title tooltip test";
    trigger.setAttribute("title", "Project-styled native tooltip");
    Object.assign(trigger.style, { position: "fixed", right: "24px", bottom: "24px", zIndex: "10000" });
    document.body.appendChild(trigger);
  });
  const nativeTitleTrigger = page.getByRole("button", { name: "Native title tooltip test" });
  await expect(nativeTitleTrigger).toHaveAttribute("data-tooltip", "Project-styled native tooltip");
  await expect(nativeTitleTrigger).not.toHaveAttribute("title");
  await nativeTitleTrigger.hover();
  await expect(globalTooltip).toHaveText("Project-styled native tooltip");
  await expect(nativeTitleTrigger).toHaveAttribute("aria-describedby", "app-global-tooltip");
  await page.mouse.move(0, 0);
  await expect(globalTooltip).toBeHidden();
  await expect(nativeTitleTrigger).not.toHaveAttribute("aria-describedby");
  await nativeTitleTrigger.evaluate(element => element.remove());

  await page.setViewportSize({ width: 844, height: 390 });
  const collapsedNavItem = page.getByRole("button", { name: "Settings", exact: true });
  await expect(collapsedNavItem).toHaveAttribute("data-tooltip-placement", "right");
  await collapsedNavItem.hover();
  await expect(globalTooltip).toHaveText("Settings");
  const navTooltipPosition = await globalTooltip.evaluate(element => {
    const tooltipRect = element.getBoundingClientRect();
    const triggerRect = document.querySelector<HTMLButtonElement>(".nav-item[data-tooltip='Settings']")!.getBoundingClientRect();
    return tooltipRect.left >= triggerRect.right;
  });
  expect(navTooltipPosition, "Collapsed sidebar tooltip should appear to the right of its icon").toBe(true);
  await page.keyboard.press("Escape");
  await expect(globalTooltip).toBeHidden();
  await page.setViewportSize({ width: 1440, height: 900 });
  await expect(page.locator("html")).toHaveAttribute("data-accent", "slate");
  const migratedPreference = await page.evaluate(() => JSON.parse(localStorage.getItem("schooldesk.theme") ?? "{}"));
  expect(migratedPreference.version).toBe(12);
  expect(migratedPreference.state.accentPalette).toBe("slate");

  // Verify the complete Settings surface at compact phone and landscape sizes,
  // not only the page shell's horizontal-overflow smoke test.
  for (const viewport of [{ width: 320, height: 568 }, { width: 844, height: 390 }]) {
    await page.setViewportSize(viewport);
    const layout = await page.evaluate(() => {
      const controls = Array.from(document.querySelectorAll<HTMLElement>(
        ".appearance-option, .theme-style-option, .palette-option, .theme-schedule-field input",
      ));
      return {
        pageFits: document.documentElement.scrollWidth <= window.innerWidth,
        controlsFit: controls.every(control => {
          const rect = control.getBoundingClientRect();
          return rect.left >= 0 && rect.right <= window.innerWidth + 1 &&
            control.scrollWidth <= control.clientWidth + 1;
        }),
        optionCounts: {
          modes: document.querySelectorAll(".appearance-option").length,
          styles: document.querySelectorAll(".theme-style-option").length,
          palettes: document.querySelectorAll(".palette-option").length,
        },
      };
    });
    expect(layout.pageFits, `Settings should not overflow at ${viewport.width}×${viewport.height}`).toBe(true);
    expect(layout.controlsFit, `Settings controls should fit at ${viewport.width}×${viewport.height}`).toBe(true);
    expect(layout.optionCounts).toEqual({ modes: 4, styles: 9, palettes: 20 });
  }
  await page.setViewportSize({ width: 1440, height: 900 });

  const darkMode = page.getByRole("button", { name: /^Dark\b/ });
  await darkMode.click();
  await expect(darkMode).toHaveAttribute("aria-pressed", "true");
  await expect(page.getByRole("status").filter({ hasText: "Appearance mode updated." })).toBeVisible();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");

  const amethyst = page.getByRole("button", { name: "Amethyst" });
  const darkSurface = await page.locator("html").evaluate(element => getComputedStyle(element).getPropertyValue("--color-sidebar-bg").trim());
  for (const name of ["Royal Blue", "Ocean Teal", "Slate", "Amethyst", "Mauve", "Champagne Gold", "Soft Rose", "Lime Pop", "Bhagwa", "Ice Mint", "Coral", "Indigo", "Sky Blue", "Cyan", "Jade", "Fuchsia", "Plum", "Burgundy", "Crimson", "Tangerine"]) {
    await page.getByRole("button", { name, exact: true }).click();
    const surface = await page.locator("html").evaluate(element => getComputedStyle(element).getPropertyValue("--color-sidebar-bg").trim());
    expect(surface, "Dark appearance surfaces must be independent of accent palette").toBe(darkSurface);
  }
  await amethyst.click();
  await expect(amethyst).toHaveAttribute("aria-pressed", "true");

  const styleOptions = [
    ["Glassmorphism", "glass", "17px"], ["Linear Gradient", "gradient", "12px"],
    ["Minimal Professional", "minimal", "12px"], ["Soft Depth", "soft-depth", "16px"],
    ["Elegant Executive", "executive", "10px"], ["Midnight Glow", "midnight-glow", "12px"],
    ["Aurora Atmosphere", "aurora", null], ["Contour Flow", "contour-flow", null], ["Soft Neumorphic", "neumorphic", "18px"],
  ];
  for (const [name, value, radius] of styleOptions) {
    const option = page.getByRole("button", { name: new RegExp(name) });
    await option.click();
    await expect(option).toHaveAttribute("aria-pressed", "true");
    await expect(page.locator("html")).toHaveAttribute("data-theme-style", value);
    const styleRadius = await page.locator("html").evaluate(element => getComputedStyle(element).getPropertyValue("--radius-lg").trim());
    if (radius !== null) expect(styleRadius).toBe(radius);
    if (value === "glass") {
      const blur = await page.locator(".appearance-section").first().evaluate(element => getComputedStyle(element).backdropFilter);
      expect(blur).toContain("blur");
    }
    if (value === "gradient") {
      const gradient = await page.locator(".appearance-section").first().evaluate(element => getComputedStyle(element).backgroundImage);
      expect(gradient).toContain("linear-gradient");
    }
    if (value === "contour-flow") {
      const workspace = await page.locator(".main > .content").evaluate(element => getComputedStyle(element).backgroundImage);
      expect(workspace).toContain("repeating-radial-gradient");
      const contentSurface = await page.locator(".appearance-section").first().evaluate(element => getComputedStyle(element).backgroundColor);
      expect(contentSurface).not.toBe("rgba(0, 0, 0, 0)");
    }
  }
  await page.getByRole("button", { name: /Minimal Professional/ }).click();
  await expect(page.getByRole("status").filter({ hasText: "Theme style updated." })).toBeVisible();

  // Every accent palette must be selectable without changing neutral surfaces.
  await page.getByRole("button", { name: /^Light\b/ }).click();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
  const paletteNames = ["Royal Blue", "Ocean Teal", "Slate", "Amethyst", "Mauve", "Champagne Gold", "Soft Rose", "Lime Pop", "Bhagwa", "Ice Mint", "Coral", "Indigo", "Sky Blue", "Cyan", "Jade", "Fuchsia", "Plum", "Burgundy", "Crimson", "Tangerine"];
  const paletteSwatches = await page.locator("html").evaluate(element => {
    const style = getComputedStyle(element);
    return ["royal", "ocean", "slate", "amethyst", "mauve", "champagne", "rose", "lime", "bhagwa", "mint", "coral", "indigo", "sky", "cyan", "jade", "fuchsia", "plum", "burgundy", "crimson", "tangerine"]
      .map(name => style.getPropertyValue(`--palette-preview-${name}`).trim());
  });
  expect(new Set(paletteSwatches).size, "Every selectable palette must have a distinct swatch colour").toBe(20);
  await expect(page.locator(".palette-option")).toHaveCount(paletteNames.length);
  for (const name of paletteNames) {
    const option = page.getByRole("button", { name, exact: true });
    await option.click();
    await expect(option).toHaveAttribute("aria-pressed", "true");
    await expect(page.locator(".palette-option[aria-pressed='true']")).toHaveCount(1);
    const themeColors = await page.locator("html").evaluate(element => {
      const style = getComputedStyle(element);
      return {
        sidebar: style.getPropertyValue("--color-sidebar-bg").trim(),
        brand: style.getPropertyValue("--color-brand").trim(),
      };
    });
    expect(themeColors.sidebar).toBe("#FFFFFF");
    expect(themeColors.brand, `${name} should have a visible brand accent`).not.toBe("");
  }
  await amethyst.click();
  await expect(amethyst).toHaveAttribute("aria-pressed", "true");

  await page.getByRole("button", { name: /Automatic schedule/ }).click();
  const darkStart = page.getByLabel("Turn Dark Mode on");
  const lightStart = page.getByLabel("Turn Light Mode on");
  await darkStart.fill("06:00");
  await expect(darkStart).toHaveAttribute("aria-invalid", "true");
  await expect(lightStart).toHaveAttribute("aria-invalid", "true");
  await expect(page.getByRole("alert").filter({ hasText: "Choose a time different from the Light Mode start time." })).toBeVisible();
  await expect(page.getByRole("alert").filter({ hasText: "Choose a time different from the Dark Mode start time." })).toBeVisible();
  await expect(page.getByRole("status").filter({ hasText: "Choose different Dark and Light start times to enable the automatic schedule." })).toBeVisible();

  const schedule = await page.evaluate(() => {
    const now = new Date();
    const nextMinute = new Date(now.getTime() + 60_000);
    const format = (date: Date) => `${String(date.getHours()).padStart(2, "0")}:${String(date.getMinutes()).padStart(2, "0")}`;
    return {
      darkStart: format(new Date(now.getTime() - 60_000)),
      lightStart: format(nextMinute),
      waitMs: 60_000 - (now.getSeconds() * 1_000 + now.getMilliseconds()) + 31_000,
    };
  });
  await darkStart.fill(schedule.darkStart);
  await lightStart.fill(schedule.lightStart);
  await expect(darkStart).toHaveAttribute("aria-invalid", "false");
  await expect(lightStart).toHaveAttribute("aria-invalid", "false");
  await expect(page.getByRole("status").filter({ hasText: "Theme schedule updated." })).toBeVisible();

  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
  const persisted = await page.evaluate(() => JSON.parse(localStorage.getItem("schooldesk.theme") ?? "{}"));
  expect(persisted.state).toMatchObject({ preference: "schedule", accentPalette: "amethyst", themeStyle: "minimal", darkStart: schedule.darkStart, lightStart: schedule.lightStart });

  // The schedule must continue updating after leaving Settings.
  await page.getByRole("button", { name: "Dashboard" }).click();
  await page.waitForTimeout(schedule.waitMs);
  await expect(page.locator("html")).toHaveAttribute("data-theme", "light");

  // System mode follows device appearance changes without reloading the app.
  await page.getByRole("button", { name: "Settings" }).click();
  await page.getByRole("button", { name: /^System\b/ }).click();
  await page.emulateMedia({ colorScheme: "dark" });
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
  await page.emulateMedia({ colorScheme: "light" });
  await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
});
