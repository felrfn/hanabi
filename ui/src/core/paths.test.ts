import { describe, expect, test } from "vitest";
import {
  anyCloudSyncPath,
  basenameServerPath,
  isCloudSyncPath,
  joinServerPath,
  parentServerPath,
} from "./paths";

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

describe("server path helpers", () => {
  test("resolves parent folders", () => {
    expect(parentServerPath("/var/lib/hanabi/media")).toBe("/var/lib/hanabi");
    expect(parentServerPath("/media")).toBe("/");
    expect(parentServerPath("C:\\Hanabi\\credential.key")).toBe("C:\\Hanabi");
    expect(parentServerPath("C:\\key")).toBe("C:\\");
    expect(parentServerPath("")).toBe("~");
  });

  test("reads file names and joins folder and file", () => {
    expect(basenameServerPath("/etc/hanabi/credential.key")).toBe("credential.key");
    expect(basenameServerPath("C:\\Hanabi\\credential.key")).toBe("credential.key");
    expect(joinServerPath("/etc/hanabi", "credential.key")).toBe("/etc/hanabi/credential.key");
    expect(joinServerPath("/", "credential.key")).toBe("/credential.key");
    expect(joinServerPath("C:\\Hanabi", "credential.key")).toBe("C:\\Hanabi\\credential.key");
  });
});
