// Compatibility-only default for unmigrated callers; tenant-aware code must pass its authenticated timezone.
const LEGACY_SCHOOL_TIME_ZONE = "Asia/Kolkata";

type CalendarDateParts = {
  year: number;
  month: number;
  day: number;
};

function datePartsInTimezone(timeZone: string, instant: Date): CalendarDateParts {
  if (!timeZone || timeZone.trim() !== timeZone) {
    throw new RangeError("A configured IANA school timezone is required.");
  }
  if (!(instant instanceof Date) || !Number.isFinite(instant.getTime())) {
    throw new RangeError("A valid instant is required to calculate a school calendar date.");
  }

  const parts = new Intl.DateTimeFormat("en", {
    timeZone,
    calendar: "gregory",
    numberingSystem: "latn",
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  }).formatToParts(instant);
  const get = (type: "year" | "month" | "day") => parts.find(part => part.type === type)?.value ?? "";
  return { year: Number(get("year")), month: Number(get("month")), day: Number(get("day")) };
}

function formatCalendarDate({ year, month, day }: CalendarDateParts) {
  return [String(year).padStart(4, "0"), String(month).padStart(2, "0"), String(day).padStart(2, "0")].join("-");
}

function daysInGregorianMonth(year: number, month: number) {
  if (month === 2) {
    const leapYear = year % 4 === 0 && (year % 100 !== 0 || year % 400 === 0);
    return leapYear ? 29 : 28;
  }
  return [4, 6, 9, 11].includes(month) ? 30 : 31;
}

function shiftCalendarYear(parts: CalendarDateParts, offset: number) {
  const targetYear = parts.year + offset;
  if (!Number.isSafeInteger(targetYear) || targetYear < 1 || targetYear > 9999) {
    throw new RangeError("The resulting school calendar year must be between 0001 and 9999.");
  }
  const targetDay = Math.min(parts.day, daysInGregorianMonth(targetYear, parts.month));
  return formatCalendarDate({ year: targetYear, month: parts.month, day: targetDay });
}

/** Returns the calendar date for an instant in the explicitly supplied school timezone. */
export function schoolDateValueForTimezone(timeZone: string, instant: Date = new Date()) {
  return formatCalendarDate(datePartsInTimezone(timeZone, instant));
}

/** Returns a calendar date a whole number of years before the supplied instant in the school timezone. */
export function schoolDateValueYearsAgoForTimezone(years: number, timeZone: string, instant: Date = new Date()) {
  if (!Number.isSafeInteger(years) || years < 0) {
    throw new RangeError("The year offset must be a non-negative safe integer.");
  }
  return shiftCalendarYear(datePartsInTimezone(timeZone, instant), -years);
}

/** Returns a calendar date a whole number of years after the supplied instant in the school timezone. */
export function schoolDateValueYearsAheadForTimezone(years: number, timeZone: string, instant: Date = new Date()) {
  if (!Number.isSafeInteger(years) || years < 0) {
    throw new RangeError("The year offset must be a non-negative safe integer.");
  }
  return shiftCalendarYear(datePartsInTimezone(timeZone, instant), years);
}

/**
 * @deprecated Legacy system-wide IST wrapper. New school-scoped callers must
 * use schoolDateValueForTimezone with the authenticated school's timezone.
 */
export function schoolDateValue(instant: Date = new Date()) {
  return schoolDateValueForTimezone(LEGACY_SCHOOL_TIME_ZONE, instant);
}

/**
 * @deprecated Legacy system-wide IST wrapper. New school-scoped callers must
 * use schoolDateValueYearsAgoForTimezone with the authenticated school's timezone.
 */
export function schoolDateValueYearsAgo(years: number, instant: Date = new Date()) {
  return schoolDateValueYearsAgoForTimezone(years, LEGACY_SCHOOL_TIME_ZONE, instant);
}

/**
 * @deprecated Legacy system-wide IST wrapper. New school-scoped callers must
 * use schoolDateValueYearsAheadForTimezone with the authenticated school's timezone.
 */
export function schoolDateValueYearsAhead(years: number, instant: Date = new Date()) {
  return schoolDateValueYearsAheadForTimezone(years, LEGACY_SCHOOL_TIME_ZONE, instant);
}

/**
 * Formats a calendar DATE without interpreting it as an instant.
 * Supports PostgreSQL DATE values serialized either as YYYY-MM-DD or as
 * midnight-UTC timestamps by Go's time.Time JSON encoder.
 */
export function formatSchoolDateOnly(value: string, locale = "en-IN") {
  const match = /^(\\d{4})-(\\d{2})-(\\d{2})(?:T00:00:00(?:\\.0+)?(?:Z|\\+00:00))?$/.exec(value);
  if (!match) return value;

  const year = Number(match[1]);
  const month = Number(match[2]);
  const day = Number(match[3]);
  if (year < 1 || year > 9999 || month < 1 || month > 12 || day < 1 || day > daysInGregorianMonth(year, month)) {
    return value;
  }

  const calendarDate = new Date(0);
  calendarDate.setUTCFullYear(year, month - 1, day);
  calendarDate.setUTCHours(0, 0, 0, 0);
  return new Intl.DateTimeFormat(locale, {
    dateStyle: "medium",
    timeZone: "UTC",
    calendar: "gregory",
    numberingSystem: "latn",
  }).format(calendarDate);
}


/**
 * Formats an RFC3339 timestamp as a school-local instant.
 * When the school timezone is unresolved, preserve the source timestamp rather
 * than silently formatting it in the browser or machine timezone.
 */
export function formatSchoolTimestamp(value: string, timeZone: string | null, locale = "en-IN") {
  if (!timeZone) return value;
  const instant = new Date(value);
  if (!Number.isFinite(instant.getTime())) return value;
  return new Intl.DateTimeFormat(locale, {
    dateStyle: "medium",
    timeStyle: "short",
    timeZone,
    calendar: "gregory",
    numberingSystem: "latn",
  }).format(instant);
}
