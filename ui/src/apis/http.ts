export interface JsonResponse<T> {
	status: number;
	ok: boolean;
	data: T;
}

let onUnauthorized: (() => void) | null = null;

/** The app's listener for a 401 from any API outside `/api/auth/` (session gone): it drops back to the login screen. */
export function setUnauthorizedHandler(handler: (() => void) | null): void {
	onUnauthorized = handler;
}

/** Fetches JSON and returns status + parsed body without throwing on non-2xx. A 401 outside `/api/auth/` also notifies the unauthorized handler. */
export async function requestJson<T = unknown>(url: string, init?: RequestInit): Promise<JsonResponse<T>> {
	const response = await fetch(url, init);
	if (response.status === 401 && !url.startsWith("/api/auth/")) onUnauthorized?.();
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

/** GET returning the parsed body; throws Error(message) on non-2xx. */
export async function getJson<T>(url: string): Promise<T> {
	const response = await requestJson<T>(url);
	if (!response.ok) throw new Error(errorMessage(response));
	return response.data;
}
