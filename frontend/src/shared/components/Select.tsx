import { useEffect, useId, useMemo, useRef, useState, type CSSProperties, type KeyboardEvent as ReactKeyboardEvent, type ReactNode } from "react";
import { createPortal } from "react-dom";
import { Check, ChevronDown } from "lucide-react";
import "./Select.css";

export type SelectOption = { value: string; label: string; disabled?: boolean };

type Props = {
  value: string;
  options: SelectOption[];
  onChange: (value: string) => void;
  placeholder?: string;
  disabled?: boolean;
  ariaLabel: string;
  className?: string;
  invalid?: boolean;
  required?: boolean;
  describedBy?: string;
  dropdownFooter?: ReactNode;
};

export function Select({
  value, options, onChange, placeholder = "Select an option", disabled = false,
  ariaLabel, className = "", invalid = false, required = false, describedBy, dropdownFooter,
}: Props) {
  const generatedID = useId();
  const [open, setOpen] = useState(false);
  const [activeIndex, setActiveIndex] = useState(0);
  const rootRef = useRef<HTMLDivElement>(null);
  const popupRef = useRef<HTMLDivElement>(null);
  const [popupStyle, setPopupStyle] = useState<CSSProperties>({});
  const optionRefs = useRef<Array<HTMLButtonElement | null>>([]);
  const previousValue = useRef(value);
  const selected = options.find(option => option.value === value);
  const enabledOptions = useMemo(
    () => options.map((option, index) => ({ option, index })).filter(item => !item.option.disabled),
    [options],
  );

  useEffect(() => {
    if (previousValue.current !== value) {
      previousValue.current = value;
      setOpen(false);
    }
  }, [value]);

  useEffect(() => {
    if (!open) return;
    const closeOnOutsidePointer = (event: PointerEvent) => {
      if (!(event.target instanceof Node) || rootRef.current?.contains(event.target) || popupRef.current?.contains(event.target)) return;
      // Preserve the open list when the user grabs the containing dialog's scrollbar.
      const modal = rootRef.current?.closest(".app-modal");
      if (modal && event.target === modal) return;
      setOpen(false);
    };
    const modal = rootRef.current?.closest<HTMLElement>(".app-modal");
    const preventModalScroll = (event: WheelEvent | TouchEvent) => event.preventDefault();
    const closeOnEscape = (event: globalThis.KeyboardEvent) => {
      if (event.key === "Escape") {
        // Run before the shared Modal's document listener so Escape dismisses
        // the popup without also dismissing the containing dialog.
        event.preventDefault();
        event.stopPropagation();
        setOpen(false);
        rootRef.current?.querySelector<HTMLButtonElement>(".app-select-trigger")?.focus();
      }
    };
    document.addEventListener("pointerdown", closeOnOutsidePointer);
    document.addEventListener("keydown", closeOnEscape, true);
    modal?.addEventListener("wheel", preventModalScroll, { passive: false });
    modal?.addEventListener("touchmove", preventModalScroll, { passive: false });
    return () => {
      document.removeEventListener("pointerdown", closeOnOutsidePointer);
      document.removeEventListener("keydown", closeOnEscape, true);
      modal?.removeEventListener("wheel", preventModalScroll);
      modal?.removeEventListener("touchmove", preventModalScroll);
    };
  }, [open]);

  useEffect(() => {
    if (!open) return;
    const updatePopupPosition = () => {
      const trigger = rootRef.current?.querySelector<HTMLButtonElement>(".app-select-trigger");
      if (!trigger) return;
      const rect = trigger.getBoundingClientRect();
      const viewportPadding = 8;
      const gap = 5;
      const maxHeight = Math.min(280, window.innerHeight * 0.45);
      const modal = rootRef.current?.closest<HTMLElement>(".app-modal");
      const bounds = modal?.getBoundingClientRect();
      // Keep the popup inside the visible dialog area, not merely inside the
      // browser viewport. This prevents it hanging below the modal on short screens.
      const upperBound = Math.max(viewportPadding, bounds?.top ?? viewportPadding);
      const lowerBound = Math.min(window.innerHeight - viewportPadding, bounds?.bottom ?? window.innerHeight - viewportPadding);
      const below = Math.max(0, lowerBound - rect.bottom - gap);
      const above = Math.max(0, rect.top - upperBound - gap);
      const placeAbove = below < Math.min(180, maxHeight) && above > below;
      const availableHeight = Math.max(0, Math.min(maxHeight, placeAbove ? above : below));
      const width = Math.min(Math.max(rect.width, 220), window.innerWidth - viewportPadding * 2);
      const left = Math.max(viewportPadding, Math.min(rect.left, window.innerWidth - width - viewportPadding));
      setPopupStyle({
        position: "fixed",
        left,
        width,
        fontSize: window.getComputedStyle(trigger).fontSize,
        maxHeight: availableHeight,
        ...(placeAbove ? { bottom: window.innerHeight - rect.top + gap, top: "auto" } : { top: rect.bottom + gap, bottom: "auto" }),
      });
    };
    updatePopupPosition();
    window.addEventListener("resize", updatePopupPosition);
    window.addEventListener("scroll", updatePopupPosition, true);
    return () => {
      window.removeEventListener("resize", updatePopupPosition);
      window.removeEventListener("scroll", updatePopupPosition, true);
    };
  }, [open, options.length, dropdownFooter]);

  useEffect(() => {
    if (open) optionRefs.current[activeIndex]?.focus();
  }, [open, activeIndex]);

  function openAt(index: number) {
    const next = enabledOptions[index];
    if (!next) return;
    setActiveIndex(next.index);
    setOpen(true);
  }

  function move(direction: 1 | -1) {
    const current = enabledOptions.findIndex(item => item.index === activeIndex);
    const next = Math.max(0, Math.min(enabledOptions.length - 1, current + direction));
    if (enabledOptions[next]) setActiveIndex(enabledOptions[next].index);
  }

  function handleTriggerKeyDown(event: ReactKeyboardEvent<HTMLButtonElement>) {
    if (disabled) return;
    if (event.key === "ArrowDown" || event.key === "ArrowUp") {
      event.preventDefault();
      const current = enabledOptions.findIndex(item => item.option.value === value);
      openAt(current >= 0 ? current : 0);
    } else if (event.key === "Enter" || event.key === " ") {
      event.preventDefault();
      if (!open) openAt(Math.max(0, enabledOptions.findIndex(item => item.option.value === value)));
      else setOpen(false);
    }
  }

  function handleOptionKeyDown(event: React.KeyboardEvent<HTMLButtonElement>, index: number) {
    if (event.key === "ArrowDown" || event.key === "ArrowUp") {
      event.preventDefault();
      move(event.key === "ArrowDown" ? 1 : -1);
    } else if (event.key === "Home" || event.key === "End") {
      event.preventDefault();
      const target = event.key === "Home" ? enabledOptions[0] : enabledOptions[enabledOptions.length - 1];
      if (target) setActiveIndex(target.index);
    } else if (event.key === "Enter" || event.key === " ") {
      event.preventDefault();
      const option = options[index];
      if (option && !option.disabled) {
        onChange(option.value);
        setOpen(false);
        rootRef.current?.querySelector<HTMLButtonElement>(".app-select-trigger")?.focus();
      }
    } else if (event.key === "Tab") {
      setOpen(false);
    }
  }

  return (
    <div ref={rootRef} className={`app-select ${className}`} data-disabled={disabled || undefined}>
      <button
        type="button"
        className="app-select-trigger"
        aria-label={ariaLabel}
        aria-invalid={invalid || undefined}
        aria-required={required || undefined}
        aria-describedby={describedBy}
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-controls={generatedID}
        disabled={disabled}
        onClick={() => open ? setOpen(false) : openAt(Math.max(0, enabledOptions.findIndex(item => item.option.value === value)))}
        onKeyDown={handleTriggerKeyDown}
      >
        <span className={selected ? "app-select-value" : "app-select-placeholder"}>{selected?.label ?? placeholder}</span>
        <ChevronDown size={15} aria-hidden="true" />
      </button>
      {open && createPortal(
        <div ref={popupRef} className="app-select-popup" style={popupStyle}>
          <div className="app-select-scroll-area" style={{ maxHeight: Math.max(0, Number(popupStyle.maxHeight ?? 0) - 12) }}>
          <div id={generatedID} className="app-select-options" role="listbox" aria-label={ariaLabel}>
            {options.map((option, index) => (
              <button
                key={option.value}
                ref={element => { optionRefs.current[index] = element; }}
                type="button"
                role="option"
                aria-selected={option.value === value}
                disabled={option.disabled}
                className="app-select-option"
                tabIndex={activeIndex === index ? 0 : -1}
                onClick={event => { event.preventDefault(); event.stopPropagation(); setOpen(false); onChange(option.value); rootRef.current?.querySelector<HTMLButtonElement>(".app-select-trigger")?.focus(); }}
                onKeyDown={event => handleOptionKeyDown(event, index)}
                onMouseEnter={() => !option.disabled && setActiveIndex(index)}
              >
                <span>{option.label}</span>
                {option.value === value && <Check size={14} aria-hidden="true" />}
              </button>
            ))}
          </div>
          {dropdownFooter ? <div className="app-select-popup-footer">{dropdownFooter}</div> : null}
          </div>
        </div>,
        document.body,
      )}
    </div>
  );
}
