import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, userEvent, waitFor, within } from "storybook/test";
import { SourceDialog } from ".";

const LUA = `function on_graveyard(ctx)
  ctx.draw(ctx.owner, 1)
end`;

const RECORD = `# goblin_scout

Prompt used for the normal printing.

\`\`\`text
A small goblin scout peeking over a rock, painterly fantasy.
\`\`\`

Negative prompt:

\`\`\`text
text, watermark, extra fingers
\`\`\`
`;

const clipboard = () => ({ writeText: fn(async () => {}) });

const meta = {
	title: "Components/Catalog/SourceDialog",
	component: SourceDialog,
	args: { open: true, title: "Goblin Scout · goblin_scout.lua", kind: "script", load: () => Promise.resolve(LUA), onClose: fn(), clipboard: clipboard() },
} satisfies Meta<typeof SourceDialog>;
export default meta;
type Story = StoryObj<typeof meta>;

const body = () => within(document.body);

/** A script is one code box with one copy button; copying turns the label to "Đã chép". */
export const Lua: Story = {
	play: async ({ args }) => {
		await waitFor(() => expect(document.querySelectorAll("[data-source-code]")).toHaveLength(1));
		await expect(body().getByText("Goblin Scout · goblin_scout.lua")).toBeInTheDocument();
		await expect(body().getAllByRole("button", { name: "Sao chép" })).toHaveLength(1);
		await userEvent.click(body().getByRole("button", { name: "Sao chép" }));
		await waitFor(() => expect(args.clipboard!.writeText).toHaveBeenCalledWith(LUA));
		await expect(await body().findByRole("button", { name: "Đã chép" })).toBeInTheDocument();
	},
};

/** A prompt record: prose stays text, each fenced block is its own code box with its own copy button. */
export const PromptRecord: Story = {
	args: { title: "Goblin Scout · goblin_scout.md", kind: "record", load: () => Promise.resolve(RECORD) },
	play: async () => {
		await waitFor(() => expect(document.querySelectorAll("[data-source-code]")).toHaveLength(2));
		await expect(body().getAllByRole("button", { name: "Sao chép" })).toHaveLength(2);
		await expect(body().getByText(/Prompt used for the normal printing\./)).toBeInTheDocument();
	},
};

/** An unclosed fence is plain text: no code box, no crash. */
export const UnclosedFence: Story = {
	args: { kind: "record", load: () => Promise.resolve("Intro\n\n```text\nnever closed") },
	play: async () => {
		await waitFor(() => expect(body().getByText(/never closed/)).toBeInTheDocument());
		expect(document.querySelectorAll("[data-source-code]")).toHaveLength(0);
	},
};

export const Loading: Story = {
	args: { load: () => new Promise<string>(() => {}) },
	play: async () => {
		await expect(await body().findByRole("status")).toHaveTextContent("Đang tải…");
	},
};

export const Error: Story = {
	args: { load: () => Promise.reject(new globalThis.Error("404")) },
	play: async () => {
		await expect(await body().findByRole("alert")).toHaveTextContent("Không tải được tệp");
	},
};

/** No Clipboard API (plain HTTP): the viewer still shows the text, without a copy button. */
export const NoClipboard: Story = {
	args: { clipboard: null },
	play: async () => {
		await waitFor(() => expect(document.querySelectorAll("[data-source-code]")).toHaveLength(1));
		expect(body().queryByRole("button", { name: /Sao chép|Đã chép/ })).toBeNull();
	},
};

/** A refused clipboard write changes nothing: the button keeps "Sao chép", no crash. */
export const CopyRejected: Story = {
	args: { clipboard: { writeText: fn(() => Promise.reject(new globalThis.Error("denied"))) } },
	play: async ({ args }) => {
		await userEvent.click(await body().findByRole("button", { name: "Sao chép" }));
		await waitFor(() => expect(args.clipboard!.writeText).toHaveBeenCalled());
		await new Promise((resolve) => setTimeout(resolve, 100));
		await expect(body().getByRole("button", { name: "Sao chép" })).toBeInTheDocument();
		expect(body().queryByRole("button", { name: "Đã chép" })).toBeNull();
	},
};
