import {
  createContext,
  type ReactNode,
  useContext,
  useLayoutEffect,
  useMemo,
  useState,
} from "react";
import { IntlProvider, useIntl } from "react-intl";
import {
  DEFAULT_LOCALE,
  getLocale,
  LOCALE_STORAGE_KEY,
  locales,
  resolveStoredLocale,
} from "./locales";

type LocaleContextValue = {
  locale: string;
  setLocale: (locale: string) => void;
};

const LocaleContext = createContext<LocaleContextValue | null>(null);

export function LocaleProvider({ children }: { children: ReactNode }) {
  const [locale, setLocaleState] = useState(() => {
    if (typeof window === "undefined") return DEFAULT_LOCALE;
    return resolveStoredLocale(window.localStorage.getItem(LOCALE_STORAGE_KEY));
  });
  const active = getLocale(locale);
  const base = getLocale(DEFAULT_LOCALE);

  const value = useMemo<LocaleContextValue>(
    () => ({
      locale: active.locale,
      setLocale: (next) => {
        const resolved = resolveStoredLocale(next);
        window.localStorage.setItem(LOCALE_STORAGE_KEY, resolved);
        setLocaleState(resolved);
      },
    }),
    [active.locale],
  );

  useLayoutEffect(() => {
    document.documentElement.lang = active.locale;
    document.documentElement.dir = active.direction;
  }, [active.direction, active.locale]);

  const messages = useMemo(() => ({ ...base.messages, ...active.messages }), [active, base]);

  return (
    <LocaleContext.Provider value={value}>
      <IntlProvider
        locale={active.locale}
        defaultLocale={DEFAULT_LOCALE}
        messages={messages}
        onError={() => undefined}
      >
        {children}
      </IntlProvider>
    </LocaleContext.Provider>
  );
}

export function useLocale() {
  const context = useContext(LocaleContext);
  if (!context) throw new Error("useLocale must be used within LocaleProvider");
  return { ...context, locales };
}

export function useErrorMessage() {
  const intl = useIntl();
  return (code: string | undefined, fallback?: string) => {
    const generic = fallback || intl.formatMessage({ id: "error.generic" });
    if (!code) return generic;
    return intl.formatMessage({ id: `error.${code}`, defaultMessage: generic });
  };
}
