import { useEffect, useId, useLayoutEffect, useMemo, useRef, useState, type KeyboardEvent as ReactKeyboardEvent } from "react";
import { createPortal } from "react-dom";
import { CalendarDays, ChevronLeft, ChevronRight } from "lucide-react";
import { useSchoolTimezone } from "../date/SchoolTimezoneContext";
import { schoolDateValueForTimezone } from "../date/schoolDate";
import "./DatePicker.css";

type Props = {
  value: string;
  onChange: (value: string) => void;
  ariaLabel: string;
  max?: string;
  min?: string;
  disabled?: boolean;
  invalid?: boolean;
  describedBy?: string;
  placeholder?: string;
  displayMode?: "date" | "month";
  withinModal?: boolean;
};

type CalendarView = "days" | "months" | "years";

const pad = (value: number) => String(value).padStart(2, "0");
const makeDate = (year: number, monthIndex: number, day = 1) => {
  const date = new Date(0);
  date.setUTCHours(0, 0, 0, 0);
  date.setUTCFullYear(year, monthIndex, day);
  return date;
};
const toISO = (date: Date) => `${String(date.getUTCFullYear()).padStart(4, "0")}-${pad(date.getUTCMonth() + 1)}-${pad(date.getUTCDate())}`;
const fromISO = (value: string) => {
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(value);
  if (!match) return null;
  const year = Number(match[1]);
  if (year < 1) return null;
  const date = makeDate(year, Number(match[2]) - 1, Number(match[3]));
  return toISO(date) === value ? date : null;
};
const todayAsDate = (todayValue: string | null) => {\n  if (todayValue) { const parsed = fromISO(todayValue); if (parsed) return parsed; }\n  const browserDate = new Date();\n  return makeDate(browserDate.getFullYear(), browserDate.getMonth(), browserDate.getDate());\n};
const startOfMonth = (date: Date) => makeDate(date.getUTCFullYear(), date.getUTCMonth(), 1);
const addMonths = (date: Date, amount: number) => makeDate(date.getUTCFullYear(), date.getUTCMonth() + amount, 1);
const daysInMonth = (year: number, monthIndex: number) => makeDate(year, monthIndex + 1, 0).getDate();
const withDayInMonth = (month: Date, day: number) =>
  makeDate(month.getUTCFullYear(), month.getUTCMonth(), Math.min(day, daysInMonth(month.getUTCFullYear(), month.getUTCMonth())));
const isWithinBounds = (date: Date, min?: string, max?: string) => {
  const iso = toISO(date);
  return (!min || iso >= min) && (!max || iso <= max);
};
const clampToBounds = (date: Date, min?: string, max?: string) => {
  const iso = toISO(date);
  if (min && iso < min) return fromISO(min) ?? date;
  if (max && iso > max) return fromISO(max) ?? date;
  return date;
};
const monthHasAvailableDate = (month: Date, min?: string, max?: string) => {
  const first = toISO(startOfMonth(month));
  const last = toISO(makeDate(month.getUTCFullYear(), month.getUTCMonth() + 1, 0));
  return (!min || last >= min) && (!max || first <= max);
};
const yearHasAvailableDate = (year: number, min?: string, max?: string) =>
  (!min || year >= Number(min.slice(0, 4))) && (!max || year <= Number(max.slice(0, 4)));

