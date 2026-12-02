import { Clock3, Monitor, Moon, Sun } from "lucide-react";
import { notifyToast } from "../../../shared/notifications";
import { useThemeStore, type ThemePalette, type ThemePreference } from "../../theme/theme-store";

const modes: { value: ThemePreference; label: string; description: string; icon: typeof Sun }[] = [
  { value: "light", label: "Light", description: "A bright, clear workspace.", icon: Sun },
  { value: "dark", label: "Dark", description: "A darker interface for low-light use.", icon: Moon },
  { value: "system", label: "System", description: "Follow your device appearance setting.", icon: Monitor },
  { value: "schedule", label: "Automatic schedule", description: "Switch between Light and Dark at set times.", icon: Clock3 },
];
const darkSidebarPalettes: { value: ThemePalette; label: string }[] = [
  { value: "royal", label: "Royal Blue" },
  { value: "ocean", label: "Ocean Teal" },
  { value: "slate", label: "Slate" },
  { value: "forest", label: "Forest" },
];
const premiumPalettes: { value: ThemePalette; label: string }[] = [
  { value: "amethyst", label: "Amethyst" },
  { value: "mauve", label: "Mauve" },
  { value: "champagne", label: "Champagne Gold" },
  { value: "rose", label: "Soft Rose" },
];

export function SettingsPage() {
  const preference = useThemeStore((state) => state.preference);
  const setPreference = useThemeStore((state) => state.setPreference);
  const palette = useThemeStore((state) => state.palette);
  const setPalette = useThemeStore((state) => state.setPalette);
  const darkStart = useThemeStore((state) => state.darkStart);
  const lightStart = useThemeStore((state) => state.lightStart);
  const setSchedule = useThemeStore((state) => state.setSchedule);
  const scheduleValid = darkStart !== lightStart;

  function changePreference(value: ThemePreference) {
    if (preference === value) return;
    setPreference(value);
    notifyToast("success", "Appearance mode updated.");
  }

  function changePalette(value: ThemePalette) {
    if (palette === value) return;
    setPalette(value);
    notifyToast("success", "Brand palette updated.");
  }

  function changeSchedule(nextDarkStart: string, nextLightStart: string) {
    if (darkStart === nextDarkStart && lightStart === nextLightStart) return;
    setSchedule(nextDarkStart, nextLightStart);
    notifyToast(nextDarkStart === nextLightStart ? "warning" : "success",
      nextDarkStart === nextLightStart
        ? "Choose different Dark and Light start times to enable the automatic schedule."
        : "Theme schedule updated.");
  }

  return (
    <div className="content appearance-page">
      <div className="heading">
        <div>
          <span className="eyebrow">PREFERENCES</span>
          <h1>Settings</h1>
          <p>Manage how SchoolDesk looks on this device.</p>
        </div>
      </div>
      <section className="appearance-section" aria-labelledby="appearance-mode-title">
        <h2 id="appearance-mode-title">Appearance mode</h2>
        <p>Choose Light or Dark, follow your device setting, or let SchoolDesk switch automatically on a daily schedule. Your choice is saved automatically.</p>
        <div className="appearance-options">
          {modes.map(({ value, label, description, icon: Icon }) => (
            <button key={value} type="button" className="appearance-option" aria-pressed={preference === value} onClick={() => changePreference(value)}>
              <Icon size={18} />
              <strong>{label}</strong>
              <small>{description}</small>
            </button>
          ))}
        </div>
        {preference === "schedule" && (
          <div className="theme-schedule" aria-label="Automatic theme schedule">
            <div className="theme-schedule-field">
              <label htmlFor="theme-dark-start">Turn Dark Mode on</label>
              <input id="theme-dark-start" type="time" value={darkStart} aria-invalid={!scheduleValid} aria-describedby={!scheduleValid ? "theme-dark-start-error" : undefined} onChange={(event) => changeSchedule(event.target.value, lightStart)} />
              {!scheduleValid && <small id="theme-dark-start-error" className="app-field-error" role="alert">Choose a time different from the Light Mode start time.</small>}
            </div>
            <div className="theme-schedule-field">
              <label htmlFor="theme-light-start">Turn Light Mode on</label>
              <input id="theme-light-start" type="time" value={lightStart} aria-invalid={!scheduleValid} aria-describedby={!scheduleValid ? "theme-light-start-error" : undefined} onChange={(event) => changeSchedule(darkStart, event.target.value)} />
              {!scheduleValid && <small id="theme-light-start-error" className="app-field-error" role="alert">Choose a time different from the Dark Mode start time.</small>}
            </div>
            <p className={scheduleValid ? "theme-schedule-help" : "theme-schedule-help theme-schedule-error"}>
              {scheduleValid
                ? "Uses this device's local time and updates automatically, even if the Settings page is closed."
                : "Choose two different times so the automatic schedule can switch correctly."}
            </p>
          </div>
        )}
      </section>
      <section className="appearance-section" aria-labelledby="brand-palette-title">
        <h2 id="brand-palette-title">Brand palette</h2>
        <p>Choose a coordinated color system for the workspace, header, navigation and interface accents.</p>
        <div className="palette-group">
          <h3>Dark sidebar</h3>
          <p>Deep, calm navigation colours with a clear light workspace.</p>
          <div className="palette-options">
            {darkSidebarPalettes.map(({ value, label }) => (
              <button key={value} type="button" className="palette-option" aria-pressed={palette === value} onClick={() => changePalette(value)}>
                <span className={`palette-swatch palette-swatch-${value}`} aria-hidden="true" />
                {label}
              </button>
            ))}
          </div>
        </div>
        <div className="palette-group">
          <h3>Premium light sidebar</h3>
          <p>Distinct premium colour accents with a softly tinted light sidebar.</p>
          <div className="palette-options">
            {premiumPalettes.map(({ value, label }) => (
              <button key={value} type="button" className="palette-option" aria-pressed={palette === value} onClick={() => changePalette(value)}>
                <span className={`palette-swatch palette-swatch-${value}`} aria-hidden="true" />
                {label}
              </button>
            ))}
          </div>
        </div>
      </section>
    </div>
  );
}
