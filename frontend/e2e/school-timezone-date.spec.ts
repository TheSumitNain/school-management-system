import { expect, test } from "@playwright/test";
import {
  schoolDateValueForTimezone,
  schoolDateValueYearsAgoForTimezone,
  schoolDateValueYearsAheadForTimezone,
  formatSchoolDateOnly,
} from "../src/shared/date/schoolDate";

test("school calendar date is derived from the supplied tenant timezone, not the browser timezone", () => {
  const instant = new Date("2026-12-31T18:30:00.000Z");

  expect(schoolDateValueForTimezone("Asia/Kolkata", instant)).toBe("2027-01-01");
  expect(schoolDateValueForTimezone("Asia/Dubai", instant)).toBe("2026-12-31");
  expect(schoolDateValueForTimezone("Europe/London", instant)).toBe("2026-12-31");
  expect(schoolDateValueForTimezone("America/Los_Angeles", instant)).toBe("2026-12-31");
});

test("year offsets preserve the school-local month and clamp leap days correctly", () => {
  const leapDay = new Date("2024-02-29T12:00:00.000Z");

  expect(schoolDateValueForTimezone("Asia/Kolkata", leapDay)).toBe("2024-02-29");
  expect(schoolDateValueYearsAgoForTimezone(1, "Asia/Kolkata", leapDay)).toBe("2023-02-28");
  expect(schoolDateValueYearsAheadForTimezone(4, "Asia/Kolkata", leapDay)).toBe("2028-02-29");
});

test("timezone helpers fail closed for missing, whitespace-padded and invalid zones", () => {
  const instant = new Date("2026-12-31T18:30:00.000Z");

  expect(() => schoolDateValueForTimezone("", instant)).toThrow(RangeError);
  expect(() => schoolDateValueForTimezone(" Asia/Kolkata", instant)).toThrow(RangeError);
  expect(() => schoolDateValueForTimezone("Asia/Not_A_Real_Zone", instant)).toThrow(RangeError);
  expect(() => schoolDateValueYearsAgoForTimezone(-1, "Asia/Kolkata", instant)).toThrow(RangeError);
  expect(() => schoolDateValueYearsAheadForTimezone(1.5, "Asia/Kolkata", instant)).toThrow(RangeError);
  expect(() => schoolDateValueYearsAgoForTimezone(2027, "Asia/Kolkata", instant)).toThrow(RangeError);
});

test("timezone helpers reject invalid instants", () => {
  expect(() => schoolDateValueForTimezone("Asia/Kolkata", new Date(Number.NaN))).toThrow(RangeError);
});


test("date-only formatting preserves the calendar day independently of browser timezone", async () => {
  expect(formatSchoolDateOnly("2026-12-31")).toBe(
    new Intl.DateTimeFormat("en-IN", { dateStyle: "medium", timeZone: "UTC", calendar: "gregory", numberingSystem: "latn" }).format(new Date("2026-12-31T00:00:00.000Z")),
  );
  expect(formatSchoolDateOnly("2026-12-31T00:00:00Z")).toBe(formatSchoolDateOnly("2026-12-31"));
  expect(formatSchoolDateOnly("2026-02-30")).toBe("2026-02-30");
  expect(formatSchoolDateOnly("0001-01-01")).not.toBe("0001-01-01");
  expect(formatSchoolDateOnly("not-a-date")).toBe("not-a-date");
});


test("school timestamps format in the tenant timezone and fail neutral when unresolved", async () => {
  const { formatSchoolTimestamp } = await import("../src/shared/date/schoolDate");
  const instant = "2026-12-31T18:30:00.000Z";

  expect(formatSchoolTimestamp(instant, "Asia/Kolkata")).toContain("Jan");
  expect(formatSchoolTimestamp(instant, "Asia/Dubai")).toContain("Dec");
  expect(formatSchoolTimestamp(instant, null)).toBe(instant);
  expect(formatSchoolTimestamp("not-a-timestamp", "Asia/Kolkata")).toBe("not-a-timestamp");
  expect(() => formatSchoolTimestamp(instant, " Asia/Kolkata")).toThrow(RangeError);
});
