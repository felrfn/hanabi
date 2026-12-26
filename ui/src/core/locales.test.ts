import { describe, expect, test } from "vitest";
import { DEFAULT_LOCALE, getLocale, locales, resolveStoredLocale } from "./locales";

describe("locale registry", () => {
  test("includes English US and Indonesian", () => {
    expect(locales.map((item) => item.locale)).toEqual(expect.arrayContaining(["en-US", "id-ID"]));
    expect(getLocale("en-US").name).toBe("English (US)");
    expect(getLocale("id-ID").name).toBe("Bahasa Indonesia");
  });

  test("defaults to en-US for missing or invalid stored values", () => {
    expect(resolveStoredLocale(null)).toBe(DEFAULT_LOCALE);
    expect(resolveStoredLocale("xx-YY")).toBe(DEFAULT_LOCALE);
    expect(resolveStoredLocale("id-ID")).toBe("id-ID");
  });

  test("falls back to en-US when a locale code is unknown", () => {
    expect(getLocale("unknown").locale).toBe("en-US");
  });
});
