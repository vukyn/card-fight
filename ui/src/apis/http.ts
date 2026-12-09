export interface JsonResponse<T> {
	status: number;
	ok: boolean;
	data: T;
}

/** A failed response: `message` is the server's `error` text (the fallback), `code` and `params` pick the translated text. */
export class ApiError extends Error {
	status: number;
	code?: string;
	params?: Record<string, string | number>;

	constructor(message: string, status: number, code?: string, params?: Record<string, string | number>) {
		super(message);
		this.name = "ApiError";
		this.status = status;
		this.code = code;
		this.params = params;
	}
}

let onUnauthorized: (() => void) | null = null;

/** The app's listener for a 401 from any API outside `/api/auth/` (session gone): it drops back to the login screen. */
export function setUnauthorizedHandler(handler: (() => void) | null): void {
	onUnauthorized = handler;
}

/** Tells the app the session is gone (the same path as a REST 401): it drops back to the login screen. */
export function notifyUnauthorized(): void {
	onUnauthorized?.();
}

/** Fetches JSON and returns status + parsed body without throwing on non-2xx. A 401 outside `/api/auth/` also notifies the unauthorized handler. */
export async function requestJson<T = unknown>(url: string, init?: RequestInit): Promise<JsonResponse<T>> {
	const response = await fetch(url, init);
	if (response.status === 401 && !url.startsWith("/api/auth/")) notifyUnauthorized();
	let data: unknown;
	try {
		data = await response.json();
	} catch {
		data = null;
	}
	return { status: response.status, ok: response.ok, data: data as T };
}

/** Message for a failed response: the server's `{error}` body, else the status. */
export function errorMessage(response: JsonResponse<unknown>): string {
	const body = response.data as { error?: unknown } | null;
	return typeof body?.error === "string" && body.error ? body.error : `Error ${response.status}`;
}

/** The ApiError of a failed response: the server's `{error, code, params}` body, else the status. */
export function apiError(response: JsonResponse<unknown>): ApiError {
	return errorFrom(response.status, response.data);
}

function errorFrom(status: number, data: unknown): ApiError {
	const body = (data ?? {}) as { error?: unknown; code?: unknown; params?: unknown };
	const message = typeof body.error === "string" && body.error ? body.error : `Error ${status}`;
	const code = typeof body.code === "string" && body.code ? body.code : undefined;
	const params = body.params && typeof body.params === "object" ? (body.params as Record<string, string | number>) : undefined;
	return new ApiError(message, status, code, params);
}

/** GET returning the parsed body; throws ApiError on non-2xx. */
export async function getJson<T>(url: string): Promise<T> {
	const response = await requestJson<T>(url);
	if (!response.ok) throw apiError(response);
	return response.data;
}

/** GET returning the body as text; throws ApiError on non-2xx (from the server's JSON error body when it has one). */
export async function getText(url: string): Promise<string> {
	const response = await fetch(url);
	if (response.status === 401 && !url.startsWith("/api/auth/")) notifyUnauthorized();
	if (!response.ok) {
		let data: unknown = null;
		try {
			data = await response.json();
		} catch {
			// Not JSON: keep the status.
		}
		throw errorFrom(response.status, data);
	}
	return response.text();
}
