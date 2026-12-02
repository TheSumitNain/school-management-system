import { useEffect } from "react";

const TOOLTIP_SELECTOR = "[data-tooltip]";
const TOOLTIP_CLASS = "app-tooltip";

export function GlobalTooltipLayer() {
  useEffect(() => {
    const tooltip = document.createElement("div");
    tooltip.className = TOOLTIP_CLASS;
    tooltip.setAttribute("role", "tooltip");
    tooltip.setAttribute("aria-hidden", "true");
    tooltip.hidden = true;
    document.body.appendChild(tooltip);

    let activeTarget: HTMLElement | null = null;

    function hide() {
      activeTarget = null;
      tooltip.hidden = true;
      tooltip.textContent = "";
    }

    function show(target: HTMLElement) {
      const message = target.dataset.tooltip?.trim();
      if (!message || target.matches(":disabled,[aria-disabled='true']")) return;
      activeTarget = target;
      tooltip.textContent = message;
      tooltip.hidden = false;

      const rect = target.getBoundingClientRect();
      const tip = tooltip.getBoundingClientRect();
      const gap = Number.parseFloat(getComputedStyle(document.documentElement).getPropertyValue("--tooltip-offset")) || 9;
      const margin = 8;
      const placement = target.dataset.tooltipPlacement;
      let left = rect.left + rect.width / 2 - tip.width / 2;
      let top = rect.top - tip.height - gap;

      if (placement === "right") {
        left = rect.right + gap;
        top = rect.top + rect.height / 2 - tip.height / 2;
        if (left + tip.width > window.innerWidth - margin) left = rect.left - tip.width - gap;
      } else if (top < margin) {
        top = rect.bottom + gap;
      }

      left = Math.max(margin, Math.min(left, window.innerWidth - tip.width - margin));
      top = Math.max(margin, Math.min(top, window.innerHeight - tip.height - margin));
      tooltip.style.left = `${Math.round(left)}px`;
      tooltip.style.top = `${Math.round(top)}px`;
    }

    function targetFrom(eventTarget: EventTarget | null): HTMLElement | null {
      if (!(eventTarget instanceof Element)) return null;
      return eventTarget.closest<HTMLElement>(TOOLTIP_SELECTOR);
    }

    function onPointerOver(event: PointerEvent) {
      const target = targetFrom(event.target);
      if (!target || target === activeTarget || target.contains(event.relatedTarget as Node | null)) return;
      show(target);
    }

    function onPointerOut(event: PointerEvent) {
      if (!activeTarget || activeTarget.contains(event.relatedTarget as Node | null)) return;
      hide();
    }

    function onFocusIn(event: FocusEvent) {
      const target = targetFrom(event.target);
      if (target) show(target);
    }

    function onFocusOut(event: FocusEvent) {
      if (activeTarget && activeTarget.contains(event.relatedTarget as Node | null)) return;
      hide();
    }

    function onKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") hide();
    }

    document.addEventListener("pointerover", onPointerOver);
    document.addEventListener("pointerout", onPointerOut);
    document.addEventListener("focusin", onFocusIn);
    document.addEventListener("focusout", onFocusOut);
    document.addEventListener("keydown", onKeyDown);
    window.addEventListener("scroll", hide, true);
    window.addEventListener("resize", hide);

    return () => {
      document.removeEventListener("pointerover", onPointerOver);
      document.removeEventListener("pointerout", onPointerOut);
      document.removeEventListener("focusin", onFocusIn);
      document.removeEventListener("focusout", onFocusOut);
      document.removeEventListener("keydown", onKeyDown);
      window.removeEventListener("scroll", hide, true);
      window.removeEventListener("resize", hide);
      tooltip.remove();
    };
  }, []);

  return null;
}
