import { afterEach, describe, expect, test, vi } from "vitest";
import {
  currentMonthInZone,
  formatDateTime,
  isValidTimeZone,
  localDateTimeToUtc,
  monthLabel,
  normalizeTimeZonePreference,
  resolveTimeZone,
  todayInZone,
  weekdayLabels,
} from "./time";

afterEach(() => {
  vi.useRealTimers();
});

describe("timezone helpers", () => {
  test("converts local datetime in IANA timezone to UTC", () => {
    expect(localDateTimeToUtc("2026-12-27T10:00", "Asia/Jakarta")).toBe("2026-12-27T03:00:00.000Z");
    expect(localDateTimeToUtc("2026-12-31T23:30", "Asia/Tokyo")).toBe("2026-12-31T14:30:00.000Z");
    expect(localDateTimeToUtc("2026-07-01T12:00", "Europe/Berlin")).toBe(
      "2026-07-01T10:00:00.000Z",
    );
    expect(localDateTimeToUtc("2026-01-01T12:00", "Europe/Berlin")).toBe(
      "2026-01-01T11:00:00.000Z",
    );
  });

  test("handles daylight saving transitions", () => {
    expect(localDateTimeToUtc("2026-03-08T01:30", "America/New_York")).toBe(
      "2026-03-08T06:30:00.000Z",
    );
    expect(localDateTimeToUtc("2026-03-08T03:30", "America/New_York")).toBe(
      "2026-03-08T07:30:00.000Z",
    );
    expect(localDateTimeToUtc("2026-03-29T01:30", "Europe/Berlin")).toBe(
      "2026-03-29T00:30:00.000Z",
    );
    expect(localDateTimeToUtc("2026-03-29T03:30", "Europe/Berlin")).toBe(
      "2026-03-29T01:30:00.000Z",
    );
    expect(localDateTimeToUtc("2026-11-01T01:30", "America/New_York")).toBe(
      "2026-11-01T05:30:00.000Z",
    );
  });

  test("rejects nonexistent local times and invalid dates", () => {
    expect(() => localDateTimeToUtc("2026-03-08T02:30", "America/New_York")).toThrow(RangeError);
    expect(() => localDateTimeToUtc("2026-03-29T02:30", "Europe/Berlin")).toThrow(RangeError);
    expect(() => localDateTimeToUtc("2026-02-30T10:00", "UTC")).toThrow(RangeError);
    expect(() => localDateTimeToUtc("2026-12-27T24:00", "UTC")).toThrow(RangeError);
  });

  test("uses the active zone to determine today and the current month", () => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date("2026-12-31T18:00:00Z"));
    expect(todayInZone("Asia/Shanghai")).toBe("2027-01-01");
    expect(todayInZone("America/Los_Angeles")).toBe("2026-12-31");
    expect(currentMonthInZone("Asia/Shanghai")).toBe("2027-01");
    expect(currentMonthInZone("America/Los_Angeles")).toBe("2026-12");
  });

  test("validates and formats timezone values", () => {
    expect(isValidTimeZone("Asia/Shanghai")).toBe(true);
    expect(isValidTimeZone("Invalid/Zone")).toBe(false);
    expect(formatDateTime("2026-12-27T03:00:00Z", "en-US", "Asia/Jakarta")).toContain("10:00");
    expect(resolveTimeZone("Invalid/Zone")).toBe(resolveTimeZone("browser"));
    expect(normalizeTimeZonePreference("Invalid/Zone")).toBe("browser");
    expect(normalizeTimeZonePreference(" Asia/Shanghai ")).toBe("Asia/Shanghai");
    expect(normalizeTimeZonePreference(null)).toBe("browser");
  });

  test("formats date-only calendar labels without shifting across timezones", () => {
    expect(monthLabel("2026-12", "en-US")).toBe("December 2026");
    expect(monthLabel("2026-01", "en-US")).toBe("January 2026");
    expect(weekdayLabels("en-US")[0]).toBe("Sun");
    expect(weekdayLabels("en-US")[6]).toBe("Sat");
  });
});
