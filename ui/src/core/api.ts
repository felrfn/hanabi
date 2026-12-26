export type ApiErrorBody = {
  code: string;
  message: string;
  fields?: Record<string, string>;
  params?: Record<string, unknown>;
};

export class ApiError extends Error {
  status: number;
  code: string;
  fields?: Record<string, string>;

  constructor(status: number, body: ApiErrorBody) {
    super(body.message || body.code);
    this.name = "ApiError";
    this.status = status;
    this.code = body.code;
    this.fields = body.fields;
  }
}

export type SessionInfo =
  | { authenticated: false; csrf_token: string }
  | { authenticated: true; username: string; csrf_token: string };

let csrfToken = "";

export function setCsrfToken(token: string) {
  csrfToken = token;
}

async function parseResponse<T>(response: Response): Promise<T> {
  if (response.ok) {
    const text = await response.text();
    return (text ? JSON.parse(text) : undefined) as T;
  }
  let body: ApiErrorBody = { code: "generic", message: response.statusText };
  try {
    const parsed = (await response.json()) as { error?: ApiErrorBody };
    if (parsed.error) body = parsed.error;
  } catch {
    // Keep the fallback body.
  }
  throw new ApiError(response.status, body);
}

export async function getSession(): Promise<SessionInfo> {
  const response = await fetch("/api/v1/auth/session", {
    credentials: "same-origin",
    headers: { Accept: "application/json" },
  });
  const info = await parseResponse<SessionInfo>(response);
  csrfToken = info.csrf_token;
  return info;
}

export async function apiFetch<T>(
  path: string,
  init: RequestInit = {},
  options: { skipCsrf?: boolean } = {},
): Promise<T> {
  const method = (init.method || "GET").toUpperCase();
  const headers = new Headers(init.headers);
  headers.set("Accept", "application/json");
  if (init.body && !(init.body instanceof FormData)) {
    headers.set("Content-Type", "application/json");
  }
  if (!options.skipCsrf && method !== "GET" && method !== "HEAD") {
    if (!csrfToken) {
      await getSession();
    }
    headers.set("X-CSRF-Token", csrfToken);
  }
  const response = await fetch(path, {
    ...init,
    method,
    headers,
    credentials: "same-origin",
  });
  return parseResponse<T>(response);
}

export function apiJSON<T>(
  path: string,
  method: string,
  body: unknown,
  options?: { skipCsrf?: boolean },
) {
  return apiFetch<T>(path, { method, body: JSON.stringify(body) }, options);
}
