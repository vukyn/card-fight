import { describe, expect, it } from "vitest";
import { agentModel } from "@/utils/agentModel";

describe("agentModel", () => {
	it("takes the last init", () => {
		expect(
			agentModel([
				{ kind: "init", text: "old" },
				{ kind: "text", text: "hi" },
				{ kind: "init", text: "claude-sonnet-5-5" },
			]),
		).toBe("claude-sonnet-5-5");
	});

	it("is undefined without init", () => {
		expect(agentModel([{ kind: "text", text: "hi" }])).toBeUndefined();
		expect(agentModel([])).toBeUndefined();
	});
});
