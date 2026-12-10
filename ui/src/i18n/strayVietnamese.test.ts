import { readdirSync, readFileSync } from "node:fs";
import { join, relative } from "node:path";
import { describe, expect, it } from "vitest";

const SRC = join(__dirname, "..");
const DIACRITIC = /[àáạảãâầấậẩẫăằắặẳẵèéẹẻẽêềếệểễìíịỉĩòóọỏõôồốộổỗơờớợởỡùúụủũưừứựửữỳýỵỷỹđ]/i;
const SKIPPED_DIRS = ["i18n/", "components/help/", "fixtures/"];

/** Files that keep a Vietnamese literal on purpose, with the reason. */
const STRAY_ALLOWED: Record<string, string> = {
	"utils/catalog.ts": "the search fold maps đ to d",
	"components/settings/SettingsForm.tsx": "the language's own name",
	"consts/counters.ts": "vi fallback of the server's counter labels",
	"consts/keywordFallback.ts": "vi fallback of the server's keyword labels",
};

/** Files not translated yet. Each later task removes its files; the last task deletes this list. */
const PENDING: string[] = [
	"components/board/ActionMenu.tsx",
	"components/board/CounterPills.tsx",
	"components/board/EnvZone.tsx",
	"components/board/FieldRow.tsx",
	"components/board/FieldZone.tsx",
	"components/board/Hand.tsx",
	"components/board/PhaseBar.tsx",
	"components/board/PileZone.tsx",
	"components/board/PlayerStrip.tsx",
	"components/board/SpellRow.tsx",
	"components/board/SpellZone.tsx",
	"components/board/WaterLevel.tsx",
	"components/card/StatValue.tsx",
	"components/duel/ChainStrip.tsx",
	"components/duel/CoinToss.tsx",
	"components/duel/DecisionDialog.tsx",
	"components/duel/DuelTable.tsx",
	"components/duel/GraveyardDialog.tsx",
	"components/duel/OpeningDialog.tsx",
	"components/duel/RevealOverlay.tsx",
	"components/panel/AgentPanel.tsx",
	"components/panel/CardDetail.tsx",
	"components/panel/ChatPanel.tsx",
	"components/panel/GameLog.tsx",
	"components/panel/SidePanel.tsx",
	"consts/phases.ts",
	"pages/DuelPage.tsx",
	"utils/actionLabel.ts",
	"utils/battleDestroy.ts",
	"utils/cardLabel.ts",
	"utils/describeEvent.ts",
	"utils/equips.ts",
	"utils/negation.ts",
	"utils/spell.ts",
	"utils/unitMods.ts",
];

function walk(dir: string): string[] {
	return readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
		const path = join(dir, entry.name);
		return entry.isDirectory() ? walk(path) : [path];
	});
}

/** Removes `//` and block comments, leaving string and template literals (and any `//` inside them) intact. */
export function stripComments(text: string): string {
	return text.replace(/("(?:\\.|[^"\\\n])*"|'(?:\\.|[^'\\\n])*'|`(?:\\.|[^`\\])*`)|\/\*[\s\S]*?\*\/|\/\/[^\n]*/g, (_match, literal: string | undefined) => literal ?? "");
}

describe("stray Vietnamese", () => {
	it("no Vietnamese literal outside i18n", () => {
		const found = walk(SRC)
			.map((path) => relative(SRC, path))
			.filter((file) => !SKIPPED_DIRS.some((dir) => file.startsWith(dir)))
			.filter((file) => !/\.stories\.tsx$|\.test\.tsx?$|\.d\.ts$/.test(file))
			.filter((file) => /\.tsx?$/.test(file))
			.filter((file) => DIACRITIC.test(stripComments(readFileSync(join(SRC, file), "utf8"))));
		expect(found.sort()).toEqual([...Object.keys(STRAY_ALLOWED), ...PENDING].sort());
	});
});

describe("stripComments", () => {
	it("drops comments but keeps a literal that holds // or /*", () => {
		expect(DIACRITIC.test(stripComments('const a = 1; // Việt'))).toBe(false);
		expect(DIACRITIC.test(stripComments("/* Việt */ const a = 1;"))).toBe(false);
		expect(DIACRITIC.test(stripComments('const a = "http://x"; const b = "Việt";'))).toBe(true);
		expect(DIACRITIC.test(stripComments('const a = "//"; const b = "Việt";'))).toBe(true);
		expect(DIACRITIC.test(stripComments("const a = '/*'; const b = 'Việt';"))).toBe(true);
	});
});
