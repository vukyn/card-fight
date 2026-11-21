import { describe, expect, it } from "vitest";
import { chatInputLock } from "./chatLock";

describe("chatInputLock", () => {
	it("is open only when chat is on, idle and has replies left", () => {
		expect(chatInputLock({ on: true, busy: false, left: 3 })).toBeUndefined();
		expect(chatInputLock({ on: true, busy: false, left: 1 })).toBeUndefined();
	});

	it("names the reason, off before busy before capped", () => {
		expect(chatInputLock({ on: false, busy: false, left: 3 })).toBe("off");
		expect(chatInputLock({ on: false, busy: true, left: 0 })).toBe("off");
		expect(chatInputLock({ on: true, busy: true, left: 2 })).toBe("busy");
		// The last reply of the turn is in flight: still "typing", not yet "capped".
		expect(chatInputLock({ on: true, busy: true, left: 0 })).toBe("busy");
		expect(chatInputLock({ on: true, busy: false, left: 0 })).toBe("capped");
	});
});
