import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, spyOn, userEvent, waitFor, within } from "storybook/test";
import type { SettingsPatch } from "@/components/settings";
import { SETTINGS_CATALOG, SETTINGS_KEYWORDS, uiLangStory } from "@/fixtures";
import { updateSettings } from "@/hooks";
import { SettingsPage } from "@/pages";
import { DEFAULT_SETTINGS, readSettings } from "@/utils";

const DEFAULTS: SettingsPatch = {
	cardNameLang: DEFAULT_SETTINGS.cardNameLang,
	cardTextLang: DEFAULT_SETTINGS.cardTextLang,
	uiLang: DEFAULT_SETTINGS.uiLang,
	panels: { ...DEFAULT_SETTINGS.panels },
	agentView: DEFAULT_SETTINGS.agentView,
};

/** Writes the store even when nothing changes, so `persisted` reflects the storage as it is now. */
function forceWrite(): void {
	updateSettings({ agentView: "advanced" });
	updateSettings({ agentView: "basic" });
}

/** Story parameters read by `beforeEach`: the settings to start from and whether localStorage refuses writes. */
type SeedParameters = { settings?: SettingsPatch; storageBlocked?: boolean };

const meta = {
	title: "Pages/SettingsPage",
	component: SettingsPage,
	args: {
		onBack: fn(),
		api: { getCards: () => Promise.resolve(SETTINGS_CATALOG), getKeywords: () => Promise.resolve(SETTINGS_KEYWORDS) },
	},
	// The settings store is shared by every story: each one starts from its seed and leaves the defaults, stored.
	beforeEach: ({ parameters }) => {
		const seed = parameters as SeedParameters;
		const blocked = seed.storageBlocked
			? spyOn(Storage.prototype, "setItem").mockImplementation(() => {
					throw new DOMException("blocked", "SecurityError");
				})
			: undefined;
		forceWrite();
		updateSettings({ ...DEFAULTS, ...seed.settings });
		return () => {
			blocked?.mockRestore();
			forceWrite();
			updateSettings(DEFAULTS);
		};
	},
	parameters: {
		docs: {
			description: {
				component: [
					"`#settings`, entered from `Cài đặt` on the start screen. Same header as `Tra cứu bài` (title left,",
					"`Về màn hình chính` right) and the same form as the in-match dialog, on a panel card over the felt.",
					"The page reads and writes the shared settings store (`useSettings`), saved in localStorage.",
					"Esc leaves to the start screen; Tab walks the back button then every control.",
				].join(" "),
			},
		},
	},
} satisfies Meta<typeof SettingsPage>;

export default meta;
type Story = StoryObj<typeof meta>;

/** Defaults; a switch writes the store at once; `Về màn hình chính` and Esc both go back. */
export const Default: Story = {
	play: async ({ canvasElement, args }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByRole("heading", { level: 1, name: "Cài đặt" })).toBeInTheDocument();
		await waitFor(() => expect(canvasElement.querySelector("[data-language-preview]")).toHaveTextContent("Goblin Scout · Xuống mộ: rút 1 lá."));
		await expect(canvas.queryByRole("status")).toBeNull();
		await userEvent.click(canvas.getByRole("checkbox", { name: /^Log/ }));
		await expect(readSettings().panels.log).toBe(false);
		await expect(canvas.getByRole("checkbox", { name: /^Log/ })).not.toBeChecked();
		await userEvent.click(canvas.getByRole("button", { name: "Về màn hình chính" }));
		await expect(args.onBack).toHaveBeenCalledTimes(1);
		await userEvent.keyboard("{Escape}");
		await expect(args.onBack).toHaveBeenCalledTimes(2);
		// The auto-repeat of a held Esc never leaves again.
		window.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape", repeat: true, bubbles: true }));
		await expect(args.onBack).toHaveBeenCalledTimes(2);
	},
};

/** Vietnamese names, English text, bubble and chat hidden, advanced agent view. */
export const Customised: Story = {
	parameters: {
		settings: { cardNameLang: "vi", cardTextLang: "en", panels: { bubble: false, agent: true, chat: false, log: true }, agentView: "advanced" },
	},
	play: async ({ canvasElement }) => {
		await waitFor(() => expect(canvasElement.querySelector("[data-language-preview]")).toHaveTextContent("Goblin Trinh Sát · Sent to Graveyard: draw 1 card."));
	},
};

/** localStorage blocked: the page still works for this session and says so above the groups. */
export const StorageBlocked: Story = {
	parameters: { storageBlocked: true },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByRole("status")).toHaveTextContent("Không lưu được cài đặt, chỉ áp dụng trong phiên này");
		// The choice still applies for the session.
		await userEvent.click(canvas.getByRole("checkbox", { name: /^Chat/ }));
		await expect(canvas.getByRole("checkbox", { name: /^Chat/ })).not.toBeChecked();
	},
};

/** Tablet width with everything hidden: labels wrap, nothing scrolls sideways. */
export const TabletAllHidden: Story = {
	parameters: { settings: { panels: { bubble: false, agent: false, chat: false, log: false } } },
	globals: { viewport: { value: "tablet_landscape", isRotated: false } },
	play: async () => {
		await expect(document.documentElement.scrollWidth).toBeLessThanOrEqual(window.innerWidth);
	},
};

/** The page in English; a click on `Tiếng Việt` switches it back live, with no reload. */
export const English: Story = {
	beforeEach: uiLangStory("en"),
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByRole("heading", { level: 1, name: "Settings" })).toBeInTheDocument();
		await userEvent.click(canvas.getByRole("radio", { name: "Tiếng Việt" }));
		await waitFor(() => expect(canvas.getByRole("heading", { level: 1, name: "Cài đặt" })).toBeInTheDocument());
	},
};
