import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, screen, userEvent, waitFor, within } from "storybook/test";
import { HowToPlayDialog } from "@/components/help";
import { CATALOG, KEYWORDS } from "@/fixtures";

const onClose = fn();

const meta = {
	title: "Help/HowToPlayDialog",
	component: HowToPlayDialog,
	args: { open: true, onClose, catalog: CATALOG, keywords: KEYWORDS },
	beforeEach: () => {
		onClose.mockClear();
	},
} satisfies Meta<typeof HowToPlayDialog>;

export default meta;
type Story = StoryObj<typeof meta>;

/** Opens on the basics: goal, setup, the table sketch and a card's stats. */
export const Basics: Story = {
	play: async () => {
		const dialog = await screen.findByRole("dialog", { name: "Cách chơi" });
		await expect(within(dialog).getByRole("tab", { name: "Cơ bản", selected: true })).toBeInTheDocument();
		// The dialog fades in, so visibility settles after the first frame.
		await waitFor(() => expect(within(dialog).getByText("Mục tiêu")).toBeVisible());
		await expect(dialog.textContent).toContain("Một số hiệu ứng hồi HP, nhưng HP không bao giờ vượt quá 30.");
		await expect(dialog.textContent).toContain("Khi đối thủ có Trái Đắng trên sân, mỗi lần bạn hồi HP thành mất HP");
		await expect(dialog.textContent).toContain("Khi đối thủ có Phòng Ác Mộng trên sân, mỗi lần bạn nhận sát thương từ hiệu ứng, bạn nhận thêm 1");
	},
};

export const Turn: Story = { args: { defaultTab: "turn" } };

export const Summon: Story = { args: { defaultTab: "summon" } };

/** The summon tab explains the three costs, each with an example card whose cost line comes from RulesText. */
export const SummonCosts: Story = {
	args: { defaultTab: "summon" },
	play: async () => {
		const dialog = await screen.findByRole("dialog", { name: "Cách chơi" });
		await waitFor(() => expect(within(dialog).getByText("Chi phí summon")).toBeVisible());
		await expect(within(dialog).getAllByText("Hiến tế").length).toBeGreaterThan(0);
		await expect(within(dialog).getAllByText("Trả máu").length).toBeGreaterThan(0);
		const presence = within(dialog).getByTestId("presence-example");
		await expect(presence.textContent).toContain('Hiện diện ("Goblin Queen")');
		await expect(dialog.textContent).toContain("Không có quái khớp điều kiện để Hiện diện");
		const factions = within(dialog).getByTestId("factions");
		await expect(factions.textContent).toContain("không có dòng Phe");
		await expect(factions.textContent).toContain("Hiệp sĩ");
		await expect(factions.textContent).toContain("Hiến tế (1 Phe Goblin)");
		await expect(factions.textContent).toContain("Phe không in ở mặt lá");
		const sacrifice = within(dialog).getByTestId("sacrifice-example");
		await expect(sacrifice.textContent).toContain("Hiến tế");
		const blood = within(dialog).getByTestId("blood-example");
		await expect(blood.textContent).toContain("Trả máu");
		await expect(dialog.textContent).toContain("HP phải lớn hơn số máu phải trả");
	},
};

/** Every row of the battle table, with your card attacking Claude's. */
export const Battle: Story = {
	args: { defaultTab: "battle" },
	play: async () => {
		const dialog = await screen.findByRole("dialog", { name: "Cách chơi" });
		const examples = within(dialog).getByRole("list", { name: "Ví dụ battle" });
		await expect(within(examples).getAllByRole("listitem")).toHaveLength(7);
		// The tie between two attackers destroys both cards.
		const tie = examples.querySelector('[data-example="tie-attack"]') as HTMLElement;
		await expect(tie.querySelectorAll("[data-destroyed]")).toHaveLength(2);
		// The Khiêu khích targeting rule is stated.
		await expect(dialog.textContent).toContain("bạn chỉ được chọn quái có Khiêu khích làm mục tiêu tấn công");
	},
};

/** Both effect kinds: Goblin Scout's automatic one and Slime's choice. */
export const Effects: Story = {
	args: { defaultTab: "effects" },
	play: async () => {
		const dialog = await screen.findByRole("dialog", { name: "Cách chơi" });
		await waitFor(() => expect(within(dialog).getByText("Hiệu ứng cần chọn")).toBeVisible());
		const slime = within(dialog).getByTestId("slime-effect");
		await expect(slime.textContent).toContain("có thể Triệu hồi ĐB 1 Baby Slime (ATK 1 / DEF 1).");
		await expect(slime.textContent).toContain("không vào mộ");
		await expect(dialog.textContent).toContain("rút 1 lá.");
	},
};

