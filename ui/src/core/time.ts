export function browserTimeZone(): string {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone || "UTC";
  } catch {
    return "UTC";
  }
}

export function isValidTimeZone(value: string): boolean {
  try {
    new Intl.DateTimeFormat("en-US", { timeZone: value }).format(new Date());
    return true;
  } catch {
    return false;
  }
}

export function normalizeTimeZonePreference(preference: string | null): string {
  const value = preference?.trim() ?? "";
  if (!value || value === "browser") return "browser";
  return isValidTimeZone(value) ? value : "browser";
}

export function resolveTimeZone(preference: string | null): string {
  const normalized = normalizeTimeZonePreference(preference);
  return normalized === "browser" ? browserTimeZone() : normalized;
}

export function supportedTimeZones(): string[] {
  try {
    if ("supportedValuesOf" in Intl) {
      return Intl.supportedValuesOf("timeZone");
    }
  } catch {
    // Fall through to an empty list.
  }
  return [];
}

export function formatDateTime(
  iso: string,
  locale: string,
  timeZone: string,
  options: Intl.DateTimeFormatOptions = { dateStyle: "medium", timeStyle: "short" },
): string {
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return iso;
  return new Intl.DateTimeFormat(locale, { ...options, timeZone }).format(date);
}

export function monthLabel(month: string, locale: string): string {
  const [year, monthNumber] = month.split("-").map(Number);
  return new Intl.DateTimeFormat(locale, {
    month: "long",
    year: "numeric",
    timeZone: "UTC",
  }).format(new Date(Date.UTC(year, monthNumber - 1, 1)));
}

export function weekdayLabels(locale: string): string[] {
  return Array.from({ length: 7 }, (_, index) =>
    new Intl.DateTimeFormat(locale, { weekday: "short", timeZone: "UTC" }).format(
      new Date(Date.UTC(2026, 0, 4 + index)),
    ),
  );
}

export function todayInZone(timeZone: string, now = new Date()): string {
  const parts = new Intl.DateTimeFormat("en-US", {
    timeZone,
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  }).formatToParts(now);
  const get = (type: Intl.DateTimeFormatPartTypes) =>
    parts.find((part) => part.type === type)?.value ?? "";
  return `${get("year")}-${get("month")}-${get("day")}`;
}

export function currentMonthInZone(timeZone: string): string {
  return todayInZone(timeZone).slice(0, 7);
}

type LocalDateTimeParts = {
  year: number;
  month: number;
  day: number;
  hour: number;
  minute: number;
  second: number;
};

function localDateTimeParts(date: Date, timeZone: string): LocalDateTimeParts {
  const parts = new Intl.DateTimeFormat("en-US", {
    timeZone,
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
    hourCycle: "h23",
  }).formatToParts(date);
  const get = (type: Intl.DateTimeFormatPartTypes) =>
    Number(parts.find((part) => part.type === type)?.value ?? "0");
  return {
    year: get("year"),
    month: get("month"),
    day: get("day"),
    hour: get("hour"),
    minute: get("minute"),
    second: get("second"),
  };
}

function timeZoneOffsetMs(date: Date, timeZone: string): number {
  const local = localDateTimeParts(date, timeZone);
  const asUTC = Date.UTC(
    local.year,
    local.month - 1,
    local.day,
    local.hour,
    local.minute,
    local.second,
  );
  return asUTC - date.getTime();
}

export function localDateTimeToUtc(localDateTime: string, timeZone: string): string {
  const match = /^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2})(?::(\d{2}))?$/.exec(localDateTime);
  if (!match) {
    const date = new Date(localDateTime);
    if (Number.isNaN(date.getTime())) {
      throw new RangeError(`Invalid local date time: ${localDateTime}`);
    }
    return date.toISOString();
  }
  const target: LocalDateTimeParts = {
    year: Number(match[1]),
    month: Number(match[2]),
    day: Number(match[3]),
    hour: Number(match[4]),
    minute: Number(match[5]),
    second: Number(match[6] ?? "0"),
  };
  if (
    target.month < 1 ||
    target.month > 12 ||
    target.day < 1 ||
    target.day > 31 ||
    target.hour > 23 ||
    target.minute > 59 ||
    target.second > 59
  ) {
    throw new RangeError(`Invalid local date time: ${localDateTime}`);
  }
  const targetUTC = Date.UTC(
    target.year,
    target.month - 1,
    target.day,
    target.hour,
    target.minute,
    target.second,
  );
  const offsets = new Set<number>();
  for (const delta of [0, -86_400_000, 86_400_000]) {
    offsets.add(timeZoneOffsetMs(new Date(targetUTC + delta), timeZone));
  }
  const candidates: Date[] = [];
  for (const offset of offsets) {
    const candidate = new Date(targetUTC - offset);
    const local = localDateTimeParts(candidate, timeZone);
    if (
      local.year === target.year &&
      local.month === target.month &&
      local.day === target.day &&
      local.hour === target.hour &&
      local.minute === target.minute &&
      local.second === target.second
    ) {
      candidates.push(candidate);
    }
  }
  if (candidates.length === 0) {
    throw new RangeError(`Local date time does not exist in ${timeZone}: ${localDateTime}`);
  }
  candidates.sort((left, right) => left.getTime() - right.getTime());
  return candidates[0].toISOString();
}
