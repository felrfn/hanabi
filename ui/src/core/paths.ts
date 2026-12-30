const cloudMarkers = ["onedrive", "dropbox", "google drive", "googledrive", "icloud"];

export function isCloudSyncPath(path: string): boolean {
  const normalized = path.toLowerCase();
  return cloudMarkers.some((marker) => normalized.includes(marker));
}

export function anyCloudSyncPath(paths: string[]): boolean {
  return paths.some((path) => isCloudSyncPath(path));
}

export function parentServerPath(path: string): string {
  const trimmed = path.trim();
  if (!trimmed || trimmed === "~") return "~";
  const separator = Math.max(trimmed.lastIndexOf("/"), trimmed.lastIndexOf("\\"));
  if (separator < 0) return "~";
  if (separator === 0) return "/";
  if (separator === 2 && /^[A-Za-z]:/.test(trimmed)) return trimmed.slice(0, 3);
  return trimmed.slice(0, separator);
}

export function basenameServerPath(path: string): string {
  const trimmed = path.trim();
  if (!trimmed) return "";
  const separator = Math.max(trimmed.lastIndexOf("/"), trimmed.lastIndexOf("\\"));
  return separator < 0 ? trimmed : trimmed.slice(separator + 1);
}

export function joinServerPath(directory: string, name: string): string {
  if (directory.endsWith("/") || directory.endsWith("\\")) return directory + name;
  const separator = directory.includes("\\") && !directory.includes("/") ? "\\" : "/";
  return `${directory}${separator}${name}`;
}
