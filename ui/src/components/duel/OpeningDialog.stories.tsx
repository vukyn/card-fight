import { useState } from "react";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, userEvent, waitFor, within } from "storybook/test";
import { CATALOG, KEYWORDS, card, uiLangStory } from "@/fixtures";
import { OpeningDialog, type OpeningDialogProps } from "@/components/duel";
import { updateSettings } from "@/hooks";

const meta = {
	title: "Duel/OpeningDialog",
	component: OpeningDialog,
	args: {
		open: true,
		hand: ["goblin_scout", "knight", "long_name_hero"].map((id) => card(id)),
		catalog: CATALOG,
		keywords: KEYWORDS,
		onChoose: fn(),
	},
	// The settings store is shared by every story: each one starts at the Vietnamese copy.
	beforeEach: () => updateSettings({ cardTextLang: "vi" }),
} satisfies Meta<typeof OpeningDialog>;

export default meta;
type Story = StoryObj<typeof meta>;

const dialog = () => within(document.body).findByRole("dialog", { name: "Đổi bài đầu trận?" });

/** Your three dealt cards and the two answers; "Giữ bài" holds focus, an arrow moves to "Đổi bài", Enter sends `redraw` once. */
export const Default: Story = {
	play: async ({ args }) => {
		const found = await dialog();
		await expect(within(found).getAllByRole("button").map((button) => button.textContent)).toEqual(["Giữ bài", "Đổi bài"]);
		await expect(found.querySelectorAll("[data-opening-hand] [data-card]")).toHaveLength(3);
		const keep = within(found).getByRole("button", { name: "Giữ bài" });
		await waitFor(() => expect(keep).toHaveFocus());
		await userEvent.keyboard("{ArrowDown}");
		await expect(within(found).getByRole("button", { name: "Đổi bài" })).toHaveFocus();
		await userEvent.keyboard("{Enter}{Enter}");
		await expect(args.onChoose).toHaveBeenCalledTimes(1);
		await expect(args.onChoose).toHaveBeenCalledWith("redraw");
	},
};

function CountdownNow(props: OpeningDialogProps & { inMs: number }) {
	const { inMs, ...rest } = props;
	const [deadline] = useState(() => Date.now() + inMs);
	return <OpeningDialog {...rest} deadline={deadline} />;
}

/** The server keeps your hand when the countdown ends: "Tự giữ bài sau Ns", ticking down to 0. */
export const Countdown: Story = {
	render: (args) => <CountdownNow {...args} inMs={1600} />,
	play: async () => {
		const found = await dialog();
		const timer = found.querySelector("[data-countdown]")!;
		await expect(timer).toHaveTextContent(/^Tự giữ bài sau [12]s$/);
		await waitFor(() => expect(timer).toHaveTextContent("Tự giữ bài sau 0s"), { timeout: 3000 });
	},
};

function LostPlay(props: OpeningDialogProps) {
	const [legal, setLegal] = useState<unknown[]>([]);
	// The play is dropped; a fresh snapshot (a new `legal` array) follows a moment later.
	const onChoose: OpeningDialogProps["onChoose"] = (choice) => {
		props.onChoose(choice);
		setTimeout(() => setLegal([]), 150);
	};
	return <OpeningDialog {...props} legal={legal} onChoose={onChoose} />;
}

/** A play the socket dropped: the dialog stays open, and once a fresh snapshot (a new `legal`) arrives, a second click sends again. */
export const LostPlayAsksAgain: Story = {
	render: (args) => <LostPlay {...args} />,
	play: async ({ args }) => {
		const redraw = within(await dialog()).getByRole("button", { name: "Đổi bài" });
		await userEvent.click(redraw);
		await userEvent.click(redraw);
		await expect(args.onChoose).toHaveBeenCalledTimes(1);
		await new Promise((resolve) => setTimeout(resolve, 400));
		await userEvent.click(redraw);
		await expect(args.onChoose).toHaveBeenCalledTimes(2);
	},
};

/** The title, the buttons and the countdown in English; a live switch to Vietnamese re-renders them. */
export const English: Story = {
	args: { deadline: Date.now() + 30000 },
	beforeEach: uiLangStory("en"),
	play: async () => {
		const found = await within(document.body).findByRole("dialog", { name: "Redraw your opening hand?" });
		await expect(within(found).getAllByRole("button").map((button) => button.textContent)).toEqual(["Keep", "Redraw"]);
		await expect(found).toHaveTextContent(/Auto-keeps in \d+s/);
		updateSettings({ uiLang: "vi" });
		await waitFor(() => expect(within(document.body).getByRole("dialog", { name: "Đổi bài đầu trận?" })).toBeInTheDocument());
		await expect(within(document.body).getByRole("dialog")).toHaveTextContent(/Tự giữ bài sau \d+s/);
	},
};
