import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, userEvent, waitFor, within } from "storybook/test";
import { SourceDialog } from ".";

const LUA = `function on_graveyard(ctx)
  ctx.draw(ctx.owner, 1)
end`;

const RECORD = `# Goblin Scout (\`goblin_scout\`, \`BAS-001\`)

Trinh sát goblin. Khi vẽ lại, giữ các đặc điểm:
- áo choàng rách, **dao găm** bên hông;
- mắt vàng.

## \`goblin_scout.webp\`

- **Bản in dùng ảnh này:** \`normal\`, \`foil\`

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

/** A script is one highlighted Lua code box with one copy icon; copying swaps it for "Đã chép". */
export const Lua: Story = {
	play: async ({ args }) => {
		await waitFor(() => expect(document.querySelectorAll("[data-source-code]")).toHaveLength(1));
		await expect(body().getByText("Goblin Scout · goblin_scout.lua")).toBeInTheDocument();
		const code = document.querySelector("[data-source-code] pre")!;
		await expect(code.getAttribute("data-language")).toBe("lua");
		await expect(code.querySelector(".hljs-keyword")?.textContent).toBe("function");
		await expect(code.textContent).toBe(LUA);
		const copy = body().getByRole("button", { name: "Sao chép" });
		await expect(copy.textContent).toBe(""); // an icon, no text label
		await userEvent.click(copy);
		await waitFor(() => expect(args.clipboard!.writeText).toHaveBeenCalledWith(LUA));
		await expect(await body().findByRole("button", { name: "Đã chép" })).toBeInTheDocument();
	},
};

/** A prompt record is Markdown: headings, lists, bold and inline code render; each fenced block is a code box with its own copy icon. */
export const PromptRecord: Story = {
	args: { title: "Goblin Scout · goblin_scout.md", kind: "record", load: () => Promise.resolve(RECORD) },
	play: async ({ args }) => {
		await waitFor(() => expect(document.querySelectorAll("[data-source-code]")).toHaveLength(2));
		const md = document.querySelector("[data-source-markdown]")!;
		await expect(md.querySelector("h1")?.textContent).toBe("Goblin Scout (goblin_scout, BAS-001)");
		await expect(md.querySelector("h2 code")?.textContent).toBe("goblin_scout.webp");
		await expect(md.querySelectorAll("li")).toHaveLength(3);
		await expect(md.querySelector("strong")?.textContent).toBe("dao găm");
		await expect(md.textContent).not.toContain("**");
		await expect(md.textContent).not.toContain("# ");
		await expect(body().getAllByRole("button", { name: "Sao chép" })).toHaveLength(2);
		await userEvent.click(body().getAllByRole("button", { name: "Sao chép" })[1]);
		await waitFor(() => expect(args.clipboard!.writeText).toHaveBeenCalledWith("text, watermark, extra fingers"));
	},
};

/** Raw HTML in a record is not rendered (react-markdown's default). */
export const RawHtmlIgnored: Story = {
	args: { kind: "record", load: () => Promise.resolve("Hi <img src=x onerror=alert(1)> there") },
	play: async () => {
		await waitFor(() => expect(document.querySelector("[data-source-markdown]")).not.toBeNull());
		expect(document.querySelector("[data-source-markdown] img")).toBeNull();
	},
};

/** An unclosed fence runs to the end of the record, as CommonMark says: one code box, no crash. */
export const UnclosedFence: Story = {
	args: { kind: "record", load: () => Promise.resolve("Intro\n\n```text\nnever closed") },
	play: async () => {
		await waitFor(() => expect(document.querySelectorAll("[data-source-code]")).toHaveLength(1));
		await expect(body().getByText("Intro")).toBeInTheDocument();
		await expect(document.querySelector("[data-source-code] pre")?.textContent).toBe("never closed");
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
