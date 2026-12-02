import React from "react";
import ReactDOM from "react-dom/client";
import App from "./App";
import { GlobalTooltipLayer } from "./shared/components/GlobalTooltipLayer";
import { AppProviders } from "./app/providers";
import "./styles/tokens.css";
import "./styles.css";
import "./styles/theme-overrides.css";
import { AppErrorBoundary } from "./app/ErrorBoundary";

// Native labels forward clicks from their empty area to the first labelable
// descendant. That is useful for text inputs, but can unexpectedly open custom
// button-based Select/DatePicker controls. Keep those controls clickable only
// inside their own visible hit area while preserving normal input-label behavior.
document.addEventListener("click", event => {
  const target = event.target;
  if (!(target instanceof Element)) return;
  const label = target.closest("label");
  if (!label || !label.querySelector(".app-select, .app-date-picker")) return;
  if (target.closest(".app-select, .app-date-picker, .app-field-hint, button, input:not([type='hidden']), select, textarea")) return;
  event.preventDefault();
}, true);

ReactDOM.createRoot(document.getElementById("root")!).render(
  <React.StrictMode>
    <AppErrorBoundary>
      <AppProviders>
        <App />
        <GlobalTooltipLayer />
      </AppProviders>
    </AppErrorBoundary>
  </React.StrictMode>,
);
