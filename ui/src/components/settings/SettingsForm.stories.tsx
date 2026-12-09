import { useState } from "react";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { Box } from "@chakra-ui/react";
import { expect, fn, userEvent, within } from "storybook/test";
import { SettingsForm, type SettingsFormProps } from "@/components/settings";
import { SETTINGS_CATALOG, SETTINGS_KEYWORDS, uiLangStory } from "@/fixtures";
import { DEFAULT_SETTINGS, mergeSettings, type Settings } from "@/utils";

/** Keeps the form live in the story: every change is applied locally and still reported to `onChange`. */
function LiveForm(props: SettingsFormProps) {
	const [settings, setSettings] = useState<Settings>(props.settings);
	return (
		<SettingsForm
			{...props}
			settings={settings}
			onChange={(patch) => {
				setSettings((current) => mergeSettings(current, patch));
				props.onChange(patch);
			}}
		/>
	);
}

const CUSTOMISED: Settings = {
	version: 2,
	cardNameLang: "vi",
	cardTextLang: "en",
	uiLang: "vi",
	panels: { bubble: false, agent: true, chat: false, log: true },
	agentView: "advanced",
};

const meta = {
	title: "Settings/SettingsForm",
	component: SettingsForm,
	args: { settings: DEFAULT_SETTINGS, onChange: fn(), persisted: true, catalog: SETTINGS_CATALOG, keywords: SETTINGS_KEYWORDS },
	render: (args) => (
		<Box maxW="xl" mx="auto" my="8" p="6" bg="panel.bg" rounded="md" borderWidth="1px" borderColor="table.zoneLine">
			<LiveForm {...args} />
		</Box>
	),
	parameters: {
		docs: {
			description: {
				component: [
					"The one settings form, rendered by both the `#settings` page and the in-match dialog.",
					"Changes apply at once (no Save button) and are written to localStorage (`cardfight.settings`).",
					"Three groups: **Ngôn ngữ lá bài** (two EN/VI segmented choices, with a live preview of a real card),",
					"**Bảng trong trận** (Chi tiết bài is listed but always on; four switches), **Agent** (Cơ bản / Nâng cao).",
					"Keyboard: Tab walks the controls; in a segmented choice the arrows move and select; Space toggles a switch.",
					"The preview renders the catalogue's Goblin Scout through the localizer; it is hidden when the card is missing.",
				].join(" "),
			},
		},
	},
} satisfies Meta<typeof SettingsForm>;

export default meta;
type Story = StoryObj<typeof meta>;

/** First open after the feature ships: exactly today's look (EN names, VI text, every panel, Cơ bản). */
export const Default: Story = {
	play: async ({ canvasElement, args }) => {
		const canvas = within(canvasElement);
		await expect(canvasElement.querySelector("[data-language-preview]")).toHaveTextContent("Goblin Scout · Xuống mộ: rút 1 lá.");
		await expect(canvas.getByRole("heading", { name: "Ngôn ngữ lá bài" })).toBeInTheDocument();
		await expect(canvas.getByRole("heading", { name: "Bảng trong trận" })).toBeInTheDocument();
		await expect(canvas.getByRole("heading", { name: "Agent" })).toBeInTheDocument();
		// Card detail is listed but cannot be hidden.
		const detail = canvas.getByRole("checkbox", { name: /Chi tiết bài/ });
		await expect(detail).toBeChecked();
		await expect(detail).toBeDisabled();
		await expect(canvas.queryByRole("status")).toBeNull();
		// A switch reports one patch carrying the full panels object.
		await userEvent.click(canvas.getByRole("checkbox", { name: /^Log/ }));
		await expect(args.onChange).toHaveBeenCalledWith({ panels: { ...DEFAULT_SETTINGS.panels, log: false } });
	},
};

/** Every value moved off its default; the preview reads "Goblin Trinh Sát · Sent to Graveyard: draw 1 card." */
export const Customised: Story = {
	args: { settings: CUSTOMISED },
	play: async ({ canvasElement }) => {
		const preview = canvasElement.querySelector<HTMLElement>("[data-language-preview]")!;
		await expect(preview).toHaveTextContent("Goblin Trinh Sát · Sent to Graveyard: draw 1 card.");
	},
};

/** Keyboard only: arrows inside the "Tên lá" choice switch the name language and the preview follows. */
export const KeyboardLanguage: Story = {
	parameters: { docs: { description: { story: "Focus the EN/VI choice of `Tên lá` with Tab, then → selects VI; the preview's name changes at once." } } },
	play: async ({ canvasElement, args }) => {
		const canvas = within(canvasElement);
		const group = canvas.getByRole("radiogroup", { name: "Tên lá" });
		const en = within(group).getByRole("radio", { name: "EN" });
		en.focus();
		await userEvent.keyboard("{ArrowRight}");
		await expect(args.onChange).toHaveBeenCalledWith({ cardNameLang: "vi" });
		await expect(canvasElement.querySelector("[data-language-preview]")).toHaveTextContent("Goblin Trinh Sát");
	},
};

/**
 * localStorage refused the write (blocked site data, private mode): the choices still apply, for this
 * session only, and the form says so at the top.
 */
export const StorageBlocked: Story = {
	args: { persisted: false },
	play: async ({ canvasElement }) => {
		await expect(within(canvasElement).getByRole("status")).toHaveTextContent("Không lưu được cài đặt, chỉ áp dụng trong phiên này");
	},
};

/**
 * Narrow column (the dialog on a small window, 18rem): every label and hint wraps under its own
 * title while the controls keep their size and stay right-aligned; nothing scrolls sideways.
 */
export const LongLabels: Story = {
	args: { persisted: false },
	render: (args) => (
		<Box w="18rem" mx="auto" my="8" p="4" bg="panel.bg" rounded="md" borderWidth="1px" borderColor="table.zoneLine" data-narrow>
			<LiveForm {...args} />
		</Box>
	),
	play: async ({ canvasElement }) => {
		const box = canvasElement.querySelector<HTMLElement>("[data-narrow]")!;
		await expect(box.scrollWidth).toBeLessThanOrEqual(box.clientWidth);
	},
};

/** The catalogue has not loaded (or lacks Goblin Scout): the preview is hidden, every control still works. */
export const NoCatalogue: Story = {
	args: { catalog: undefined, keywords: undefined },
	play: async ({ canvasElement, args }) => {
		const canvas = within(canvasElement);
		await expect(canvasElement.querySelector("[data-language-preview]")).toBeNull();
		await userEvent.click(canvas.getByRole("checkbox", { name: /^Chat/ }));
		await expect(args.onChange).toHaveBeenCalledWith({ panels: { ...DEFAULT_SETTINGS.panels, chat: false } });
	},
};

/** The interface in English: group headings and rows are English, and the `English` segment is checked. */
export const English: Story = {
	args: { settings: { ...DEFAULT_SETTINGS, uiLang: "en" } },
	beforeEach: uiLangStory("en"),
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByRole("heading", { name: "Card language" })).toBeInTheDocument();
		await expect(canvas.getByRole("heading", { name: "Match panels" })).toBeInTheDocument();
		await expect(canvas.getByRole("radio", { name: "English" })).toBeChecked();
		await expect(canvas.getByRole("radiogroup", { name: "Ngôn ngữ giao diện · Interface language" })).toBeInTheDocument();
	},
};
