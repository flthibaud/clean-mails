import type { ErrorResponse, HealthResponse } from "./types";

/** Header required by the Go server on every state-changing request (CSRF). */
export const CSRF_HEADER = "X-Requested-With";

export class ApiError extends Error {
  readonly status: number;

  constructor(status: number, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

export async function apiFetch<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers);
  headers.set(CSRF_HEADER, "clean-mails");
  if (init.body !== undefined && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }

  const res = await fetch(path, { ...init, headers });
  const isJSON = res.headers.get("Content-Type")?.startsWith("application/json") ?? false;
  const body: unknown = isJSON ? await res.json() : undefined;

  if (!res.ok) {
    const message = (body as ErrorResponse | undefined)?.error ?? res.statusText;
    throw new ApiError(res.status, message);
  }
  return body as T;
}

export const api = {
  health: () => apiFetch<HealthResponse>("/api/health"),
};
