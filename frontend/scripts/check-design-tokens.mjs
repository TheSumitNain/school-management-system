import { readdirSync, readFileSync } from "node:fs";
import { extname, join, relative } from "node:path";
import { fileURLToPath } from "node:url";

const sourceRoot = fileURLToPath(new URL("../src/", import.meta.url));
const tokenSource = readFileSync(join(sourceRoot, "styles/tokens.css"), "utf8");
const violations = [];

const requiredAccentPalettes = ["royal", "ocean", "slate", "amethyst", "mauve", "champagne", "rose", "lime", "bhagwa", "mint", "coral", "indigo", "sky", "cyan", "jade", "fuchsia", "plum", "burgundy", "crimson", "tangerine"];
const hasLegacyPaletteSelectors = tokenSource.includes(":root[data-palette=");
for (const palette of requiredAccentPalettes) {
  if (!tokenSource.includes(`:root[data-accent="${palette}"]`) ||
      !tokenSource.includes(`:root[data-theme="dark"][data-accent="${palette}"]`)) {
    violations.push({ file: "styles/tokens.css", declaration: "Missing Light/Dark accent definition for " + palette });
  }
}
if (hasLegacyPaletteSelectors) {
  violations.push({ file: "styles/tokens.css", declaration: "Legacy palette selectors must not control surfaces or navigation." });
}
const requiredThemeStyles = ["glass", "gradient", "minimal", "soft-depth", "executive", "midnight-glow", "aurora", "contour-flow", "neumorphic"];
const themeStyleSource = readFileSync(join(sourceRoot, "styles/theme-overrides.css"), "utf8");
for (const style of requiredThemeStyles) {
  if (!themeStyleSource.includes(`data-theme-style="${style}"`)) {
    violations.push({ file: "styles/theme-overrides.css", declaration: "Missing visual theme style implementation for " + style });
  }
}
const requiredSemanticTokens = [
  "--color-info", "--color-info-soft", "--color-info-border",
  "--color-success", "--color-success-soft", "--color-success-border",
  "--color-warning", "--color-warning-soft", "--color-warning-border",
  "--color-danger", "--color-danger-soft", "--color-danger-border",
  "--color-status-active", "--color-status-active-soft",
  "--color-status-inactive", "--color-status-inactive-soft",
  "--color-status-pending", "--color-status-pending-soft",
  "--color-disabled", "--color-disabled-soft",
  "--color-action-danger", "--color-action-danger-hover", "--color-action-danger-soft",
];

const requiredFoundationTokens = [
  "--space-0", "--space-1", "--space-2", "--space-3", "--space-4", "--space-5",
  "--space-6", "--space-7", "--space-8", "--space-9", "--space-10", "--space-11", "--space-12",
  "--space-page-x", "--space-page-y", "--space-section", "--space-card", "--space-field",
  "--font-size-2xs", "--font-size-xs", "--font-size-sm", "--font-size-md", "--font-size-lg",
  "--font-size-xl", "--font-size-2xl", "--font-size-3xl", "--font-size-display",
  "--font-weight-regular", "--font-weight-medium", "--font-weight-semibold", "--font-weight-bold",
  "--form-label-font-size", "--form-label-font-weight", "--form-label-line-height",
  "--form-control-font-size", "--form-control-font-weight", "--form-control-line-height",
  "--form-helper-font-size", "--form-error-font-size", "--form-field-gap", "--form-row-gap", "--form-label-control-gap",
  "--line-height-tight", "--line-height-snug", "--line-height-normal", "--line-height-relaxed",
  "--control-height-sm", "--control-height-md", "--control-height-lg",
  "--button-height-sm", "--button-height-md", "--button-height-lg",
  "--checkbox-size", "--radio-size", "--icon-size-xs", "--icon-size-sm", "--icon-size-md",
  "--icon-size-lg", "--icon-size-xl", "--border-width-thin", "--border-width-strong",
  "--radius-xs", "--radius-sm", "--radius-md", "--radius-lg", "--radius-xl", "--radius-full",
  "--shadow-xs", "--shadow-sm", "--shadow-md", "--motion-fast", "--motion-normal", "--motion-slow",
  "--z-dropdown", "--z-sticky", "--z-overlay", "--z-toast", "--z-tooltip",
];

for (const token of requiredFoundationTokens) {
  if (!tokenSource.includes(token + ":")) {
    violations.push({
      file: "styles/tokens.css",
      declaration: "Missing required foundation token " + token,
    });
  }
}

for (const token of requiredSemanticTokens) {
  if (!tokenSource.includes(token + ":")) {
    violations.push({
      file: "styles/tokens.css",
      declaration: "Missing required semantic token " + token,
    });
  }
}

