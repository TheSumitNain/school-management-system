import { Clock3, Monitor, Moon, Sun } from "lucide-react";
import { notifyToast } from "../../../shared/notifications";
import { useThemeStore, type ThemeAccentPalette, type ThemePreference, type ThemeStyle } from "../../theme/theme-store";

const modes: { value: ThemePreference; label: string; description: string; icon: typeof Sun }[] = [
  { value: "light", label: "Light", description: "A bright, clear workspace.", icon: Sun },
  { value: "dark", label: "Dark", description: "A darker interface for low-light use.", icon: Moon },
  { value: "system", label: "System", description: "Follow your device appearance setting.", icon: Monitor },
  { value: "schedule", label: "Automatic schedule", description: "Switch between Light and Dark at set times.", icon: Clock3 },
];
const themeStyles: { value: ThemeStyle; label: string; description: string }[] = [
  { value: "glass", label: "Glassmorphism", description: "Frosted surfaces, translucent layers and refined blur." },
  { value: "gradient", label: "Linear Gradient", description: "Smooth colour transitions and expressive accent treatments." },
  { value: "minimal", label: "Minimal Professional", description: "Clean surfaces, crisp borders and restrained decoration." },
  { value: "soft-depth", label: "Soft Depth", description: "Gentle elevation, layered cards and soft shadows." },
  { value: "executive", label: "Elegant Executive", description: "Warm, refined surfaces with premium understated details." },
  { value: "midnight-glow", label: "Midnight Glow", description: "Subtle ambient glow and luminous interactive accents." },
  { value: "aurora", label: "Aurora Atmosphere", description: "Layered aurora-like background light with calm colour movement." },
  { value: "contour-flow", label: "Contour Flow", description: "Subtle topographic linework and soft ambient layers behind your workspace." },
  { value: "neumorphic", label: "Soft Neumorphic", description: "Soft inset and raised surfaces with gentle tactile depth." },
];
const accentPalettes: { value: ThemeAccentPalette; label: string }[] = [
  { value: "royal", label: "Royal Blue" },
  { value: "ocean", label: "Ocean Teal" },
  { value: "slate", label: "Slate" },
  { value: "indigo", label: "Indigo" },
  { value: "sky", label: "Sky Blue" },
  { value: "cyan", label: "Cyan" },
  { value: "jade", label: "Jade" },
  { value: "fuchsia", label: "Fuchsia" },
  { value: "plum", label: "Plum" },
  { value: "burgundy", label: "Burgundy" },
  { value: "crimson", label: "Crimson" },
  { value: "tangerine", label: "Tangerine" },
  { value: "amethyst", label: "Amethyst" },
  { value: "mauve", label: "Mauve" },
  { value: "champagne", label: "Champagne Gold" },
  { value: "rose", label: "Soft Rose" },
  { value: "lime", label: "Lime Pop" },
  { value: "bhagwa", label: "Bhagwa" },
  { value: "mint", label: "Ice Mint" },
  { value: "coral", label: "Coral" },
];

export function SettingsPage() {
  const preference = useThemeStore((state) => state.preference);
  const setPreference = useThemeStore((state) => state.setPreference);
  const themeStyle = useThemeStore((state) => state.themeStyle);
  const setThemeStyle = useThemeStore((state) => state.setThemeStyle);
  const accentPalette = useThemeStore((state) => state.accentPalette);
  const setAccentPalette = useThemeStore((state) => state.setAccentPalette);
  const darkStart = useThemeStore((state) => state.darkStart);
  const lightStart = useThemeStore((state) => state.lightStart);
  const setSchedule = useThemeStore((state) => state.setSchedule);
  const scheduleValid = darkStart !== lightStart;

  function changePreference(value: ThemePreference) {
    if (preference === value) return;
    setPreference(value);
    notifyToast("success", "Appearance mode updated.");
  }

  function changeThemeStyle(value: ThemeStyle) {
    if (themeStyle === value) return;
    setThemeStyle(value);
    notifyToast("success", "Theme style updated.");
  }

  function changeAccentPalette(value: ThemeAccentPalette) {
    if (accentPalette === value) return;
    setAccentPalette(value);
    notifyToast("success", "Accent palette updated.");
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
          <p>Personalise the visual experience of SchoolDesk on this device.</p>
        </div>
      </div>
      <section className="appearance-section" aria-labelledby="appearance-mode-title">
        <h2 id="appearance-mode-title">Appearance mode</h2>
        <p>Choose Light or Dark independently of your theme style and accent palette. System and automatic schedule are also supported.</p>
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
      <section className="appearance-section" aria-labelledby="theme-style-title">
        <h2 id="theme-style-title">Theme style</h2>
        <p>Choose the visual design language. This changes surface treatments and effects, not your selected accent colour or Light/Dark mode.</p>
        <div className="theme-style-options">
          {themeStyles.map(({ value, label, description }) => (
            <button key={value} type="button" className={`theme-style-option theme-style-preview-${value}`} aria-pressed={themeStyle === value} onClick={() => changeThemeStyle(value)}>
              <span className="theme-style-preview" aria-hidden="true"><span /><span /><span /></span>
              <strong>{label}</strong>
              <small>{description}</small>
            </button>
          ))}
        </div>
      </section>
      <section className="appearance-section" aria-labelledby="accent-palette-title">
        <h2 id="accent-palette-title">Accent palette</h2>
        <p>Choose the brand colour used for primary actions, active navigation, focus indicators and selected states. Surfaces remain controlled by Appearance and Theme Style.</p>
        <div className="palette-options">
          {accentPalettes.map(({ value, label }) => (
            <button key={value} type="button" className="palette-option" aria-pressed={accentPalette === value} onClick={() => changeAccentPalette(value)}>
              <span className={`palette-swatch palette-swatch-${value}`} aria-hidden="true" />
              {label}
            </button>
          ))}
        </div>
      </section>
    </div>
  );
}
