export type LocaleFile = {
  locale: string;
  name: string;
  direction: "ltr" | "rtl";
  messages: Record<string, string>;
};

const localeModules = import.meta.glob("../locales/*.json", { eager: true }) as Record<
  string,
  { default: LocaleFile }
>;

function validateLocale(file: LocaleFile, path: string): LocaleFile {
  const expected = path
    .split("/")
    .pop()
    ?.replace(/\.json$/, "");
  if (!file.locale || file.locale !== expected) {
    throw new Error(`Locale metadata does not match filename: ${path}`);
  }
  if (file.direction !== "ltr" && file.direction !== "rtl") {
    throw new Error(`Invalid direction in locale: ${path}`);
  }
  if (!file.name || !file.messages || typeof file.messages !== "object") {
    throw new Error(`Invalid locale file: ${path}`);
  }
  return file;
}

export const DEFAULT_LOCALE = "en-US";
export const LOCALE_STORAGE_KEY = "hanabi.locale";

export const locales: LocaleFile[] = Object.entries(localeModules)
  .map(([path, mod]) => validateLocale(mod.default, path))
  .sort((a, b) => {
    if (a.locale === DEFAULT_LOCALE) return -1;
    if (b.locale === DEFAULT_LOCALE) return 1;
    return a.name.localeCompare(b.name);
  });

export const localeMap = new Map(locales.map((locale) => [locale.locale, locale]));

export function getLocale(code: string): LocaleFile {
  return (
    localeMap.get(code) ??
    localeMap.get(DEFAULT_LOCALE) ?? {
      locale: DEFAULT_LOCALE,
      name: "English (US)",
      direction: "ltr",
      messages: {},
    }
  );
}

export function resolveStoredLocale(value: string | null): string {
  if (value && localeMap.has(value)) return value;
  return DEFAULT_LOCALE;
}

export function hasStoredLocalePreference(): boolean {
  if (typeof window === "undefined") return false;
  const value = window.localStorage.getItem(LOCALE_STORAGE_KEY);
  return value !== null && localeMap.has(value);
}
