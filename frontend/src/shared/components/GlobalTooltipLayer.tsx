import { useEffect } from "react";

const TOOLTIP_SELECTOR = "[data-tooltip]";
const NATIVE_TITLE_SELECTOR = "[title]";
const TOOLTIP_CLASS = "app-tooltip";
const TOOLTIP_ID = "app-global-tooltip";

export function GlobalTooltipLayer() {
  useEffect(() => {
    const tooltip = document.createElement("div");
    tooltip.id = TOOLTIP_ID;
    tooltip.className = TOOLTIP_CLASS;
    tooltip.setAttribute("role", "tooltip");
    tooltip.setAttribute("aria-hidden", "true");
    tooltip.hidden = true;
    document.body.appendChild(tooltip);

    let activeTarget: HTMLElement | null = null;
    let previousDescribedBy: string | null = null;

    function migrateNativeTitle(element: Element) {
      if (!(element instanceof HTMLElement) || !element.hasAttribute("title")) return;
      const nativeTitle = element.getAttribute("title")?.trim();
      if (nativeTitle && !element.hasAttribute("data-tooltip")) {
        element.setAttribute("data-tooltip", nativeTitle);
      }
      element.removeAttribute("title");
    }

    function migrateTitles(root: ParentNode) {
      if (root instanceof Element) migrateNativeTitle(root);
      root.querySelectorAll<HTMLElement>(NATIVE_TITLE_SELECTOR).forEach(migrateNativeTitle);
    }

    // Normalize existing and future native title attributes into the shared
    // tooltip system, including lazy-loaded pages, dialogs and table actions.
    migrateTitles(document);
    const titleObserver = new MutationObserver(records => {
      for (const record of records) {
        if (record.type === "attributes" && record.target instanceof Element) {
          migrateNativeTitle(record.target);
          continue;
        }
        record.addedNodes.forEach(node => {
          if (node instanceof Element) migrateTitles(node);
        });
      }
    });
    titleObserver.observe(document.body, {
      subtree: true,
      childList: true,
      attributes: true,
      attributeFilter: ["title"],
    });

    function hide() {
      if (activeTarget) {
        if (previousDescribedBy === null) activeTarget.removeAttribute("aria-describedby");
        else activeTarget.setAttribute("aria-describedby", previousDescribedBy);
      }
      activeTarget = null;
      previousDescribedBy = null;
      tooltip.hidden = true;
      tooltip.setAttribute("aria-hidden", "true");
      tooltip.textContent = "";
    }

    function show(target: HTMLElement) {
      const message = target.dataset.tooltip?.trim();
      if (!message || target.matches(":disabled,[aria-disabled='true']")) return;
      if (activeTarget !== target) {
        hide();
        activeTarget = target;
        previousDescribedBy = target.getAttribute("aria-describedby");
      }
      tooltip.textContent = message;
      tooltip.hidden = false;
      tooltip.setAttribute("aria-hidden", "false");
      const describedBy = new Set((previousDescribedBy ?? "").split(/\s+/).filter(Boolean));
      describedBy.add(TOOLTIP_ID);
      target.setAttribute("aria-describedby", Array.from(describedBy).join(" "));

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
      const target = eventTarget.closest<HTMLElement>(TOOLTIP_SELECTOR);
      return target instanceof HTMLElement ? target : null;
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
      titleObserver.disconnect();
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
