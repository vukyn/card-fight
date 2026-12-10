/** Vietnamese labels used when the keyword catalogue is not loaded; the server's catalogue wins when present. */
export const FALLBACK_LABEL: Record<string, string> = {
	presence: "Hiện diện",
	sacrifice: "Hiến tế",
	blood: "Trả máu",
	self_destruct: "Tự huỷ",
	taunt: "Khiêu khích",
	flying: "Bay",
	undying: "Bất tử",
	recall: "Thu hồi",
	normal_summon: "Triệu hồi thường",
	special_summon: "Triệu hồi ĐB",
};

/** Vietnamese self-destruct condition labels, the fallback of the server's `conditions`. */
export const FALLBACK_CONDITION: Record<string, string> = {
	after_attack: "sau khi đánh",
	own_turn_end: "cuối lượt của mình",
	opponent_turn_end: "cuối lượt đối phương",
	hand_empty: "khi hết bài trên tay",
	targeted: "khi bị nhắm đến",
};
