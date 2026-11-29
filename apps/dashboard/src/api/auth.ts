export interface AuthenticatedUser {
  id: string;
  email: string;
  name: string;
  status: string;
}

export interface LoginResult {
  accessToken: string;
  expiresInSeconds: number;
}

export class AuthApiError extends Error {
  constructor(
    readonly endpoint: "login" | "me",
    readonly status: number,
    readonly code: string,
    message: string,
  ) {
    super(message);
    this.name = "AuthApiError";
  }
}

export class AuthNetworkError extends Error {
  constructor() {
    super("Could not reach the management API.");
    this.name = "AuthNetworkError";
  }
}

export class AuthResponseError extends Error {
  constructor(message: string) {
    super(message);
    this.name = "AuthResponseError";
  }
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null;
}

async function requestJson(
  endpoint: "login" | "me",
  init: RequestInit,
  accessToken?: string,
): Promise<Record<string, unknown>> {
  const headers = new Headers(init.headers);
  headers.set("Accept", "application/json");
  if (accessToken) headers.set("Authorization", `Bearer ${accessToken}`);

  let response: Response;
  try {
    response = await fetch(endpoint === "login" ? "/api/v1/auth/login" : "/api/v1/auth/me", { ...init, headers });
  } catch {
    throw new AuthNetworkError();
  }

  let payload: unknown;
  try {
    payload = await response.json();
  } catch {
    payload = null;
  }

  if (!response.ok) {
    const error = isRecord(payload) && isRecord(payload.error) ? payload.error : null;
    throw new AuthApiError(
      endpoint,
      response.status,
      typeof error?.code === "string" ? error.code : "",
      typeof error?.message === "string" ? error.message : "The management API rejected the request.",
    );
  }

  if (!isRecord(payload)) {
    throw new AuthResponseError("The management API returned an invalid response.");
  }

  return payload;
}

export async function login(email: string, password: string): Promise<LoginResult> {
  const payload = await requestJson("login", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ email, password }),
  });

  if (
    payload.token_type !== "Bearer" ||
    typeof payload.access_token !== "string" ||
    payload.access_token.length === 0 ||
    typeof payload.expires_in !== "number" ||
    !Number.isFinite(payload.expires_in) ||
    payload.expires_in <= 0
  ) {
    throw new AuthResponseError("The management API returned an invalid login response.");
  }

  return { accessToken: payload.access_token, expiresInSeconds: payload.expires_in };
}

export async function loadCurrentUser(accessToken: string): Promise<AuthenticatedUser> {
  const payload = await requestJson("me", { method: "GET" }, accessToken);
  const user = payload.user;

  if (
    !isRecord(user) ||
    typeof user.id !== "string" ||
    typeof user.email !== "string" ||
    typeof user.name !== "string" ||
    typeof user.status !== "string"
  ) {
    throw new AuthResponseError("The management API returned an invalid user profile.");
  }

  return { id: user.id, email: user.email, name: user.name, status: user.status };
}
