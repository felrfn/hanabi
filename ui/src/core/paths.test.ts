import { describe, expect, test } from "vitest";
import { anyCloudSyncPath, isCloudSyncPath } from "./paths";

describe("cloud sync path detection", () => {
  test("detects common cloud sync directories", () => {
    expect(isCloudSyncPath("/home/me/Dropbox/hanabi")).toBe(true);
    expect(isCloudSyncPath("C:\\Users\\me\\OneDrive\\Hanabi")).toBe(true);
    expect(isCloudSyncPath("/Users/me/iCloud Drive/hanabi")).toBe(true);
    expect(isCloudSyncPath("/var/lib/hanabi")).toBe(false);
  });

  test("checks a path list", () => {
    expect(anyCloudSyncPath(["/var/lib/hanabi", "/home/me/Google Drive/hanabi"])).toBe(true);
    expect(anyCloudSyncPath(["/var/lib/hanabi", "/etc/hanabi"])).toBe(false);
  });
});
