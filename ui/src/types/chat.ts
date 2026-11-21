/** One banter chat line; mirrors `match.ChatLine` (internal/match/match.go). */
export interface ChatLine {
	/** "me" is the human player, "claude" the separate chat Claude (never the playing agent). */
	from: "me" | "claude";
	text: string;
	/** Engine turn when the line was added. */
	turn: number;
	/** 1-based position in the match's chat. */
	seq: number;
}

/** Whether the player may send now; mirrors `match.ChatStatus`. */
export interface ChatStatus {
	on: boolean;
	/** The chat Claude is replying; a send now is refused. */
	busy: boolean;
	/** Replies the chat Claude can still make this turn. */
	left: number;
}

/** Why the chat input is locked; `undefined` when it is open. */
export type ChatLock = "off" | "busy" | "capped";
