import { describe, expect, it } from "vitest";
import { agentModel } from "@/utils/agentModel";
import { AGENT_VIEW_STORAGE_KEY, readAgentView, writeAgentView } from "@/utils/agentViewStorage";

function memoryStorage(initial: Record<string, string> = {}): Storage {
	const data = new Map(Object.entries(initial));
	return {
		get length() {
			return data.size;
		},
		clear: () => data.clear(),
		getItem: (key) => data.get(key) ?? null,
		key: (index) => [...data.keys()][index] ?? null,
		removeItem: (key) => void data.delete(key),
		setItem: (key, value) => void data.set(key, String(value)),
	};
}

function throwingStorage(): Storage {
	const fail = () => {
		throw new Error("storage blocked");
	};
	return { length: 0, clear: fail, getItem: fail, key: fail, removeItem: fail, setItem: fail };
}

describe("agentViewStorage", () => {
	it("defaults to basic when empty", () => {
		expect(readAgentView(memoryStorage())).toBe("basic");
	});

	it("reads back advanced", () => {
		const storage = memoryStorage();
		writeAgentView("advanced", storage);
		expect(storage.getItem(AGENT_VIEW_STORAGE_KEY)).toBe("advanced");
		expect(readAgentView(storage)).toBe("advanced");
	});

	it("falls back to basic on an unknown value", () => {
		expect(readAgentView(memoryStorage({ [AGENT_VIEW_STORAGE_KEY]: "xyz" }))).toBe("basic");
	});

	it("swallows storage errors", () => {
		const storage = throwingStorage();
		expect(readAgentView(storage)).toBe("basic");
		expect(() => writeAgentView("advanced", storage)).not.toThrow();
	});

	it("uses the cardfight.agentView key", () => {
		expect(AGENT_VIEW_STORAGE_KEY).toBe("cardfight.agentView");
	});

	it("survives a missing localStorage", () => {
		expect(readAgentView()).toBe("basic");
		expect(() => writeAgentView("advanced")).not.toThrow();
	});
});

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