export function DatePicker({ value, onChange, ariaLabel, max, min, disabled = false, invalid = false, describedBy, placeholder = "Choose date", displayMode = "date", withinModal = false }: Props) {
  const selected = fromISO(value);
  const { timeZone, configured } = useSchoolTimezone();
  const today = configured && timeZone ? schoolDateValueForTimezone(timeZone) : null;
  const rootRef = useRef<HTMLDivElement>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const popoverRef = useRef<HTMLDivElement>(null);


  const dayRefs = useRef(new Map<string, HTMLButtonElement>());
  const yearRefs = useRef(new Map<number, HTMLButtonElement>());
  const monthRefs = useRef(new Map<number, HTMLButtonElement>());
  const shouldFocusActiveDate = useRef(false);
  const shouldFocusActiveYear = useRef(false);
  const shouldFocusActiveMonth = useRef(false);
  const shouldRestoreTriggerFocus = useRef(false);
  const gridId = useId();
  const [open, setOpen] = useState(false);
  const [view, setView] = useState<CalendarView>("days");
  const [visibleMonth, setVisibleMonth] = useState(() => startOfMonth(selected ?? todayAsDate(today)));
  const [activeDate, setActiveDate] = useState(() => toISO(clampToBounds(selected ?? todayAsDate(today), min, max)));
  const year = visibleMonth.getUTCFullYear();
  const monthLabel = visibleMonth.toLocaleDateString(undefined, { month: "long", timeZone: "UTC" });
  const yearRangeStart = Math.floor(year / 10) * 10;
  const minYear = min ? Number(min.slice(0, 4)) : 1;
  const maxYear = max ? Number(max.slice(0, 4)) : 2100;
  const firstWeekday = (visibleMonth.getUTCDay() + 6) % 7;
  const visibleDaysInMonth = daysInMonth(year, visibleMonth.getUTCMonth());
  const weeks = useMemo(() => {
    const days = [
      ...Array.from({ length: firstWeekday }, () => null as number | null),
      ...Array.from({ length: visibleDaysInMonth }, (_, index) => index + 1),
    ];
    while (days.length % 7 !== 0) days.push(null);
    return Array.from({ length: days.length / 7 }, (_, index) => days.slice(index * 7, index * 7 + 7));
  }, [firstWeekday, visibleDaysInMonth]);

  useLayoutEffect(() => {
    if (!open || !withinModal) return;
    const root = rootRef.current;
    const trigger = triggerRef.current;
    const popover = popoverRef.current;
    const modal = root?.closest<HTMLElement>(".app-modal");
    const modalContent = root?.closest<HTMLElement>(".app-modal-content");
    if (!trigger || !popover || !modal || !modalContent) return;

    const placePopover = () => {
      const contentBounds = modalContent.getBoundingClientRect();
      const modalBounds = modal.getBoundingClientRect();
      const triggerBounds = trigger.getBoundingClientRect();
      const width = Math.max(180, Math.min(296, contentBounds.width - 24, window.innerWidth - 16));
      popover.style.position = "absolute";
      popover.style.top = "0px";
      popover.style.left = "0px";
      popover.style.width = `${width}px`;
      popover.style.maxHeight = "none";
      popover.style.overflowY = "visible";

      const naturalHeight = popover.getBoundingClientRect().height;
      const maxHeight = Math.max(140, contentBounds.height - 16);
      const height = Math.min(naturalHeight, maxHeight);
      const below = contentBounds.bottom - triggerBounds.bottom - 8;
      const above = triggerBounds.top - contentBounds.top - 8;
      let top = triggerBounds.bottom + 5;
      if (below < height && above >= height) top = triggerBounds.top - height - 5;
      else if (below < height) top = Math.max(contentBounds.top + 8, contentBounds.bottom - height - 8);
      const maxLeft = Math.min(contentBounds.right - width - 12, window.innerWidth - width - 8);
      const left = Math.max(Math.min(contentBounds.left + 12, maxLeft), Math.min(triggerBounds.left, maxLeft));
      top = Math.max(8, Math.min(top, window.innerHeight - height - 8));

      popover.style.left = `${left - modalBounds.left}px`;
      popover.style.top = `${top - modalBounds.top}px`;
      popover.style.maxHeight = `${maxHeight}px`;
      popover.style.overflowY = naturalHeight > maxHeight ? "auto" : "visible";
    };

    placePopover();
    modalContent.addEventListener("scroll", placePopover, true);
    window.addEventListener("resize", placePopover);
    return () => {
      modalContent.removeEventListener("scroll", placePopover, true);
      window.removeEventListener("resize", placePopover);
    };
  }, [open, withinModal, view, visibleMonth, year]);

  useEffect(() => {
    if (shouldFocusActiveYear.current) {
      yearRefs.current.get(year)?.focus();
      shouldFocusActiveYear.current = false;
    }
    if (shouldFocusActiveMonth.current) {
      monthRefs.current.get(visibleMonth.getUTCMonth())?.focus();
      shouldFocusActiveMonth.current = false;
    }
    if (shouldFocusActiveDate.current) {
      dayRefs.current.get(activeDate)?.focus();
      shouldFocusActiveDate.current = false;
    }
    if (!open && shouldRestoreTriggerFocus.current) {
      triggerRef.current?.focus();
      shouldRestoreTriggerFocus.current = false;
    }
  }, [activeDate, open, view, year]);

  useEffect(() => {
    if (!open) return;
    const closeOnOutsidePointer = (event: PointerEvent) => {
      if (event.target instanceof Node && !rootRef.current?.contains(event.target) && !popoverRef.current?.contains(event.target)) setOpen(false);
    };
    const closeOnEscape = (event: globalThis.KeyboardEvent) => {
      if (event.key === "Escape") {
        event.preventDefault();
        event.stopImmediatePropagation();
        shouldRestoreTriggerFocus.current = true;
        setOpen(false);
      }
    };
    document.addEventListener("pointerdown", closeOnOutsidePointer);
    document.addEventListener("keydown", closeOnEscape, true);
    return () => {
      document.removeEventListener("pointerdown", closeOnOutsidePointer);
      document.removeEventListener("keydown", closeOnEscape, true);
    };
  }, [open]);

  function openCalendar() {
    const initial = clampToBounds(selected ?? todayAsDate(today), min, max);
    setVisibleMonth(startOfMonth(initial));
    setActiveDate(toISO(initial));
    setView("days");
    shouldFocusActiveDate.current = displayMode === "date";
    setOpen(true);
  }

  function changeMonth(offset: number) {
    const nextMonth = addMonths(visibleMonth, offset);
    if (!monthHasAvailableDate(nextMonth, min, max)) return;
    const preferredDay = fromISO(activeDate)?.getUTCDate() ?? 1;
    const nextDate = clampToBounds(withDayInMonth(nextMonth, preferredDay), min, max);
    setVisibleMonth(nextMonth);
    setActiveDate(toISO(nextDate));
    shouldFocusActiveDate.current = true;
  }

  function changeYear(nextYear: number) {
    if (!yearHasAvailableDate(nextYear, min, max)) return;
    const nextMonth = makeDate(nextYear, visibleMonth.getUTCMonth(), 1);
    const nextDate = clampToBounds(withDayInMonth(nextMonth, fromISO(activeDate)?.getUTCDate() ?? 1), min, max);
    setVisibleMonth(startOfMonth(nextDate));
    setActiveDate(toISO(nextDate));
    setView("days");
    shouldFocusActiveDate.current = true;
  }

  function changeDecade(offset: number) {
    const nextStart = yearRangeStart + offset * 10;
    if (nextStart + 9 < minYear || nextStart > maxYear) return;
    const firstAvailable = Math.max(nextStart, minYear);
    const nextYear = Math.min(Math.max(year, firstAvailable), Math.min(nextStart + 9, maxYear));
    const nextMonth = makeDate(nextYear, visibleMonth.getUTCMonth(), 1);
    const nextDate = clampToBounds(withDayInMonth(nextMonth, fromISO(activeDate)?.getUTCDate() ?? 1), min, max);
    setVisibleMonth(startOfMonth(nextDate));
    setActiveDate(toISO(nextDate));
    setView("years");
    shouldFocusActiveYear.current = true;
  }

  function closeAndRestoreFocus() {
    shouldRestoreTriggerFocus.current = true;
    setOpen(false);
  }

  function chooseDay(date: Date) {
    if (!isWithinBounds(date, min, max)) return;
    onChange(toISO(date));
    closeAndRestoreFocus();
  }

  function handleDayKeyDown(event: ReactKeyboardEvent<HTMLButtonElement>, date: Date) {
    let next: Date | null = null;
    switch (event.key) {
      case "ArrowLeft": next = makeDate(date.getUTCFullYear(), date.getUTCMonth(), date.getUTCDate() - 1); break;
      case "ArrowRight": next = makeDate(date.getUTCFullYear(), date.getUTCMonth(), date.getUTCDate() + 1); break;
      case "ArrowUp": next = makeDate(date.getUTCFullYear(), date.getUTCMonth(), date.getUTCDate() - 7); break;
      case "ArrowDown": next = makeDate(date.getUTCFullYear(), date.getUTCMonth(), date.getUTCDate() + 7); break;
      case "Home": next = makeDate(date.getUTCFullYear(), date.getUTCMonth(), date.getUTCDate() - ((date.getUTCDay() + 6) % 7)); break;
      case "End": next = makeDate(date.getUTCFullYear(), date.getUTCMonth(), date.getUTCDate() + (6 - ((date.getUTCDay() + 6) % 7))); break;
      case "PageUp": next = withDayInMonth(addMonths(date, event.shiftKey ? -12 : -1), date.getUTCDate()); break;
      case "PageDown": next = withDayInMonth(addMonths(date, event.shiftKey ? 12 : 1), date.getUTCDate()); break;
      default: return;
    }
    event.preventDefault();
    const bounded = clampToBounds(next, min, max);
    setVisibleMonth(startOfMonth(bounded));
    setActiveDate(toISO(bounded));
    shouldFocusActiveDate.current = true;
  }

  const calendarPopover = open ? (
        <div ref={popoverRef} className={`app-date-popover${withinModal ? " app-date-popover-modal" : ""}`} role="dialog" aria-label={`Choose ${ariaLabel.toLowerCase()}`} onClick={event => event.preventDefault()}>
          <div className="app-date-header">
            {view === "days" && (
              <>
                {displayMode === "date" && <button type="button" onClick={() => changeMonth(-1)} aria-label="Previous month" disabled={!monthHasAvailableDate(addMonths(visibleMonth, -1), min, max)}><ChevronLeft size={17}/></button>}
                <div className="app-date-heading" id={gridId}>
                  <button type="button" className="app-date-view-button" onClick={() => { setView("months"); shouldFocusActiveMonth.current = true; }} aria-label="Choose month">{monthLabel}</button>
                  <button type="button" className="app-date-view-button" onClick={() => { setView("years"); shouldFocusActiveYear.current = true; }} aria-label="Choose year">{year}</button>
                </div>
                {displayMode === "date" && <button type="button" onClick={() => changeMonth(1)} aria-label="Next month" disabled={!monthHasAvailableDate(addMonths(visibleMonth, 1), min, max)}><ChevronRight size={17}/></button>}
              </>
            )}
            {view === "months" && (
              <>
                <button type="button" onClick={() => changeYear(year - 1)} aria-label="Previous year" disabled={!yearHasAvailableDate(year - 1, min, max)}><ChevronLeft size={17}/></button>
                <button type="button" className="app-date-view-button" onClick={() => { setView("years"); shouldFocusActiveYear.current = true; }} aria-label="Choose year">{year}</button>
                <button type="button" onClick={() => changeYear(year + 1)} aria-label="Next year" disabled={!yearHasAvailableDate(year + 1, min, max)}><ChevronRight size={17}/></button>
              </>
            )}
            {view === "years" && (
              <>
                <button type="button" onClick={() => changeDecade(-1)} aria-label="Previous decade" disabled={yearRangeStart <= minYear}><ChevronLeft size={17}/></button>
                <strong aria-live="polite">{Math.max(yearRangeStart, minYear)}–{Math.min(yearRangeStart + 9, maxYear)}</strong>
                <button type="button" onClick={() => changeDecade(1)} aria-label="Next decade" disabled={yearRangeStart + 9 >= maxYear}><ChevronRight size={17}/></button>
              </>
            )}
          </div>

          {view === "days" && displayMode === "date" && (
            <div className="app-date-grid" role="grid" aria-labelledby={gridId}>
              <div className="app-date-row app-date-weekdays" role="row">
                {["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"].map(day => <span key={day} className="app-date-weekday" role="columnheader">{day}</span>)}
              </div>
              {weeks.map((week, weekIndex) => (
                <div className="app-date-row" role="row" key={weekIndex}>
                  {week.map((day, dayIndex) => {
                    if (day === null) return <span key={`empty-${weekIndex}-${dayIndex}`} className="app-date-empty" role="gridcell" aria-disabled="true" />;
                    const date = makeDate(year, visibleMonth.getUTCMonth(), day);
                    const iso = toISO(date);
                    const unavailable = !isWithinBounds(date, min, max);
                    const isSelected = iso === value;
                    return (
                      <div key={iso} role="gridcell" aria-selected={isSelected} aria-disabled={unavailable || undefined}>
                        <button
                          ref={element => { if (element) dayRefs.current.set(iso, element); else dayRefs.current.delete(iso); }}
                          type="button"
                          tabIndex={iso === activeDate && !unavailable ? 0 : -1}
                          aria-label={date.toLocaleDateString(undefined, { weekday: "long", day: "numeric", month: "long", year: "numeric", timeZone: "UTC" })}
                          aria-current={iso === today ? "date" : undefined}
                          disabled={unavailable}
                          className="app-date-day"
                          onKeyDown={event => handleDayKeyDown(event, date)}
                          onClick={() => chooseDay(date)}
                        >{day}</button>
                      </div>
                    );
                  })}
                </div>
              ))}
            </div>
          )}

          {(view === "months" || (view === "days" && displayMode === "month")) && (
            <div className="app-date-choice-grid app-date-month-grid" role="group" aria-label="Months">
              {Array.from({ length: 12 }, (_, monthIndex) => {
                const monthDate = makeDate(year, monthIndex, 1);
                const unavailable = !monthHasAvailableDate(monthDate, min, max);
                return <button key={monthIndex} ref={element => { if (element) monthRefs.current.set(monthIndex, element); else monthRefs.current.delete(monthIndex); }} type="button" className="app-date-choice" disabled={unavailable} aria-pressed={monthIndex === visibleMonth.getUTCMonth()} onClick={() => {
                  const nextMonth = makeDate(year, monthIndex, 1);
                  const nextDate = clampToBounds(withDayInMonth(nextMonth, fromISO(activeDate)?.getUTCDate() ?? 1), min, max);
                  setVisibleMonth(startOfMonth(nextDate));
                  setActiveDate(toISO(nextDate));
                  if (displayMode === "month") {
                    onChange(toISO(startOfMonth(nextDate)));
                    closeAndRestoreFocus();
                  } else {
                    setView("days");
                    shouldFocusActiveDate.current = true;
                  }
                }}>{monthDate.toLocaleDateString(undefined, { month: "short", timeZone: "UTC" })}</button>;
              })}
            </div>
          )}

          {view === "years" && (
            <div className="app-date-choice-grid app-date-year-grid" role="group" aria-label="Years">
              {Array.from({ length: 10 }, (_, index) => yearRangeStart + index).map(itemYear => {
                const unavailable = itemYear < minYear || itemYear > maxYear || !yearHasAvailableDate(itemYear, min, max);
                return <button key={itemYear} ref={element => { if (element) yearRefs.current.set(itemYear, element); else yearRefs.current.delete(itemYear); }} type="button" className="app-date-choice" disabled={unavailable} aria-pressed={itemYear === year} onClick={() => { changeYear(itemYear); setView("days"); }}>{itemYear}</button>;
              })}
            </div>
          )}

          {displayMode === "date" && <div className="app-date-footer">
            <button type="button" onClick={() => { onChange(""); closeAndRestoreFocus(); }} disabled={!value}>Clear date</button>
            {today && <button type="button" onClick={() => { const current = todayAsDate(today); if (isWithinBounds(current, min, max)) onChange(today); setVisibleMonth(startOfMonth(current)); setView("days"); closeAndRestoreFocus(); }} disabled={!isWithinBounds(todayAsDate(today), min, max)}>Today</button>}
          </div>}
        </div>
  ) : null;

  const modalPortalTarget = withinModal ? rootRef.current?.closest<HTMLElement>(".app-modal") : null;

  return (
    <div ref={rootRef} className="app-date-picker">
      <button
        ref={triggerRef}
        type="button"
        className="app-date-trigger"
        aria-label={ariaLabel}
        aria-invalid={invalid || undefined}
        aria-describedby={describedBy}
        aria-haspopup="dialog"
        aria-expanded={open}
        disabled={disabled}
        onClick={() => open ? setOpen(false) : openCalendar()}
      >
        <span className={selected ? "" : "app-date-placeholder"}>{selected ? selected.toLocaleDateString("en-IN", displayMode === "month" ? { month: "short", year: "numeric", timeZone: "UTC" } : { day: "2-digit", month: "short", year: "numeric", timeZone: "UTC" }) : placeholder}</span>
        <CalendarDays size={16} aria-hidden="true" />
      </button>
      {open && !withinModal && calendarPopover}
      {withinModal && calendarPopover && createPortal(calendarPopover, modalPortalTarget ?? document.body)}
    </div>
  );
}