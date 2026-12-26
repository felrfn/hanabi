const cloudMarkers = ["onedrive", "dropbox", "google drive", "googledrive", "icloud"];

export function isCloudSyncPath(path: string): boolean {
  const normalized = path.toLowerCase();
  return cloudMarkers.some((marker) => normalized.includes(marker));
}

export function anyCloudSyncPath(paths: string[]): boolean {
  return paths.some((path) => isCloudSyncPath(path));
}
