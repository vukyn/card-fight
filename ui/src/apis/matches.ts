import { ENDPOINTS } from "@/consts";
import { apiError, requestJson, type ApiError } from "./http";

export interface CreateMatchRequest {
	human_deck: string;
	agent_deck: string;
	/** Replace an unfinished match (or one whose review still runs). */
	force?: boolean;
}

/** 409 means a match is unfinished: resolves `{conflict}` so the caller can confirm and retry with force. */
export async function createMatch(request: CreateMatchRequest): Promise<{ id: string } | { conflict: ApiError }> {
	const response = await requestJson<{ id: string }>(ENDPOINTS.matches, {
		method: "POST",
		headers: { "Content-Type": "application/json" },
		body: JSON.stringify(request),
	});
	if (response.status === 409) return { conflict: apiError(response) };
	if (!response.ok) throw apiError(response);
	return { id: response.data.id };
}