/** The activated-effects rules: when, once per turn, the graveyard card stays, and how to open the graveyard. */
export const ActivatedEffects: Story = {
	args: { defaultTab: "effects" },
	play: async () => {
		const dialog = await screen.findByRole("dialog", { name: "Cách chơi" });
		await waitFor(() => expect(within(dialog).getByText("Hiệu ứng chủ động")).toBeVisible());
		const text = within(dialog).getByTestId("activated-effects").textContent ?? "";
		await expect(text).toContain("Main 1 hoặc Main 2 của lượt bạn");
		await expect(text).toContain("một lần mỗi lượt");
		await expect(text).toContain("vẫn nằm trong mộ");
		await expect(text).toContain("phím G");
		await expect(text).toContain("lá Môi trường");
	},
};

/** The Lá Phép rules: what a spell is, when it is cast, no summon used, the hand limit, the "trên sân" wording and Lucky Rummage. */
export const SpellCards: Story = {
	args: { defaultTab: "effects" },
	play: async () => {
		const dialog = await screen.findByRole("dialog", { name: "Cách chơi" });
		await waitFor(() => expect(within(dialog).getByRole("heading", { name: "Lá Phép" })).toBeVisible());
		const text = within(dialog).getByTestId("spell-cards").textContent ?? "";
		await expect(text).toContain("khung ảnh có đỉnh vòm");
		await expect(text).toContain("tia sáng là Dùng ngay");
		await expect(text).toContain("Main 1 hoặc Main 2 của lượt bạn");
		await expect(text).toContain("không tốn lượt summon");
		await expect(text).toContain("giới hạn 5 lá");
		await expect(text).toContain('"trên sân của bạn" là chỉ field của bạn');
		await expect(text).toContain("Lucky Rummage");
	},
};

/** The Lá Phép trên sân rules: the zones, equip, environment, leaving the field and Gust (the same text as docs/HowToPlay.md). */
export const FieldSpells: Story = {
	args: { defaultTab: "effects" },
	play: async () => {
		const dialog = await screen.findByRole("dialog", { name: "Cách chơi" });
		await waitFor(() => expect(within(dialog).getByRole("heading", { name: "Lá Phép trên sân" })).toBeVisible());
		const text = within(dialog).getByTestId("field-spells").textContent ?? "";
		await expect(text).toContain("3 ô Phép/Bẫy");
		await expect(text).toContain("1 ô Môi trường");
		await expect(text).toContain("Iron Sword +2");
		// EFX-080: negated monsters, Silencing Seal and Royal Edict's battle-damage drawback.
		await expect(text).toContain("Quái bị vô hiệu (nhãn Bị vô hiệu trên ô)");
		await expect(text).toContain("lượt này đối thủ không nhận sát thương chiến đấu (sát thương từ hiệu ứng vẫn tính)");
		await expect(text).toContain("Ancient Forest");
		await expect(text).toContain("khi quái của nó rời field");
		await expect(text).toContain("Bất tử cứu quái thì lá trang bị vẫn ở lại");
		await expect(text).toContain("Gust");
	},
};

/** The Lá Bẫy rules name Bottomless Well's trigger and what it counts (EFX-086; the same text as docs/HowToPlay.md). */
export const TrapCards: Story = {
	args: { defaultTab: "effects" },
	play: async () => {
		const dialog = await screen.findByRole("dialog", { name: "Cách chơi" });
		await waitFor(() => expect(within(dialog).getByRole("heading", { name: "Lá Bẫy" })).toBeVisible());
		const text = within(dialog).getByTestId("traps").textContent ?? "";
		await expect(text).toContain("Bottomless Well (Giếng Không Đáy): Khi đối thủ kích hoạt hiệu ứng rút bài hoặc tìm bài");
		await expect(text).toContain("không tính hiệu ứng chỉ cho bạn rút bài (như Heaven's Bounty, Nullify), lượt rút bài thường, lấy bài từ mộ hay cướp bài trên tay");
	},
};

/** The counters section explains counters, Cuối lượt and both cards that use them. */
export const Counters: Story = {
	args: { defaultTab: "effects" },
	play: async () => {
		const dialog = await screen.findByRole("dialog", { name: "Cách chơi" });
		await waitFor(() => expect(within(dialog).getByText("Counter và Cuối lượt")).toBeVisible());
		const text = within(dialog).getByTestId("counters").textContent ?? "";
		await expect(text).toContain("tối đa 2");
		await expect(text).toContain("Dragon Whelp");
		await expect(text).toContain("Squire");
	},
};

