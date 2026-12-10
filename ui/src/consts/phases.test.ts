import { describe, expect, it } from "vitest";
import { i18n } from "@/i18n";
import { phaseLabel } from "./phases";

describe("phaseLabel", () => {
	it("setup is the one translated phase", () => {
		expect(phaseLabel("setup")).toBe("Chuẩn bị");
		expect(phaseLabel("setup", i18n.getFixedT("en"))).toBe("Setup");
	});
	it("the other phases keep their English labels; an unknown id reads as itself", () => {
		expect(phaseLabel("main1")).toBe("Main 1");
		expect(phaseLabel("main1", i18n.getFixedT("vi"))).toBe("Main 1");
		expect(phaseLabel("x")).toBe("x");
	});
});
