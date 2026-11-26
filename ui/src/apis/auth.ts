import { ENDPOINTS } from "@/consts";
import { errorMessage, notifyUnauthorized, requestJson } from "./http";

export interface AuthUser {
	username: string;
}

const post = (path: string, body: unknown) =>
	requestJson<AuthUser>(`${ENDPOINTS.auth}/${path}`, {
		method: "POST",
		headers: { "Content-Type": "application/json" },
		body: JSON.stringify(body),
	});

/** The signed-in user, or null without a session (401). Throws on any other failure. */
export async function getMe(): Promise<AuthUser | null> {
	const response = await requestJson<AuthUser>(`${ENDPOINTS.auth}/me`);
	if (response.status === 401) return null;
	if (!response.ok) throw new Error(errorMessage(response));
	return response.data;
}

async function credentials(path: string, username: string, password: string): Promise<AuthUser> {
	const response = await post(path, { username, password });
	if (!response.ok) throw new Error(errorMessage(response));
	return response.data;
}

/** Throws Error(server message) on non-2xx. */
export const login = (username: string, password: string): Promise<AuthUser> => credentials("login", username, password);

/** Throws Error(server message) on non-2xx. */
export const register = (username: string, password: string): Promise<AuthUser> => credentials("register", username, password);

/** Ends the session; the body is `{}` because the server only takes JSON POSTs. */
export async function logout(): Promise<void> {
	await post("logout", {});
}

/**
 * Asks the server whether the session still holds, for a channel that cannot see a 401 itself
 * (a refused WebSocket upgrade only looks like a failed socket). Returns true when it holds;
 * false when it is gone, after dropping the app to the login screen; null when the check itself
 * failed (server down, network), which says nothing about the session and logs nobody out.
 */
export async function checkSession(me: () => Promise<AuthUser | null> = getMe): Promise<boolean | null> {
	let user: AuthUser | null;
	try {
		user = await me();
	} catch {
		return null;
	}
	if (user === null) {
		notifyUnauthorized();
		return false;
	}
	return true;
}

