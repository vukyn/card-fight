import { useEffect, useState } from "react";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, screen, userEvent, waitFor } from "storybook/test";
import { SCENARIOS } from "@/fixtures";
import { DuelTable } from "@/components/duel";
import { DEFAULT_SETTINGS, mergeSettings, type Settings } from "@/utils";
// TODO(coder): replace with `import { SettingsDialog } from "@/components/settings"` once it exists
// (same props: open, onClose, settings, onChange, persisted) and delete `@/stories/settings/MockSettings`.
import { MockSettingsDialog as SettingsDialog, type MockSettingsDialogProps } from "@/stories/settings/MockSettings";

const main1 = SCENARIOS.myMain1;

/**
 * The dialog over a live duel table. `S` reopens it after Esc, the way the duel shortcut will.
 * TODO(coder): in `DuelPage` the `S` shortcut belongs in `useDuelKeys` (`DuelShortcut` "S"), not in a
 * window listener like this story's.
 */
function InMatch(props: MockSettingsDialogProps) {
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
			<DuelTable view={main1.view} legal={main1.legal} catalog={main1.catalog} fieldSlots={3} log={main1.log} agent={main1.agent} agentItems={main1.agentItems} />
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
	args: { open: true, settings: DEFAULT_SETTINGS, onChange: fn(), onClose: fn(), persisted: true },
	render: (args) => <InMatch {...args} />,
	parameters: {
		docs: {
			description: {
				component: [
					"In-match settings: the same form as the `#settings` page, in the duel's dark panel look.",
					"Opened by **S** or the `Cài đặt` button in the side panel's top row; **Esc**, the close button or a click outside close it.",
					"Changes apply to the table behind at once (a language switch re-renders the cards, a hidden panel gives its height back).",
					"While it is open no duel key acts; on close the keyboard returns to the table.",
					"TODO(coder): this story renders a story-local mock until `components/settings/SettingsDialog.tsx` exists.",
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
