import { createContext, type ReactNode, useContext, useMemo, useState } from "react";
import { browserTimeZone, normalizeTimeZonePreference, resolveTimeZone } from "./time";

const TIMEZONE_KEY = "hanabi.timezone";

type TimeZoneContextValue = {
  preference: string;
  timeZone: string;
  browserZone: string;
  setPreference: (value: string) => void;
};

const TimeZoneContext = createContext<TimeZoneContextValue | null>(null);

function readPreference(): string {
  if (typeof window === "undefined") return "browser";
  const stored = window.localStorage.getItem(TIMEZONE_KEY);
  const normalized = normalizeTimeZonePreference(stored);
  if (stored && stored !== normalized) {
    window.localStorage.setItem(TIMEZONE_KEY, normalized);
  }
  return normalized;
}

export function TimeZoneProvider({ children }: { children: ReactNode }) {
  const [preference, setPreferenceState] = useState(readPreference);
  const browserZone = browserTimeZone();
  const active = resolveTimeZone(preference);

  const value = useMemo<TimeZoneContextValue>(
    () => ({
      preference,
      timeZone: active,
      browserZone,
      setPreference: (next) => {
        const resolved = normalizeTimeZonePreference(next);
        window.localStorage.setItem(TIMEZONE_KEY, resolved);
        setPreferenceState(resolved);
      },
    }),
    [active, browserZone, preference],
  );

  return <TimeZoneContext.Provider value={value}>{children}</TimeZoneContext.Provider>;
}

export function useTimeZone() {
  const context = useContext(TimeZoneContext);
  if (!context) throw new Error("useTimeZone must be used within TimeZoneProvider");
  return context;
}