/** The keywords tab lists exactly the live keywords, each as coloured text with the same words the cards use. */
export const Keywords: Story = {
	args: { defaultTab: "keywords" },
	play: async () => {
		const dialog = await screen.findByRole("dialog", { name: "Cách chơi" });
		await waitFor(() => expect(within(dialog).getByRole("list", { name: "Từ khoá" })).toBeVisible());
		const list = within(dialog).getByRole("list", { name: "Từ khoá" });
		// Label chips are the direct children of each row's [data-effect]; in-text terms (an explain may name one) sit in the nested body span.
		const chips = [...list.querySelectorAll("[data-effect] > [data-keyword]")].map((chip) => chip.textContent);
		await expect(chips).toEqual(["Bị phá:", "Xuống mộ:", "Hiện diện:", "Hiến tế:", "Trả máu:", "Tự huỷ:", "Khiêu khích:", "Bay:", "Tiêu diệt:", "Mỗi lượt:", "Dưới mộ:", "Trên sân:", "Triệu hồi ĐB:", "Triệu hồi thường:", "Khi được Triệu hồi thường:", "Đầu lượt:", "Đầu lượt của đối thủ:", "Cuối lượt:", "Khi tấn công:", "Khi hồi máu:", "Khi quái được gắn bị phá:", "Khi gắn:", "Bất tử:", "Thu hồi:", "Kích hoạt:", "Khi bị tấn công:", "Khi đối thủ Triệu hồi thường:", "Khi đối thủ kích hoạt hiệu ứng:", "Khi đối thủ kích hoạt hiệu ứng rút bài hoặc tìm bài:", "Khi quái của bạn bị phá trong chiến đấu:", "Khi quái của bạn bị phá:", "Rời sân:", "Từ tay:", "Khi đối thủ Triệu hồi ĐB:", "Khi đối thủ Triệu hồi lá thứ 3:", "Xuống theo quân:"]);
		// Self-destruct lists its five conditions, in the keyword's own order.
		const conditions = within(dialog).getByRole("list", { name: "Điều kiện Tự huỷ" });
		await expect([...conditions.querySelectorAll("[data-condition]")].map((item) => item.getAttribute("data-condition"))).toEqual([
			"after_attack",
			"own_turn_end",
			"opponent_turn_end",
			"hand_empty",
			"targeted",
		]);
		await expect(conditions.textContent).toContain("khi hết bài trên tay");
	},
};

/** The trigger table has a Tiêu diệt column and the row of the attack that fires it. */
export const KillTrigger: Story = {
	args: { defaultTab: "keywords" },
	play: async () => {
		const dialog = await screen.findByRole("dialog", { name: "Cách chơi" });
		await waitFor(() => expect(within(dialog).getByRole("columnheader", { name: "Tiêu diệt" })).toBeVisible());
		const row = within(dialog).getByRole("row", { name: /Quái tấn công phá được quái của đối phương/ });
		await expect(within(row).getAllByText("Kích hoạt")).toHaveLength(3);
		await expect(dialog.textContent).toContain("Tiêu diệt chỉ kích hoạt khi quái đó đang tấn công");
	},
};

export const Keys: Story = {
	args: { defaultTab: "keys" },
	play: async () => {
		const dialog = await screen.findByRole("dialog", { name: "Cách chơi" });
		await waitFor(() => expect(within(dialog).getByText(/Hộp thoại hiệu ứng/)).toBeVisible());
		await expect(within(dialog).getByText(/muốn từ chối thì chọn Bỏ qua/)).toBeInTheDocument();
	},
};

/** No catalogue (it failed to load, or the start page has not fetched it): the cards are art-less. */
export const NoArt: Story = { args: { defaultTab: "battle", catalog: undefined } };

/** The arrow keys walk the tabs; Esc closes the guide. */
export const Keyboard: Story = {
	play: async () => {
		const dialog = await screen.findByRole("dialog", { name: "Cách chơi" });
		// The dialog moves focus inside itself once it has opened; take it only after that.
		await waitFor(() => expect(dialog.contains(document.activeElement)).toBe(true));
		const first = within(dialog).getByRole("tab", { name: "Cơ bản" });
		first.focus();
		await waitFor(() => expect(first).toHaveFocus());
		await userEvent.keyboard("{ArrowRight}");
		await waitFor(() => expect(within(dialog).getByRole("tab", { name: "Một lượt", selected: true })).toHaveFocus());
		await userEvent.keyboard("{Escape}");
		await waitFor(() => expect(onClose).toHaveBeenCalled());
	},
};
