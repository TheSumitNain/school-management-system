import { readdirSync, readFileSync } from "node:fs";
import { extname, join, relative } from "node:path";
import { fileURLToPath } from "node:url";

const sourceRoot = fileURLToPath(new URL("../src/", import.meta.url));
const tokenSource = readFileSync(join(sourceRoot, "styles/tokens.css"), "utf8");
const violations = [];

const requiredSemanticTokens = [
  "--color-info", "--color-info-soft", "--color-info-border",
  "--color-success", "--color-success-soft", "--color-success-border",
  "--color-warning", "--color-warning-soft", "--color-warning-border",
  "--color-danger", "--color-danger-soft", "--color-danger-border",
  "--color-status-active", "--color-status-active-soft",
  "--color-status-inactive", "--color-status-inactive-soft",
  "--color-status-pending", "--color-status-pending-soft",
  "--color-disabled", "--color-disabled-soft",
  "--color-action-danger", "--color-action-danger-hover",
];
for (const token of requiredSemanticTokens) {
  if (!tokenSource.includes(token + ":")) {
    violations.push({ file: "styles/tokens.css", declaration: "Missing required semantic token " + token });
  }
}
let insidePaletteBlock = false;
for (const line of tokenSource.split("\n")) {
  if (line.includes("data-palette")) insidePaletteBlock = true;
  if (insidePaletteBlock && /--color-(info|success|warning|danger|status-|disabled|action-danger)\\s*:/.test(line)) {
    violations.push({ file: "styles/tokens.css", declaration: "A theme palette block overrides a universal semantic token." });
  }
  if (insidePaletteBlock && line.includes("}")) insidePaletteBlock = false;
}


const colorProperties = /(?:^|[;{])\s*(?:color|background(?:-color)?|border(?:-[a-z-]+)?-color|outline-color|fill|stroke|box-shadow|text-shadow)\s*:\s*([^;}]+)/gim;
const rawColor = /#[\da-f]{3,8}\b|\b(?:rgb|rgba|hsl|hsla)\s*\(|\b(?:white|black|red|blue|green|purple|orange|yellow|gray|grey|silver|maroon|navy|teal)\b/i;
const requiredSemanticTokens = [
  "--color-info", "--color-info-soft", "--color-info-border",
  "--color-success", "--color-success-soft", "--color-success-border",
  "--color-warning", "--color-warning-soft", "--color-warning-border",
  "--color-danger", "--color-danger-soft", "--color-danger-border",
  "--color-status-active", "--color-status-active-soft",
  "--color-status-inactive", "--color-status-inactive-soft",
  "--color-status-pending", "--color-status-pending-soft",
  "--color-disabled", "--color-disabled-soft",
  "--color-action-danger", "--color-action-danger-hover",
];

for (const token of requiredSemanticTokens) {
  if (!tokenSource.includes(`${token}:`)) {
    violations.push({ file: "styles/tokens.css", declaration: `Missing required semantic token ${token}` });
  }
}

for (const match of tokenSource.matchAll(/[^{}]*data-palette[^{}]*\{([^}]*)\}/g)) {
  if (/--color-(?:info|success|warning|danger|status-|disabled|action-danger)/.test(match[1])) {
    violations.push({ file: "styles/tokens.css", declaration: "A theme palette block overrides a universal semantic token." });
  }
}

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
    console.error(`- ${violation.file}: ${violation.declaration}`);
  }
  process.exitCode = 1;
} else {
  console.log("Design-token check passed: component styles use centralized tokens and semantic colours are theme-independent.");
}
