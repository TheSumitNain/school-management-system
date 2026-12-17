import { useEffect, useId, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { Info } from "lucide-react";
import "./FieldLabel.css";

type Props = {
  label: string;
  required?: boolean;
  conditional?: boolean;
  status?: "required" | "optional" | "conditional" | "none";
  hint?: string;
};

export function FieldLabel({ label, required = false, conditional = false, status, hint }: Props) {
  const hintID = useId();
  const triggerRef = useRef<HTMLButtonElement>(null);
  const pointerInteractionRef = useRef(false);
  const hoverOpenedRef = useRef(false);
  const [hintOpen, setHintOpen] = useState(false);
  const [position, setPosition] = useState({ top: 0, left: 0 });
  const resolvedStatus = status ?? (required ? "required" : conditional ? "conditional" : "optional");
  const statusText = resolvedStatus === "required" ? "*" : resolvedStatus === "conditional" ? "Required when used" : "(Optional)";

  useEffect(() => {
    if (!hintOpen) return;
    const updatePosition = () => {
      const rect = triggerRef.current?.getBoundingClientRect();
      if (!rect) return;
      const width = Math.min(270, window.innerWidth - 24);
      const left = Math.max(12, Math.min(rect.left, window.innerWidth - width - 12));
      const tooltipHeight = document.getElementById(hintID)?.getBoundingClientRect().height ?? 96;
      const top = rect.bottom + tooltipHeight + 12 <= window.innerHeight
        ? rect.bottom + 8
        : Math.max(8, rect.top - tooltipHeight - 8);
      setPosition({ top, left });
    };
    updatePosition();
    window.addEventListener("resize", updatePosition);
    window.addEventListener("scroll", updatePosition, true);
    return () => {
      window.removeEventListener("resize", updatePosition);
      window.removeEventListener("scroll", updatePosition, true);
    };
  }, [hintOpen]);

  return (
    <span className="app-field-label">
      <span className="app-field-label__name">{label}</span>
      {resolvedStatus !== "none" && <span className={"app-field-label__status" + (resolvedStatus === "required" || resolvedStatus === "conditional" ? " is-required" : "")} aria-label={resolvedStatus === "required" ? "Required" : resolvedStatus === "conditional" ? "Required when used" : "Optional"} title={resolvedStatus === "required" ? "Required" : resolvedStatus === "conditional" ? "Required when used" : "Optional"}>{statusText}</span>}
      {hint && (
        <span className="app-field-hint">
          <button
            ref={triggerRef}
            type="button"
            className="app-field-hint__trigger"
            aria-label={"Help for " + label}
            aria-expanded={hintOpen}
            aria-describedby={hintOpen ? hintID : undefined}
            onPointerDown={() => { pointerInteractionRef.current = true; }}
            onPointerCancel={() => { pointerInteractionRef.current = false; }}
            onMouseEnter={() => { hoverOpenedRef.current = true; setHintOpen(true); }}
            onMouseLeave={() => {
              hoverOpenedRef.current = false;
              if (document.activeElement !== triggerRef.current) setHintOpen(false);
            }}
            onFocus={() => { if (!pointerInteractionRef.current) setHintOpen(true); }}
            onBlur={() => { pointerInteractionRef.current = false; setHintOpen(false); }}
            onClick={() => {
              pointerInteractionRef.current = false;
              if (hoverOpenedRef.current) {
                hoverOpenedRef.current = false;
                setHintOpen(true);
                return;
              }
              setHintOpen(open => !open);
            }}
            onKeyDown={event => {
              if (event.key === "Escape" && hintOpen) {
                event.preventDefault();
                event.stopPropagation();
                setHintOpen(false);
              }
              if (event.key === "Enter" || event.key === " ") {
                event.preventDefault();
                setHintOpen(true);
              }
            }}
          >
            <Info size={14} aria-hidden="true" />
          </button>
          {hintOpen && createPortal(
            <span className="app-field-hint__tooltip" id={hintID} role="tooltip" style={{ top: position.top, left: position.left }}>{hint}</span>,
            document.body,
          )}
        </span>
      )}
    </span>
  );
}
