export const DEFAULT_THEME_ID = "default";
export const CUSTOM_THEME_ACCENT_KEY = "custom";
export const WINDOWS_THEME_ACCENT_KEY = "windows";

export type ThemeAccentOption = {
  id: string;
  label: string;
  color: string;
};

export type ResolvedThemeAccent = ThemeAccentOption & {
  isCustom: boolean;
};

export type ThemeOption = {
  id: string;
  label: string;
  googleFontsCss: string | null;
  backgroundUrl: string | null;
  defaultAccentColor: string;
  defaultAccentKey: string;
  accents: ThemeAccentOption[];
};

export const DEFAULT_THEME_OPTION: ThemeOption = {
  id: DEFAULT_THEME_ID,
  label: "Bear Obsidian (Default)",
  googleFontsCss: null,
  backgroundUrl: null,
  defaultAccentColor: "#5ea2ff",
  defaultAccentKey: "ice-blue",
  accents: [
    { id: "ice-blue", label: "Ice Blue", color: "#5ea2ff" },
    { id: "bear-frost", label: "Bear Frost", color: "#7dd3fc" },
    { id: "beardl-coral", label: "BearDL Coral", color: "#f06449" },
    { id: "emerald", label: "Emerald", color: "#4ade80" },
    { id: "amber", label: "Amber", color: "#fbbf24" },
    { id: "violet", label: "Violet", color: "#818cf8" },
    { id: "rose", label: "Rose", color: "#f472b6" },
  ],
};
