import { useState } from "react";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, userEvent, within } from "storybook/test";
import { DEFAULT_SETTINGS, mergeSettings, type Settings } from "@/utils";
// TODO(coder): replace with `import { SettingsPage } from "@/pages"` once it exists. The real page reads
// `useSettings()` itself (props: onBack only); seed it in the story through `updateSettings` and a
// decorator, and stub storage to fail for `StorageBlocked`. Delete `@/stories/settings/MockSettings` then.
import { MockSettingsPage as SettingsPage, type MockSettingsPageProps } from "@/stories/settings/MockSettings";

function LivePage(props: MockSettingsPageProps) {
	const [settings, setSettings] = useState<Settings>(props.settings);
	return (
		<SettingsPage
			{...props}
			settings={settings}
			onChange={(patch) => {
				setSettings((current) => mergeSettings(current, patch));
				props.onChange(patch);
			}}
		/>
	);
}

const meta = {
	title: "Pages/SettingsPage",
	component: SettingsPage,
	args: { settings: DEFAULT_SETTINGS, onChange: fn(), onBack: fn(), persisted: true },
	render: (args) => <LivePage {...args} />,
	parameters: {
		docs: {
			description: {
				component: [
					"`#settings`, entered from `Cài đặt` on the start screen. Same header as `Tra cứu bài` (title left,",
					"`Về màn hình chính` right) and the same form as the in-match dialog, on a panel card over the felt.",
					"Esc leaves to the start screen; Tab walks the back button then every control.",
					"TODO(coder): this story renders a story-local mock until `pages/SettingsPage.tsx` exists.",
				].join(" "),
			},
		},
	},
} satisfies Meta<typeof SettingsPage>;

export default meta;
type Story = StoryObj<typeof meta>;

/** Defaults; `Về màn hình chính` and Esc both go back. */
export const Default: Story = {
	play: async ({ canvasElement, args }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByRole("heading", { level: 1, name: "Cài đặt" })).toBeInTheDocument();
		await userEvent.click(canvas.getByRole("button", { name: "Về màn hình chính" }));
		await expect(args.onBack).toHaveBeenCalledTimes(1);
		await userEvent.keyboard("{Escape}");
		await expect(args.onBack).toHaveBeenCalledTimes(2);
	},
};

/** Vietnamese names, English text, bubble and chat hidden, advanced agent view. */
export const Customised: Story = {
	args: {
		settings: {
			version: 1,
			cardNameLang: "vi",
			cardTextLang: "en",
			panels: { bubble: false, agent: true, chat: false, log: true },
			agentView: "advanced",
		},
	},
};

/** localStorage blocked: the page still works for this session and says so above the groups. */
export const StorageBlocked: Story = {
	args: { persisted: false },
	play: async ({ canvasElement }) => {
		await expect(within(canvasElement).getByRole("status")).toHaveTextContent("Không lưu được cài đặt, chỉ áp dụng trong phiên này");
	},
};

/** Tablet width with everything hidden: labels wrap, nothing scrolls sideways. */
export const TabletAllHidden: Story = {
	args: { settings: { ...DEFAULT_SETTINGS, panels: { bubble: false, agent: false, chat: false, log: false } } },
	globals: { viewport: { value: "tablet_landscape", isRotated: false } },
	play: async () => {
		await expect(document.documentElement.scrollWidth).toBeLessThanOrEqual(window.innerWidth);
	},
};
