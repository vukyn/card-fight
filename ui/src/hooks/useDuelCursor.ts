"use client";

import { useCallback, useLayoutEffect, useMemo, useRef, useState } from "react";
import type { TablePointer } from "@/components/duel";
import type { Action, PlayerView } from "@/types";
import { cursorReducer, initialCursor, pointerStep, type CursorCtx, type CursorEvent, type CursorState } from "@/utils";

/**
 * The table cursor over the shown `view`/`legal`. When `legal` changes the cursor re-anchors
 * (keeps its stop if still legal, else the nearest one) and any open menu closes. `step` and
 * `point` return the action id to play, copied from `legal`, or nothing.
 */
export function useDuelCursor(view: PlayerView | undefined, legal: Action[]) {
	const [stored, setStored] = useState<{ legal: Action[]; cursor: CursorState }>();

	const cursor = useMemo(() => {
		if (!view) return undefined;
		if (!stored) return initialCursor(view, legal);
		if (stored.legal === legal) return stored.cursor;
		return cursorReducer(stored.cursor, { legalChanged: true }, { view, legal }).state;
	}, [stored, view, legal]);

	// Latest values for the key handlers, which can fire twice before React re-renders.
	const latest = useRef<{ cursor?: CursorState; ctx?: CursorCtx }>({});
	useLayoutEffect(() => {
		latest.current = { cursor, ctx: view ? { view, legal } : undefined };
	}, [cursor, view, legal]);

	const apply = useCallback((run: (cursor: CursorState, ctx: CursorCtx) => { state: CursorState; send?: string }) => {
		const { cursor: current, ctx } = latest.current;
		if (!current || !ctx) return undefined;
		const result = run(current, ctx);
		latest.current = { cursor: result.state, ctx };
		setStored({ legal: ctx.legal, cursor: result.state });
		return result.send;
	}, []);

	const step = useCallback((event: CursorEvent) => apply((current, ctx) => cursorReducer(current, event, ctx)), [apply]);
	const point = useCallback((target: TablePointer) => apply((current, ctx) => pointerStep(current, target, ctx)), [apply]);

	return { cursor, step, point };
}