// Semantic status colours must not be redefined inside any theme palette block.
let insidePaletteBlock = false;
for (const line of tokenSource.split("\n")) {
  if (line.includes("data-palette")) insidePaletteBlock = true;
  if (
    insidePaletteBlock &&
    /--color-(info|success|warning|danger|status-|disabled|action-danger)\s*:/.test(line)
  ) {
    violations.push({
      file: "styles/tokens.css",
      declaration: "A theme palette block overrides a universal semantic token.",
    });
  }
  if (insidePaletteBlock && line.includes("}")) insidePaletteBlock = false;
}


const requiredFormStyleTokens = {
  "styles.css": ["--form-label-font-size", "--form-control-font-size"],
  "shared/components/FieldLabel.css": ["--form-label-font-size"],
  "shared/components/Modal.css": ["--form-label-font-size", "--form-control-font-size"],
  "shared/components/DatePicker.css": ["--form-control-font-size"],
  "shared/components/Select.css": ["--form-control-font-size"],
  "features/school-admin/pages/StudentManagementPage.css": ["--form-label-font-size", "--form-control-font-size"],
  "features/school-admin/pages/StaffManagementPage.css": ["--form-label-font-size", "--form-control-font-size"],
  "features/school-admin/pages/AcademicStructurePage.css": ["--form-label-font-size", "--form-control-font-size"],
  "features/school-admin/pages/AttendanceManagementPage.css": ["--form-label-font-size", "--form-control-font-size"],
  "features/school-admin/pages/RoleManagementPage.css": ["--form-label-font-size", "--form-control-font-size"],
  "features/school-admin/pages/TeacherAssignmentsPage.css": ["--form-label-font-size", "--form-control-font-size"],
  "features/school-admin/pages/TimetableManagementPage.css": ["--form-label-font-size", "--form-control-font-size"],
  "features/platform-admin/pages/PlatformAdminPage.css": ["--form-label-font-size", "--form-control-font-size"],
  "features/school-admin/components/StaffLeaveWorkspace.css": ["--form-label-font-size", "--form-control-font-size"],
  "features/school-admin/components/StaffIDCardsWorkspace.css": ["--form-label-font-size", "--form-control-font-size"],
  "features/school-admin/components/StaffSubstitutionWorkspace.css": ["--form-label-font-size", "--form-control-font-size"],
  "features/school-admin/components/StaffOperationalReportsWorkspace.css": ["--form-label-font-size", "--form-control-font-size"],
  "features/school-admin/components/StaffWorkloadReportWorkspace.css": ["--form-label-font-size", "--form-control-font-size"],
  "features/school-admin/components/StaffPermissionOverrides.css": ["--form-label-font-size", "--form-control-font-size"],
  "features/school-admin/components/StaffRoleAssignments.css": ["--form-label-font-size", "--form-control-font-size"],
};

for (const [file, requiredTokens] of Object.entries(requiredFormStyleTokens)) {
  const path = join(sourceRoot, file);
  const source = readFileSync(path, "utf8");
  for (const token of requiredTokens) {
    if (!source.includes(token)) {
      violations.push({
        file,
        declaration: "Form styles must consume the shared token " + token,
      });
    }
  }
}

const colorProperties = /(?:^|[;{])\s*(?:color|background(?:-color)?|border(?:-[a-z-]+)?-color|outline-color|fill|stroke|box-shadow|text-shadow)\s*:\s*([^;}]+)/gim;
const rawColor = /#[\da-f]{3,8}\b|\b(?:rgb|rgba|hsl|hsla)\s*\(|\b(?:white|black|red|blue|green|purple|orange|yellow|gray|grey|silver|maroon|navy|teal)\b/i;

function visit(directory) {
  for (const entry of readdirSync(directory, { withFileTypes: true })) {
    const fullPath = join(directory, entry.name);
    if (entry.isDirectory()) {
      visit(fullPath);
      continue;
    }
    if (extname(entry.name) !== ".css" || entry.name === "tokens.css") continue;

    const source = readFileSync(fullPath, "utf8");
    for (const match of source.matchAll(colorProperties)) {
      if (rawColor.test(match[1])) {
        violations.push({
          file: relative(sourceRoot, fullPath),
          declaration: match[1].trim(),
        });
      }
    }
  }
}

visit(sourceRoot);

if (violations.length > 0) {
  console.error("Design-token check failed:");
  for (const violation of violations) {
    console.error("- " + violation.file + ": " + violation.declaration);
  }
  process.exitCode = 1;
} else {
  console.log("Design-token check passed: component styles use centralized tokens and semantic colours are theme-independent.");
}
