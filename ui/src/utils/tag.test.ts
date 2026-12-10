import { describe, expect, it } from "vitest";
import type { Tag } from "@/types";
import { localizeTags } from "./localize";
import { tagLabel } from "./tag";

const TAGS: Tag[] = [{ id: "offering", label: "Lễ vật", label_en: "Offering" }];

describe("tags", () => {
	it("labels a tag by id and falls back to the id", () => {
		expect(tagLabel("offering", TAGS)).toBe("Lễ vật");
		expect(tagLabel("offering", undefined)).toBe("offering");
		expect(tagLabel("feast", TAGS)).toBe("feast");
		expect(tagLabel("offering", TAGS, "en")).toBe("Offering");
		expect(tagLabel("offering", localizeTags(TAGS, "en"), "en")).toBe("Offering");
		expect(tagLabel("offering", [{ id: "offering", label: "Lễ vật" }], "en")).toBe("Lễ vật");
		expect(tagLabel("feast", TAGS, "en")).toBe("feast");
	});
	it("swaps to the English label and keeps the array in Vietnamese", () => {
		expect(localizeTags(TAGS, "en")[0].label).toBe("Offering");
		expect(localizeTags(TAGS, "vi")).toBe(TAGS);
	});
});
