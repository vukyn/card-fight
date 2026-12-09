import { useEffect, useState } from "react";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, screen, userEvent, waitFor, within } from "storybook/test";
import { SCENARIOS, SETTINGS_CATALOG, SETTINGS_KEYWORDS, uiLangStory } from "@/fixtures";
import { DuelTable } from "@/components/duel";
import { SettingsDialog, type SettingsDialogProps } from "@/components/settings";
import { DEFAULT_SETTINGS, mergeSettings, type Settings } from "@/utils";

const main1 = SCENARIOS.myMain1;

/**
 * The dialog over a duel table, the table following the settings. `S` reopens it after Esc; in
 * `DuelPage` that key is `useDuelKeys`' `S` shortcut, here a window listener stands in for it.
 */
function InMatch(props: SettingsDialogProps) {
	const [open, setOpen] = useState(props.open);
	const [settings, setSettings] = useState<Settings>(props.settings);
	useEffect(() => {
		const onKeyDown = (event: KeyboardEvent) => {
			if (!open && event.key.toLowerCase() === "s" && !event.repeat) setOpen(true);
		};
		window.addEventListener("keydown", onKeyDown);
		return () => window.removeEventListener("keydown", onKeyDown);
	}, [open]);
	return (
		<>
			<DuelTable view={main1.view} legal={main1.legal} catalog={main1.catalog} fieldSlots={3} log={main1.log} agent={main1.agent} agentItems={main1.agentItems} panels={settings.panels} onSettings={() => setOpen(true)} />
			<SettingsDialog
				{...props}
				open={open}
				settings={settings}
				onChange={(patch) => {
					setSettings((current) => mergeSettings(current, patch));
					props.onChange(patch);
				}}
				onClose={() => {
					setOpen(false);
					props.onClose();
				}}
			/>
		</>
	);
}

const meta = {
	title: "Settings/SettingsDialog",
	component: SettingsDialog,
	args: { open: true, settings: DEFAULT_SETTINGS, onChange: fn(), onClose: fn(), persisted: true, catalog: SETTINGS_CATALOG, keywords: SETTINGS_KEYWORDS },
	render: (args) => <InMatch {...args} />,
	parameters: {
		docs: {
			description: {
				component: [
					"In-match settings: the same form as the `#settings` page, in the duel's dark panel look.",
					"Opened by **S** or the `Cài đặt` button in the side panel's top row; **Esc**, the close button or a click outside close it.",
					"Changes apply to the table behind at once (a language switch re-renders the cards, a hidden panel gives its height back).",
					"While it is open no duel key acts; on close the keyboard returns to the table.",
				].join(" "),
			},
		},
	},
} satisfies Meta<typeof SettingsDialog>;

export default meta;
type Story = StoryObj<typeof meta>;

/** Open over your Main 1; Esc closes it, `S` opens it again. */
export const Default: Story = {
	play: async ({ args }) => {
		const dialog = await screen.findByRole("dialog", { name: "Cài đặt" });
		// The open animation starts at opacity 0.
		await waitFor(() => expect(dialog).toBeVisible());
		await userEvent.keyboard("{Escape}");
		await waitFor(() => expect(args.onClose).toHaveBeenCalledTimes(1));
		await waitFor(() => expect(screen.queryByRole("dialog", { name: "Cài đặt" })).toBeNull());
		await userEvent.keyboard("s");
		const reopened = await screen.findByRole("dialog", { name: "Cài đặt" });
		await waitFor(() => expect(reopened).toBeVisible());
	},
};

/** Hiding the log in the dialog takes it off the table behind at once: the block leaves the DOM. */
export const HidesPanelBehind: Story = {
	play: async ({ args, canvasElement }) => {
		const dialog = await screen.findByRole("dialog", { name: "Cài đặt" });
		await waitFor(() => expect(dialog).toBeVisible());
		await expect(canvasElement.querySelector('[aria-label="Log ván"]')).not.toBeNull();
		await userEvent.click(within(dialog).getByRole("checkbox", { name: /^Log/ }));
		await expect(args.onChange).toHaveBeenCalledWith({ panels: { ...DEFAULT_SETTINGS.panels, log: false } });
		await waitFor(() => expect(canvasElement.querySelector('[aria-label="Log ván"]')).toBeNull());
	},
};

/** Keyboard only: Tab reaches every control inside the dialog and never leaves it (focus trap). */
export const KeyboardOnly: Story = {
	play: async () => {
		const dialog = await screen.findByRole("dialog", { name: "Cài đặt" });
		await waitFor(() => expect(dialog.contains(document.activeElement)).toBe(true));
		for (let press = 0; press < 12; press++) {
			await userEvent.tab();
			await expect(dialog.contains(document.activeElement)).toBe(true);
		}
	},
};

/** localStorage refused the write: the note sits at the top of the dialog body. */
export const StorageBlocked: Story = {
	args: { persisted: false },
	play: async () => {
		const dialog = await screen.findByRole("dialog", { name: "Cài đặt" });
		await expect(dialog.querySelector("[data-storage-blocked]")).toHaveTextContent("Không lưu được cài đặt, chỉ áp dụng trong phiên này");
	},
};

/** Laptop height (1280×720): the body scrolls inside the dialog, the header and Esc hint stay put. */
export const LaptopHeight: Story = {
	args: { persisted: false },
	globals: { viewport: { value: "laptop", isRotated: false } },
	play: async () => {
		const dialog = await screen.findByRole("dialog", { name: "Cài đặt" });
		await waitFor(() => expect(dialog.getBoundingClientRect().bottom).toBeLessThanOrEqual(window.innerHeight));
	},
};

/** The dialog in English: title and footer follow `uiLang`. */
export const English: Story = {
	args: { settings: { ...DEFAULT_SETTINGS, uiLang: "en" } },
	beforeEach: uiLangStory("en"),
	play: async () => {
		const dialog = await screen.findByRole("dialog", { name: "Settings" });
		await expect(within(dialog).getByText("Changes apply at once")).toBeInTheDocument();
		await expect(within(dialog).getByText("close", { exact: false })).toBeInTheDocument();
	},
};
