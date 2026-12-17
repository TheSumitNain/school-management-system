import { create } from "zustand";
import { createJSONStorage, persist } from "zustand/middleware";

export type ThemePreference = "light" | "dark" | "system" | "schedule";
export type ThemeStyle = "glass" | "gradient" | "minimal" | "soft-depth" | "executive" | "midnight-glow" | "aurora" | "contour-flow" | "neumorphic";
export type ThemeAccentPalette = "royal" | "ocean" | "slate" | "amethyst" | "mauve" | "champagne" | "rose" | "lime" | "bhagwa" | "mint" | "coral" | "indigo" | "sky" | "cyan" | "jade" | "fuchsia" | "plum" | "burgundy" | "crimson" | "tangerine";

type ThemeState = {
  preference: ThemePreference;
  themeStyle: ThemeStyle;
  accentPalette: ThemeAccentPalette;
  darkStart: string;
  lightStart: string;
  setPreference: (preference: ThemePreference) => void;
  setThemeStyle: (themeStyle: ThemeStyle) => void;
  setAccentPalette: (accentPalette: ThemeAccentPalette) => void;
  setSchedule: (darkStart: string, lightStart: string) => void;
};

const validPreferences: ThemePreference[] = ["light", "dark", "system", "schedule"];
const validStyles: ThemeStyle[] = ["glass", "gradient", "minimal", "soft-depth", "executive", "midnight-glow", "aurora", "contour-flow", "neumorphic"];
const validPalettes: ThemeAccentPalette[] = ["royal", "ocean", "slate", "amethyst", "mauve", "champagne", "rose", "lime", "bhagwa", "mint", "coral", "indigo", "sky", "cyan", "jade", "fuchsia", "plum", "burgundy", "crimson", "tangerine"];
const legacyPaletteMap: Record<string, ThemeAccentPalette> = {
  royal: "royal", ocean: "ocean", slate: "slate", forest: "ocean",
  amethyst: "amethyst", mauve: "mauve", champagne: "champagne", rose: "rose",
  lime: "lime", bhagwa: "bhagwa", mint: "mint", coral: "coral",
  cobalt: "royal", alpine: "slate", evergreen: "ocean", lagoon: "ocean",
  iris: "amethyst", blush: "rose",
  terracotta: "champagne", saffron: "champagne", dune: "champagne", copper: "champagne",
  glacier: "royal", ruby: "rose", obsidian: "slate", graphite: "slate",
};

export const useThemeStore = create<ThemeState>()(
  persist(
    (set) => ({
      preference: "system",
      themeStyle: "minimal",
      accentPalette: "royal",
      darkStart: "19:00",
      lightStart: "06:00",
      setPreference: (preference) => set({ preference }),
      setThemeStyle: (themeStyle) => set({ themeStyle }),
      setAccentPalette: (accentPalette) => set({ accentPalette }),
      setSchedule: (darkStart, lightStart) => set({ darkStart, lightStart }),
    }),
    {
      name: "schooldesk.theme",
      storage: createJSONStorage(() => localStorage),
      partialize: (state) => ({
        preference: state.preference,
        themeStyle: state.themeStyle,
        accentPalette: state.accentPalette,
        darkStart: state.darkStart,
        lightStart: state.lightStart,
      }),
      version: 12,
      migrate: (persistedState) => {
        const state = persistedState as {
          preference?: string; themeStyle?: string; accentPalette?: string; audienceExperience?: string; palette?: string;
          darkStart?: string; lightStart?: string;
        };
        const migratedPalette = legacyPaletteMap[state.accentPalette ?? state.palette ?? ""] ?? "royal";
        delete state.audienceExperience;
        return {
          ...state,
          preference: validPreferences.includes(state.preference as ThemePreference) ? state.preference as ThemePreference : "system",
          themeStyle: state.themeStyle === "paper" || state.themeStyle === "school-doodles" ? "contour-flow" : validStyles.includes(state.themeStyle as ThemeStyle) ? state.themeStyle as ThemeStyle : "minimal",
          accentPalette: validPalettes.includes(migratedPalette) ? migratedPalette : "royal",
          darkStart: /^([01]\d|2[0-3]):[0-5]\d$/.test(state.darkStart ?? "") ? state.darkStart! : "19:00",
          lightStart: /^([01]\d|2[0-3]):[0-5]\d$/.test(state.lightStart ?? "") ? state.lightStart! : "06:00",
        };
      },
    },
  ),
);

export function resolveTheme(
  preference: ThemePreference,
  darkStart = "19:00",
  lightStart = "06:00",
  now = new Date(),
): "light" | "dark" {
  if (preference === "light" || preference === "dark") return preference;
  if (preference === "system") {
    return window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
  }

  const toMinutes = (time: string) => {
    const [hours, minutes] = time.split(":").map(Number);
    return hours * 60 + minutes;
  };
  const darkMinute = toMinutes(darkStart);
  const lightMinute = toMinutes(lightStart);
  if (darkMinute === lightMinute) {
    return window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
  }

  const currentMinute = now.getHours() * 60 + now.getMinutes();
  const isDark = darkMinute < lightMinute
    ? currentMinute >= darkMinute && currentMinute < lightMinute
    : currentMinute >= darkMinute || currentMinute < lightMinute;
  return isDark ? "dark" : "light";
}
