"use client";

import type { ReactNode } from "react";
import { Badge, Box, Button, CloseButton, Dialog, Flex, Grid, HStack, Kbd, List, Portal, Stack, Table, Tabs, Text } from "@chakra-ui/react";
import type { Card, CardInfo, Keyword, Stance } from "@/types";
import { CardFace, EffectText } from "@/components/card";
import { PhaseBar } from "@/components/board";
import { cardArt } from "@/utils";
import { BATTLE_EXAMPLES, EXAMPLE_CARDS, type BattleExample } from "./examples";

export type HowToPlayTab = "basics" | "turn" | "summon" | "battle" | "effects" | "keywords" | "keys";

export interface HowToPlayDialogProps {
	open: boolean;
	onClose(): void;
	/** Lends the example cards their art; without it they render art-less. */
	catalog?: Record<string, CardInfo>;
	/** The live effect keywords: the "Từ khoá" tab lists them and the examples show them as chips. */
	keywords?: Keyword[];
	/** The tab shown when the dialog opens. */
	defaultTab?: HowToPlayTab;
	/** Where focus goes on close; defaults to the element that opened the dialog. */
	finalFocusEl?: () => HTMLElement | null;
}

const TABS: { value: HowToPlayTab; label: string }[] = [
	{ value: "basics", label: "Cơ bản" },
	{ value: "turn", label: "Một lượt" },
	{ value: "summon", label: "Summon & thế" },
	{ value: "battle", label: "Battle" },
	{ value: "effects", label: "Hiệu ứng" },
	{ value: "keywords", label: "Từ khoá" },
	{ value: "keys", label: "Phím tắt" },
];

/**
 * The rules guide, with the real card faces and phase bar as illustrations. It only explains:
 * every number in it is written out by hand and nothing here decides what is legal in a match.
 * The duel keys must be off while it is open (as with `ConfirmDialog`); Esc closes it and the
 * arrow keys move between tabs.
 */
export function HowToPlayDialog({ open, onClose, catalog = {}, keywords, defaultTab = "basics", finalFocusEl }: HowToPlayDialogProps) {
	return (
		<Dialog.Root
			open={open}
			placement="center"
			scrollBehavior="inside"
			size="xl"
			finalFocusEl={finalFocusEl}
			onOpenChange={(details) => {
				if (!details.open) onClose();
			}}
		>
			<Portal>
				<Dialog.Backdrop />
				<Dialog.Positioner>
					<Dialog.Content data-how-to-play maxW="4xl" bg="panel.bg" color="panel.fg" borderWidth="1px" borderColor="table.zoneLine">
						<Dialog.Header>
							<Dialog.Title fontSize="xl" fontWeight="800">
								Cách chơi
							</Dialog.Title>
						</Dialog.Header>
						<Dialog.CloseTrigger asChild>
							<CloseButton size="sm" color="panel.fg" aria-label="Đóng" />
						</Dialog.CloseTrigger>
						<Dialog.Body>
							<Tabs.Root defaultValue={defaultTab} variant="enclosed" lazyMount fitted>
								<Tabs.List bg="blackAlpha.400" flexWrap="wrap">
									{TABS.map((tab) => (
										<Tabs.Trigger
											key={tab.value}
											value={tab.value}
											color="panel.muted"
											fontWeight="600"
											_selected={{ bg: "cursor.ring", color: "cursor.ink" }}
										>
											{tab.label}
										</Tabs.Trigger>
									))}
								</Tabs.List>
								<Tabs.Content value="basics">
									<BasicsSection catalog={catalog} />
								</Tabs.Content>
								<Tabs.Content value="turn">
									<TurnSection />
								</Tabs.Content>
								<Tabs.Content value="summon">
									<SummonSection catalog={catalog} keywords={keywords} />
								</Tabs.Content>
								<Tabs.Content value="battle">
									<BattleSection catalog={catalog} />
								</Tabs.Content>
								<Tabs.Content value="effects">
									<EffectsSection catalog={catalog} keywords={keywords} />
								</Tabs.Content>
								<Tabs.Content value="keywords">
									<KeywordsSection keywords={keywords} />
								</Tabs.Content>
								<Tabs.Content value="keys">
									<KeysSection />
								</Tabs.Content>
							</Tabs.Root>
						</Dialog.Body>
						<Dialog.Footer>
							<Button bg="cursor.ring" color="cursor.ink" _hover={{ bg: "cursor.ring" }} onClick={onClose}>
								Đã hiểu
							</Button>
						</Dialog.Footer>
					</Dialog.Content>
				</Dialog.Positioner>
			</Portal>
		</Dialog.Root>
	);
}

type CatalogProps = { catalog: Record<string, CardInfo> };

/** An example card in its catalogue art (if any); a destroyed one is greyed out and marked. */
function ExampleCard({
	card,
	catalog,
	stance = "attack",
	size = "board",
	destroyed = false,
	keywords,
}: CatalogProps & { card: Card; stance?: Stance; size?: "board" | "hand" | "detail"; destroyed?: boolean; keywords?: Keyword[] }) {
	const art = cardArt(catalog, card);
	return (
		<Box position="relative" flexShrink={0}>
			<CardFace card={card} image={art.image} focusY={art.focusY} style={art.style} rarity={art.info?.rarity} size={size} stance={stance} state={destroyed ? "used" : "idle"} keywords={keywords} />
			{destroyed && (
				<Text
					data-destroyed
					position="absolute"
					top="50%"
					left="50%"
					transform="translate(-50%, -50%) rotate(-12deg)"
					px="2"
					py="0.5"
					rounded="sm"
					bg="panel.bg"
					color="stat.atk"
					borderWidth="2px"
					borderColor="stat.atk"
					fontSize="xs"
					fontWeight="800"
					whiteSpace="nowrap"
				>
					Bị phá
				</Text>
			)}
		</Box>
	);
}

function Section({ children }: { children: ReactNode }) {
	return (
		<Stack gap="5" pt="4" fontSize="sm" lineHeight="1.6">
			{children}
		</Stack>
	);
}

function SectionTitle({ children }: { children: ReactNode }) {
	return (
		<Text as="h3" fontSize="md" fontWeight="700" color="cursor.ring">
			{children}
		</Text>
	);
}

function Bullets({ items }: { items: ReactNode[] }) {
	return (
		<List.Root ps="5" gap="1">
			{items.map((item, index) => (
				<List.Item key={index}>{item}</List.Item>
			))}
		</List.Root>
	);
}

function Figure({ caption, children }: { caption: string; children: ReactNode }) {
	return (
		<Stack as="figure" gap="2" align="center" p="4" rounded="lg" bg="blackAlpha.400" borderWidth="1px" borderColor="table.zoneLine">
			{children}
			<Text as="figcaption" fontSize="xs" color="panel.muted" textAlign="center">
				{caption}
			</Text>
		</Stack>
	);
}

/** A labelled box standing for one zone of the table in the layout sketch. */
function Zone({ label, w = "14", h = "10", highlight = false }: { label: string; w?: string; h?: string; highlight?: boolean }) {
	return (
		<Flex
			align="center"
			justify="center"
			w={w}
			h={h}
			rounded="md"
			borderWidth="1px"
			borderStyle={highlight ? "solid" : "dashed"}
			borderColor={highlight ? "cursor.ring" : "table.zoneLine"}
			fontSize="2xs"
			textAlign="center"
			color="panel.fg"
		>
			{label}
		</Flex>
	);
}

function SideSketch({ who }: { who: "claude" | "you" }) {
	const field = (
		<HStack gap="2" justify="center">
			<Zone label="Deck" />
			<Zone label="Ô 1" h="14" highlight />
			<Zone label="Ô 2" h="14" highlight />
			<Zone label="Ô 3" h="14" highlight />
			<Zone label="Mộ" />
		</HStack>
	);
	const strip = (
		<Text fontSize="xs" fontWeight="700" textAlign="center">
			{who === "claude" ? "Đối phương · HP 30 · số lá trên tay" : "Bạn · HP 30 · nút Battle / Kết thúc lượt"}
		</Text>
	);
	if (who === "claude") {
		return (
			<Stack gap="2">
				{strip}
				{field}
			</Stack>
		);
	}
	return (
		<Stack gap="2">
			{field}
			<HStack gap="1" justify="center">
				{[1, 2, 3, 4, 5].map((n) => (
					<Zone key={n} label="Tay" w="9" h="12" />
				))}
			</HStack>
			{strip}
		</Stack>
	);
}

function BasicsSection({ catalog }: CatalogProps) {
	return (
		<Section>
			<Stack gap="2">
				<SectionTitle>Mục tiêu</SectionTitle>
				<Text>
					Bạn đấu 1 chọi 1 với đối phương. Thắng khi <b>HP của đối phương về 0</b> (hoặc thấp hơn), hoặc khi đối phương phải rút bài mà deck đã hết
					(<i>deck-out</i>).
				</Text>
				<Text>
					Mỗi bên có thể <b>đầu hàng</b> bất cứ lúc nào sau khi đã chọn đi trước / đi sau, kể cả trong lượt của đối thủ: ván kết thúc ngay và bên kia thắng. Claude cũng có thể đầu hàng khi chắc chắn thua.
				</Text>
			</Stack>
			<Stack gap="2">
				<SectionTitle>Thiết lập</SectionTitle>
				<Bullets
					items={[
						<>
							Mỗi người bắt đầu với <b>30 HP</b> và deck <b>20-30 lá</b> (mỗi người tự chọn cỡ) đã xáo. Một số hiệu ứng hồi HP, nhưng HP không bao giờ vượt quá 30. Khi đối thủ có <b>Trái Đắng</b> trên sân, mỗi lần bạn hồi HP thành mất HP: bạn mất đúng số HP lẽ ra hồi được (đầy HP thì không có gì xảy ra). Khi đối thủ có <b>Phòng Ác Mộng</b> trên sân, mỗi lần bạn nhận sát thương từ hiệu ứng, bạn nhận thêm 1 (sát thương chiến đấu và máu trả thì không tính).
						</>,
						<>
							Mỗi lá tối đa <b>3 bản</b> trong một deck (các bản in cộng chung). Danh sách giới hạn có thể hạ một lá xuống <b>2</b>, <b>1</b> bản, hoặc <b>cấm</b> hẳn.
						</>,
						<>
							Deck của bạn (<b>Bộ deck</b>) chỉ dùng <b>lá bạn đang có</b>: mỗi bản in không quá số bản trong bộ sưu tập. Claude luôn dùng các deck có sẵn.
						</>,
						<>
							Đầu ván xào deck rồi tung đồng xu; người thắng chọn <b>đi trước</b> hoặc <b>đi sau</b>, rồi mỗi người rút <b>4 lá</b>.
						</>,
						<>
							Sau khi rút bài đầu trận, trước lượt 1, cả hai người chơi cùng lúc chọn <b>Giữ bài</b> hoặc <b>Đổi bài</b> (một lần, miễn phí). Đổi bài là đưa cả tay về deck, xáo deck rồi rút lại đúng số lá đó. Bạn không thấy lựa chọn của đối phương cho đến khi cả hai đã trả lời; khi đó đổi bài được xử lý người đi trước trước, và đối phương chỉ biết bạn đã đổi chứ không thấy lá nào. Quá 45 giây không chọn thì tự Giữ bài. Lượt 1 bắt đầu khi cả hai đã chọn.
						</>,
						<>
							Field có <b>3 ô</b> cố định; tay giữ tối đa <b>5 lá</b> lúc kết thúc lượt.
						</>,
					]}
				/>
			</Stack>
			<Grid templateColumns={{ base: "1fr", md: "1.6fr 1fr" }} gap="4">
				<Figure caption="Bàn đấu: đối phương ở trên, bạn ở dưới, thanh phase ở giữa. Panel bên phải hiện chi tiết lá, suy nghĩ của đối phương và chat.">
					<Stack gap="3" w="full" p="3" rounded="md" bgImage="radial-gradient(ellipse at center, {colors.table.felt} 0%, {colors.table.feltEdge} 100%)">
						<SideSketch who="claude" />
						<PhaseBar phase="main1" over={false} />
						<SideSketch who="you" />
					</Stack>
				</Figure>
				<Figure caption="Mỗi lá có tên, ATK (sức tấn công, đỏ) và DEF (sức phòng thủ, xanh), từ 0 đến 99.">
					<ExampleCard card={EXAMPLE_CARDS.eliteSwordsman} catalog={catalog} size="hand" />
					<HStack gap="2" flexWrap="wrap" justify="center">
						<Badge bg="stat.atk" color="cursor.ink">
							ATK 6
						</Badge>
						<Badge bg="stat.def" color="cursor.ink">
							DEF 4
						</Badge>
					</HStack>
				</Figure>
			</Grid>
		</Section>
	);
}

const PHASE_ROWS: { phase: string; what: ReactNode; you: ReactNode }[] = [
	{
		phase: "Draw",
		what: (
			<>
				Tự rút 1 lá. Deck rỗng khi phải rút thì <b>thua ngay</b> (mọi lần rút, cả rút từ hiệu ứng). Người đi trước không rút ở lượt 1.
			</>
		),
		you: "Không cần làm gì",
	},
	{
		phase: "Main 1",
		what: "Chuẩn bị trước khi đánh",
		you: (
			<>
				Summon, đổi thế, dùng Lá Phép, vào Battle (<Kbd size="sm">B</Kbd>), kết thúc lượt (<Kbd size="sm">T</Kbd>). Lượt 1 của cả ván không có Battle.
			</>
		),
	},
	{
		phase: "Battle",
		what: "Tấn công",
		you: (
			<>
				Cho quái tấn công, kết thúc Battle (<Kbd size="sm">E</Kbd>) để sang Main 2, hoặc kết thúc lượt
			</>
		),
	},
	{ phase: "Main 2", what: "Chơi bài sau khi đánh", you: "Summon, đổi thế (nếu chưa dùng ở Main 1), dùng Lá Phép, kết thúc lượt" },
	{
		phase: "End",
		what: (
			<>
				Tay hơn <b>5 lá</b> thì phải bỏ bớt cho còn 5; lá bỏ vào mộ
			</>
		),
		you: "Chọn lá để bỏ (chỉ khi tay quá 5). Xong thì tới lượt đối phương.",
	},
];

function TurnSection() {
	return (
		<Section>
			<Figure caption="Thanh phase trên bàn đấu: phase đang chạy sáng màu vàng.">
				<PhaseBar phase="battle" over={false} />
			</Figure>
			<Text>
				Mỗi lượt đi qua 5 phase theo thứ tự rồi chuyển cho đối phương. Bạn chỉ chơi được hành động đang hợp lệ: lá và nút chơi được sẽ
				sáng lên.
			</Text>
			<Table.Root size="sm" variant="outline" bg="transparent">
				<Table.Header>
					<Table.Row bg="blackAlpha.400">
						<Table.ColumnHeader color="panel.fg">Phase</Table.ColumnHeader>
						<Table.ColumnHeader color="panel.fg">Diễn biến</Table.ColumnHeader>
						<Table.ColumnHeader color="panel.fg">Bạn làm được</Table.ColumnHeader>
					</Table.Row>
				</Table.Header>
				<Table.Body>
					{PHASE_ROWS.map((row) => (
						<Table.Row key={row.phase} bg="transparent">
							<Table.Cell fontWeight="700" whiteSpace="nowrap" color="panel.fg">
								{row.phase}
							</Table.Cell>
							<Table.Cell color="panel.fg">{row.what}</Table.Cell>
							<Table.Cell color="panel.fg">{row.you}</Table.Cell>
						</Table.Row>
					))}
				</Table.Body>
			</Table.Root>
		</Section>
	);
}

function SummonSection({ catalog, keywords }: CatalogProps & { keywords?: Keyword[] }) {
	return (
		<Section>
			<Grid templateColumns={{ base: "1fr", md: "1fr 1fr" }} gap="4">
				<Figure caption="Thế Tấn công (đứng): được tấn công, khi bị đánh thì so bằng ATK.">
					<ExampleCard card={EXAMPLE_CARDS.squire} catalog={catalog} size="hand" />
				</Figure>
				<Figure caption="Thế Phòng thủ (nằm ngang): không tấn công, khi bị đánh thì so bằng DEF.">
					<Flex h="128px" align="center">
						<ExampleCard card={EXAMPLE_CARDS.shieldBearer} catalog={catalog} size="hand" stance="defense" />
					</Flex>
				</Figure>
			</Grid>
			<Stack gap="2">
				<SectionTitle>Summon</SectionTitle>
				<Bullets
					items={[
						<>
							Tối đa <b>1 lần mỗi lượt</b> (tính chung Main 1 và Main 2).
						</>,
						"Chọn một lá trên tay, chọn một ô trống trên field (hoặc một ô vừa trống sau khi hiến tế), rồi chọn thế Tấn công hoặc Phòng thủ. Còn đúng 1 ô thì đi thẳng tới bước chọn thế.",
						"Field đủ 3 quái thì không summon được nữa, trừ lá có Hiến tế (hiến tế xong thì có ô trống).",
						<>
							Quái vừa summon ở thế Tấn công <b>đánh được ngay</b> trong lượt đó.
						</>,
					]}
				/>
			</Stack>
			<Figure caption="Quái bị phá để lại ô trống; các quái khác giữ nguyên ô, không bị dồn.">
				<HStack gap="3" align="center" justify="center" flexWrap="wrap">
					<ExampleCard card={EXAMPLE_CARDS.eliteSwordsman} catalog={catalog} />
					<Flex w="80px" h="112px" align="center" justify="center" rounded="md" borderWidth="2px" borderStyle="dashed" borderColor="cursor.ring" fontSize="xs" color="cursor.ring" fontWeight="700">
						Ô trống
					</Flex>
					<Flex h="112px" align="center">
						<ExampleCard card={EXAMPLE_CARDS.slime} catalog={catalog} stance="defense" />
					</Flex>
				</HStack>
			</Figure>
			<Stack gap="3">
				<SectionTitle>Chi phí summon</SectionTitle>
				<Text>
					Một số lá có giá (Hiện diện, Hiến tế, Trả máu), ghi ở dòng chữ trong khung chi tiết của lá. Phải trả đủ giá thì mới summon được; lá không có giá thì summon như bình thường. Vẫn chỉ summon <b>1 lần mỗi lượt</b>.
				</Text>
				<Grid templateColumns={{ base: "1fr", md: "1fr 1fr" }} gap="4">
					<Figure caption='Hiện diện ("Goblin Queen"): chỉ summon được khi trên field của bạn đã có quái tên Goblin Queen.'>
						<Box data-testid="presence-example">
							<ExampleCard card={EXAMPLE_CARDS.presenceKing} catalog={catalog} size="detail" keywords={keywords} />
						</Box>
					</Figure>
					<Figure caption="Hiến tế 2: bỏ 2 quái của bạn khỏi field để summon lá này.">
						<Box data-testid="sacrifice-example">
							<ExampleCard card={EXAMPLE_CARDS.sacrificeDragon} catalog={catalog} size="detail" keywords={keywords} />
						</Box>
					</Figure>
					<Figure caption="Trả máu 5: trả 5 HP để summon lá này.">
						<Box data-testid="blood-example">
							<ExampleCard card={EXAMPLE_CARDS.bloodQueen} catalog={catalog} size="detail" keywords={keywords} />
						</Box>
					</Figure>
				</Grid>
				<Bullets
					items={[
						<>
							<b>Hiện diện (&quot;XXX&quot;)</b>, <b>Hiện diện (tên có &quot;XXX&quot;)</b> hoặc <b>Hiện diện (Phe X)</b>: chỉ summon được khi trên field của bạn (không phải field đối phương) có quái, ở stance nào cũng được, mang đúng tên XXX, có tên chứa XXX, hoặc thuộc Phe X (token không thuộc Phe nào). Quái đó không bị tiêu hao. Khi lá có cả Hiến tế, phải còn ít nhất một quái khớp điều kiện không bị hiến tế.
						</>,
						<>
							<b>Hiến tế</b>: chọn đúng số quái của bạn trên field, kể cả token. <b>Hiến tế (1 &quot;XXX&quot;)</b> chỉ nhận quái đúng tên XXX; <b>Hiến tế (1 tên có &quot;XXX&quot;)</b> chỉ nhận quái có tên chứa XXX; <b>Hiến tế (1 Phe X)</b> chỉ nhận quái thuộc Phe X (token không tính). Lá mới được vào cả ô vừa được giải phóng. Quái bị hiến tế vào mộ của người sở hữu nó và chỉ kích hoạt <b>Xuống mộ</b>, không kích hoạt <b>Bị phá</b>. Một lá Môi trường có thể làm một quái tính là 2 vật hiến tế: dưới <b>Dragon Sanctuary</b> của bạn, mỗi Dragon Egg của bạn tính là 2 (một Egg trả đủ Hiến tế 2; trả Hiến tế 1 thì phần thừa mất). Chỉ chọn được bộ vừa đủ: bỏ bất kỳ quái nào ra là thiếu.
						</>,
						<>
							<b>Hiến tế (N; quái X tính 2)</b>: chính lá này cho quái khớp X của bạn (không tính token) tính là 2 vật hiến tế, chỉ khi trả giá của lá này. <b>Lac Long Quan</b>: Hiến tế (2; quái Phe Lạc Hồng tính 2), nên một quái Phe Lạc Hồng trả đủ một mình, hoặc hai quái bất kỳ. Nếu Môi trường cũng làm quái đó tính 2, lấy số lớn hơn (không nhân lên). Vẫn chỉ chọn được bộ vừa đủ: một quái Phe Lạc Hồng cùng một quái khác là thừa, không chọn được.
						</>,
						<>
							<b>Hiến tế (1 &quot;A&quot; + 1 &quot;B&quot;)</b>: phải hiến tế mỗi yêu cầu một quái khác nhau khớp đúng yêu cầu đó (Knight Commander: 1 Elite Swordsman và 1 Dark Knight). Ở loại giá này, quái tính 2 vật hiến tế vẫn chỉ trả được một yêu cầu.
						</>,
						<>
							<b>Chỉ Triệu hồi thường</b>: lá này không bao giờ được Triệu hồi ĐB (hiệu ứng nào gọi nó lên cũng không được); chỉ lên field bằng lượt summon từ tay, trả đủ giá. Ngoại lệ: lá ghi thêm &quot;hoặc Triệu hồi ĐB bằng lá Lời thề&quot; (Knight Commander) còn được Triệu hồi ĐB bằng hiệu ứng của một lá nhóm Lời thề (Oath of Two Blades), và chỉ bằng lá đó.
						</>,
						<>
							<b>Trả máu</b>: HP phải lớn hơn số máu phải trả, nên trả máu không bao giờ kết thúc ván. Máu trả không phải sát thương.
						</>,
						"Không có quái khớp điều kiện để Hiện diện, không đủ quái để hiến tế, hoặc HP không lớn hơn số máu phải trả, thì lá đó không summon được.",
					]}
				/>
			</Stack>
			<Stack gap="3" data-testid="factions">
				<SectionTitle>Phe</SectionTitle>
				<Bullets
					items={[
						<>
							Mỗi lá thuộc tối đa một <b>Phe</b>: <b>Rồng</b>, <b>Goblin</b>, <b>Rừng</b> hoặc <b>Hiệp sĩ</b>. Một lá có thể không thuộc Phe nào, khi đó nó không có dòng Phe. Token (như Baby Slime) không thuộc Phe nào.
						</>,
						<>
							&quot;<b>Phe X</b>&quot; trong giá hoặc hiệu ứng nghĩa là một lá thuộc Phe X, ví dụ <b>Hiến tế (1 Phe Goblin)</b> của Goblin Queen hay &quot;+1 ATK cho mỗi quái Phe Goblin khác&quot; của Goblin King. Điều kiện của Hiện diện, Hiến tế và hiệu ứng có thể là một tên, một phần của tên, hoặc một Phe.
						</>,
						"Phe hiện ở dòng Phe: trong khung chi tiết của mọi lá (Tra cứu bài, Bộ deck, cửa hàng, trận đấu), và là bộ lọc Phe ở Tra cứu bài và Bộ deck. Phe không in ở mặt lá.",
					]}
				/>
			</Stack>
			<Stack gap="2">
				<SectionTitle>Đổi thế</SectionTitle>
				<Bullets
					items={[
						<>
							Mỗi quái đổi thế <b>1 lần mỗi lượt</b>, trong Main 1 hoặc Main 2.
						</>,
						"Không đổi được quái vừa summon, quái đã đổi thế, hay quái đã tấn công trong lượt này.",
						"Quái bị tấn công mà sống sót vẫn đổi thế bình thường ở lượt của người sở hữu nó.",
					]}
				/>
			</Stack>
		</Section>
	);
}

const LOSER_TEXT: Record<BattleExample["loser"], { text: string; color: string }> = {
	you: { text: "Bạn mất HP", color: "stat.atk" },
	claude: { text: "Đối phương mất HP", color: "cursor.ring" },
	none: { text: "Không ai mất HP", color: "panel.muted" },
};

function BattleRow({ example, catalog }: CatalogProps & { example: BattleExample }) {
	const loser = LOSER_TEXT[example.loser];
	return (
		<Grid
			as="li"
			data-example={example.key}
			templateColumns={{ base: "1fr", md: "auto 1fr" }}
			gap="4"
			alignItems="center"
			p="3"
			rounded="lg"
			bg="blackAlpha.400"
			borderWidth="1px"
			borderColor="table.zoneLine"
		>
			<HStack gap="2" align="center" justify="center" minW="64">
				<Stack gap="1" align="center">
					<Text fontSize="2xs" color="panel.muted">
						Bạn · Tấn công
					</Text>
					<ExampleCard card={example.attacker} catalog={catalog} destroyed={example.destroyed.includes("attacker")} />
				</Stack>
				<Text aria-hidden fontSize="2xl" color="replay.arrow" fontWeight="800">
					→
				</Text>
				<Stack gap="1" align="center">
					<Text fontSize="2xs" color="panel.muted">
						{example.defender ? `Đối phương · ${example.defender.stance === "attack" ? "Tấn công" : "Phòng thủ"}` : "Đối phương"}
					</Text>
					{example.defender ? (
						<Flex h="112px" align="center">
							<ExampleCard card={example.defender.card} catalog={catalog} stance={example.defender.stance} destroyed={example.destroyed.includes("defender")} />
						</Flex>
					) : (
						<Flex w="80px" h="112px" align="center" justify="center" rounded="md" borderWidth="2px" borderStyle="dashed" borderColor="table.zoneLine" fontSize="xs" color="panel.muted" textAlign="center">
							Field trống
						</Flex>
					)}
				</Stack>
			</HStack>
			<Stack gap="1">
				<Text fontWeight="700">{example.title}</Text>
				<Text fontFamily="mono" fontSize="sm" color="panel.fg">
					{example.math}
				</Text>
				<Text>{example.result}</Text>
				<Text fontSize="xs" fontWeight="700" color={loser.color}>
					{loser.text}
				</Text>
			</Stack>
		</Grid>
	);
}

function BattleSection({ catalog }: CatalogProps) {
	return (
		<Section>
			<Stack gap="2">
				<SectionTitle>Ai được tấn công</SectionTitle>
				<Bullets
					items={[
						"Quái trên field, đang thế Tấn công, chưa tấn công trong lượt. Mỗi quái đánh tối đa 1 lần mỗi lượt.",
						"Field đối phương còn quái thì phải chọn 1 quái làm mục tiêu (trừ quái Bay). Field trống thì đánh thẳng vào HP.",
						"Khi field đối phương còn quái có Khiêu khích, bạn chỉ được chọn quái có Khiêu khích làm mục tiêu tấn công (có nhiều con thì chọn con nào cũng được); thế Tấn công hay Phòng thủ đều tính. Đánh thẳng vào HP không đổi.",
						"Quái có Bay có thêm một lựa chọn: khi field đối phương còn quái nhưng không có quái Khiêu khích, nó được đánh thẳng vào HP (trừ HP bằng ATK), bỏ qua các quái đó. Còn quái Khiêu khích thì quái Bay cũng chỉ được chọn quái Khiêu khích.",
						"Quái bị trói (nhãn Bị trói trên ô) không tấn công được đến hết lượt tới của chủ nó: không đánh quái, không đánh thẳng, kể cả đòn đánh thêm hay đòn thẳng nhờ Bay. Nó vẫn đổi thế và kích hoạt hiệu ứng được. Rời sân thì hết trói; được Bất tử cứu thì vẫn bị trói. Khi lá Phép Liên tục của đối phương khoá tấn công (Forest Labyrinth), mọi quái của bạn đều bị trói cho đến khi lá đó rời sân.",
						"Quái có Bất tử (N) còn lượt (có khiên trên ô) thì khi bị phá trong battle, dù tấn công hay bị tấn công, nó ở lại trên field; sát thương vào HP vẫn tính (trừ khi quái bị đánh đang Phòng thủ: thắng quái Phòng thủ không gây sát thương HP), và quái đánh nó không được Tiêu diệt. Mỗi lượt cứu được N lần; hết lượt thì khiên biến mất và battle tiếp theo phá được nó. Lượt cứu hồi lại ở đầu mỗi lượt (của cả hai bên). Bất tử không cản Tự huỷ, Hiến tế hay hiệu ứng phá.",
						"Quái có Thu hồi sau khi đánh xong (đánh thẳng, hoặc battle đã tính sát thương) mà vẫn còn trên field thì trở về một vị trí ngẫu nhiên trên tay người sở hữu: không tính là bị phá, mất ATK cộng thêm và counter, lá về tay tính vào giới hạn 5 lá. Hoà cả hai cùng bị phá, hoặc thua bị phá, thì không về. Mục tiêu tự huỷ vì bị nhắm đến thì không có battle, nên cũng không về. Thu hồi nói chung: quái rời field về tay người sở hữu (vị trí ngẫu nhiên) hoặc, khi lá ghi \"về deck\", vào deck của người sở hữu (deck được xáo); token bị Thu hồi thì biến mất. Không phải bị phá: Bất tử, Arcane Ward hay Màn Chắn Thiêng không cản, và không chạy Bị phá, Xuống mộ.",
						"Mực nước: một con số 0-5 chung cho cả hai người chơi, hiện công khai trên bàn (nhãn Mực nước N/5) và bắt đầu từ 0; hiệu ứng nâng hoặc hạ nó. Mỗi lần Mực nước thật sự dâng (đã ở mức 5 thì không đổi, không có sự kiện), ngay sau đó mọi quái trên field của cả hai bên có DEF thấp hơn Mực nước mới bị Thu hồi về tay chủ nó. DEF ở đây là DEF mà battle dùng (DEF trên lá cộng phần thưởng, hiệu ứng có hạn và DEF Trên sân như của Sơn Tinh), thế Tấn công hay Phòng thủ đều tính. Bên đang đến lượt xét trước, theo thứ tự ô; token bị Thu hồi thì biến mất. Lá ghi không bị Mực nước Thu hồi (Thủy Tinh) thì ở lại. Dâng 2 mức chỉ xét một lần, ở mức cuối. Hạ Mực nước không đưa quái đi đâu cả. Nước rút: cuối lượt nào không có hiệu ứng nâng Mực nước (kể cả nâng khi đã ở mức 5), Mực nước tự hạ 1; nước rút cũng không đưa quái đi đâu. Vì vậy một Thủy Tinh chỉ giữ được mức nước, muốn lên 4-5 phải nâng thêm.",
						"Khắc nhập (Cây Tre Trăm Đốt): gộp 2 quái của bạn thành 1 trong ô của quái thứ nhất; ô của quái thứ hai trống đi. Quái thứ nhất giữ lá, hiệu ứng, từ khoá, thế bài, counter, phần thưởng, Bất tử, trang bị và trạng thái đã đánh của nó; lá thứ hai nằm dưới làm nguyên liệu: nó cộng ATK và DEF in trên lá vào quái (tối đa 99), còn hiệu ứng và từ khoá của nó tắt khi là nguyên liệu (Khiêu khích, Bay, miễn phá... chỉ lấy từ lá trên). Ô gộp hiện nhãn Khắc nhập, một cạnh lá nguyên liệu thò ra sau lá trên, và panel chi tiết ghi Nguyên liệu kèm ATK/DEF in trên lá. Lá nguyên liệu rời ô mà không bị phá: trang bị của nó xuống mộ, counter, phần thưởng và hiệu ứng có hạn của nó mất, không có Bị phá hay Xuống mộ. Quái đã gộp không thể làm lá trên hay nguyên liệu của một lần khắc nhập khác (một ô tối đa 2 lá). Quái gộp tính là 1 quái: 1 lần Hiến tế, 1 đòn tấn công. Khi nó rời sân thì cả hai lá đi cùng nhau: bị phá thì cả hai xuống mộ, lá trên chạy Bị phá, mỗi lá chạy Xuống mộ của riêng mình (lá trên trước); Hiến tế thì cả hai xuống mộ, mỗi lá chạy Xuống mộ; Thu hồi về tay hay về deck thì cả hai cùng về (về deck thì xào cùng lúc). Nguyên liệu là token thì biến mất, là lá được tạo ra thì biến mất như mọi lá được tạo ra.",
						"Quái của đối thủ điều khiển (Trọng Thủy): có lá chỉ Triệu hồi thường lên sân đối thủ (vào một ô trống của họ, dùng lượt summon của bạn; sân họ đầy thì không summon được). Lá nằm trên sân họ và họ điều khiển: họ tấn công, đổi thế, Hiến tế bằng nó như quái của họ, và aura hay trang bị của sân họ áp dụng cho nó. Lá vẫn thuộc về chủ sở hữu, nên khi nó rời sân bằng bất cứ cách nào (bị phá trong trận hay bởi hiệu ứng, Hiến tế, Thu hồi, về tay hay về deck, làm nguyên liệu Khắc nhập) nó về mộ, tay hay deck của chủ (về deck thì xào) và chủ rút 1 lá; deck trống thì không rút và không thua; Bất tử cứu lại thì không tính là rời sân. Bộ sưu tập và deck không bao giờ thay đổi. Đầu lượt của chủ, lá lấy ngẫu nhiên 1 lá trên tay người điều khiển về tay chủ; lá bị lấy được cả hai bên nhìn thấy. Quái này có nhãn Của đối thủ (hoặc Của bạn) trên ô và không thể Khắc nhập.",
						"Triệu hồi lên sân đối thủ bằng quái của họ (Thuồng Luồng, Khổng Lồ Dung Nham): có lá Triệu hồi ĐB được từ tay lên sân đối thủ, trong Main của bạn, bằng cách hiến tế đúng số quái của đối thủ ghi trên lá (quái nào cũng được, kể cả Bất tử hay token; mỗi quái tính 1). Bạn chọn quái bị hiến tế, ô (một ô trống của họ sau khi hiến tế) và thế. Không dùng lượt summon của bạn (vẫn Triệu hồi thường được) và không mở Bẫy phản hồi Triệu hồi. Quái bị hiến tế về mộ của chủ (không tính là bị phá, Xuống mộ vẫn kích hoạt; token biến mất). Lá này thành quái của đối thủ điều khiển như mục trên. Lá ghi \"Chỉ Triệu hồi ĐB\" thì không bao giờ Triệu hồi thường được.",
						"Cự Thú (Thuồng Luồng): mỗi sân chỉ có 1 quái Cự Thú; sân đã có quái Cự Thú (kể cả quái của đối thủ đứng trên sân đó) thì không đưa thêm Cự Thú lên được. Khi Triệu hồi lên sân đối thủ, nếu bạn hiến tế đúng con Cự Thú của họ thì lá của bạn vào được. Khi sân đối thủ có quái Cự Thú, Thuồng Luồng trên tay bạn được Triệu hồi ĐB lên sân bạn, không tốn gì, không dùng lượt summon và không mở Bẫy phản hồi Triệu hồi. Đầu lượt của người điều khiển (Khổng Lồ Dung Nham): hiệu ứng chạy ở đầu lượt của người đang có quái trên sân mình, không phải chủ sở hữu lá.",
						"Quái bị phá vào mộ của người sở hữu nó (trừ token như Baby Slime và Rubble: chúng biến mất).",
						"Một số hiệu ứng cộng thêm ATK cho quái. ATK dùng trong trận đánh là ATK trên lá cộng phần thưởng, tối đa 99. Phần thưởng gắn với quái đó và mất khi quái rời field.",
						"DEF cũng có thể thay đổi: DEF dùng khi quái đang Phòng thủ là DEF trên lá cộng phần thưởng, tối đa 99. Phần thưởng ATK hoặc DEF có thể kéo dài \"lượt này\" hoặc \"đến hết lượt đối thủ\"; hạn ghi trong chi tiết lá và phần thưởng tự mất khi hết hạn. Mọi phần thưởng, có hạn hay không, đều mất khi quái rời field. Một hiệu ứng cũng có thể chuyển quái của bạn sang thế Phòng thủ; việc đó không tính là lần đổi thế của lượt.",
					]}
				/>
			</Stack>
			<Box p="3" rounded="lg" borderWidth="1px" borderColor="cursor.ring" bg="blackAlpha.400">
				<Text fontWeight="700">Cách tính</Text>
				<Text fontFamily="mono" fontSize="sm">
					chênh lệch = ATK quái tấn công − (DEF nếu mục tiêu đang Phòng thủ, ngược lại ATK)
				</Text>
				<Text fontSize="sm" color="panel.muted">
					Dương: quái bị đánh bị phá; nếu nó đang Tấn công thì chủ của nó mất HP bằng chênh lệch, còn nếu nó đang Phòng thủ thì chủ của nó không mất HP. Âm: bên tấn công mất HP (DEF − ATK khi đánh quái Phòng thủ). Quái đang Phòng thủ không bao giờ phá được quái tấn công.
				</Text>
			</Box>
			<Stack as="ol" gap="3" listStyleType="none" aria-label="Ví dụ battle">
				{BATTLE_EXAMPLES.map((example) => (
					<BattleRow key={example.key} example={example} catalog={catalog} />
				))}
			</Stack>
		</Section>
	);
}

function EffectsSection({ catalog, keywords }: CatalogProps & { keywords?: Keyword[] }) {
	const scout = EXAMPLE_CARDS.goblinScout;
	const art = cardArt(catalog, scout);
	const slime = EXAMPLE_CARDS.slimeEffect;
	const slimeArt = cardArt(catalog, slime);
	return (
		<Section>
			<Grid templateColumns={{ base: "1fr", md: "auto 1fr" }} gap="5" alignItems="start">
				<Figure caption="Chữ hiệu ứng chỉ hiện ở khung chi tiết, khi con trỏ nằm trên lá.">
					<Box w="48">
						<CardFace card={scout} image={art.image} focusY={art.focusY} style={art.style} rarity={art.info?.rarity} size="detail" keywords={keywords} />
					</Box>
				</Figure>
				<Stack gap="3">
					<SectionTitle>Hiệu ứng tự động</SectionTitle>
					<Text>
						Một số lá có hiệu ứng. Một lá có thể có nhiều hiệu ứng; mỗi hiệu ứng mở đầu bằng <b>từ khoá</b> của nó, cho biết khi nào nó kích hoạt (xem thẻ Từ khoá). Goblin Scout là hiệu ứng
						tự động: <b>Xuống mộ</b>, rút 1 lá (nó rút cả khi bị phá lẫn khi bị bỏ từ tay ở phase End). Slime hỏi người sở hữu chọn: <b>Bị phá</b>, có thể <b>Triệu hồi ĐB</b> 1 Baby Slime (ATK 1 / DEF 1).
					</Text>
					<Bullets
						items={[
							"Triệu hồi ĐB (Triệu hồi đặc biệt): hiệu ứng đưa quái lên field, chỉ khi còn ô trống; không dùng lượt summon, không trả giá, tấn công được ngay nhưng không đổi thế được trong lượt đó. Không ghi thế thì người sở hữu chọn. Hiệu ứng nào đưa quái lên cũng hỏi chọn ô trước (còn đúng 1 ô thì bỏ qua), rồi chọn thế (lá ghi sẵn thế thì bỏ qua); hai bước này công khai và không có Bỏ qua.",
							"Triệu hồi thường: đưa quái từ tay lên field bằng lượt summon của lượt và trả giá của nó (Hiến tế, Trả máu, Hiện diện). Triệu hồi ĐB, token xuất hiện hay quái do hiệu ứng đưa lên đều không phải Triệu hồi thường.",
							"Rút bài từ hiệu ứng không bị giới hạn 5 lá; phần dư phải bỏ ở phase End.",
							"Deck hết mà hiệu ứng bắt rút thì người rút thua ngay (deck-out), như ở phase Draw; rút 2 mà deck còn 1 thì rút lá đó rồi thua.",
							"Hiệu ứng kích hoạt ở phase End: lượt chỉ chuyển sau khi mọi lựa chọn đang mở đã được trả lời.",
						]}
					/>
				</Stack>
			</Grid>
			<Grid templateColumns={{ base: "1fr", md: "auto 1fr" }} gap="5" alignItems="start" data-testid="slime-effect">
				<Figure caption="Slime: hiệu ứng hỏi người sở hữu chọn.">
					<Box w="48">
						<CardFace card={slime} image={slimeArt.image} focusY={slimeArt.focusY} style={slimeArt.style} rarity={slimeArt.info?.rarity} size="detail" keywords={keywords} />
					</Box>
				</Figure>
				<Stack gap="3">
					<SectionTitle>Hiệu ứng cần chọn</SectionTitle>
					<Bullets
						items={[
							"Lựa chọn đến sau khi đòn đánh xong. Khi Slime bị phá, người sở hữu chọn Triệu hồi Baby Slime hoặc Bỏ qua, rồi chọn ô và thế cho nó.",
							"Trong lúc ai đó đang chọn, không ai khác làm được gì, kể cả người đang có lượt.",
							"Lựa chọn thường công khai: cả hai bên thấy ai đang chọn và đã chọn gì. Claude chọn thì bàn hiện Claude đang quyết định hiệu ứng.",
							"Lựa chọn riêng tư: khi đối thủ chọn nguồn là lá trên tay, bạn chỉ thấy họ đang quyết định, không thấy các lựa chọn. Khi họ chọn xong, bạn thấy nhãn đã chọn.",
							"Bỏ qua là từ chối, không có gì xảy ra. Không còn ô trống thì không có gì để chọn.",
							"Bạn có 45 giây cho mỗi lựa chọn (hộp thoại đếm ngược). Hết giờ thì tự chọn Bỏ qua; lựa chọn không có Bỏ qua thì tự chọn lựa chọn đầu tiên. Claude không bị hẹn giờ kiểu này.",
							"Baby Slime không có hiệu ứng, và khi bị phá thì biến mất (không vào mộ). Baby Slime là token: viền nét đứt và dấu T tròn thay cho viên độ hiếm, không có mã sưu tập.",
							"Dragon Egg bị phá trên field: người sở hữu chọn từng bước. Bước 1 là nguồn: Từ tay, Từ deck (chỉ hiện nguồn đang có) hoặc Bỏ qua; bước 2 là ô; bước 3 là thế Tấn công hoặc Phòng thủ. Bước chọn nguồn là riêng tư và luôn mở khi còn ô trống, kể cả khi không có Dragon Whelp. Lấy từ deck thì deck được xáo lại.",
							'Goblin Queen (Mỗi lượt): chủ động kích hoạt một lần mỗi lượt, người sở hữu chọn từng bước. Bước 1 là quái Phe Goblin trên tay (không phải King, Queen) hoặc Bỏ qua, bước riêng tư; bước 2 là ô; bước 3 là thế. Goblin Queen cần Hiến tế (1 Phe Goblin): hiến tế một quái thuộc Phe Goblin.',
						]}
					/>
				</Stack>
			</Grid>
			<Stack gap="3" data-testid="on-field-effects">
				<SectionTitle>Trên sân</SectionTitle>
				<Bullets
					items={[
						"Hiệu ứng liên tục, chỉ có tác dụng khi quái ở trên field của bạn; không cần kích hoạt và không có sự kiện.",
						"Goblin King: +1 ATK cho mỗi quái Phe Goblin khác trên sân của bạn (token không tính). Một Goblin vào hay rời field thì ATK của King đổi ngay.",
						'Quy ước: hiệu ứng đếm lá thì tính cả chính lá đó, trừ khi ghi "khác" (hoặc "ngoại trừ bản thân").',
						"ATK thực tế = ATK của lá + phần cộng Tiêu diệt + phần cộng Trên sân, tối đa 99; ô +N trên bàn là tổng hai phần cộng.",
					]}
				/>
			</Stack>
			<Stack gap="3" data-testid="counters">
				<SectionTitle>Counter và Cuối lượt</SectionTitle>
				<Bullets
					items={[
						"Counter là dấu đếm gắn trên một quái: Trưởng thành, Thiện hoặc Ác. Mỗi loại tối đa 2; thêm nữa thì không tăng. Hiện thành các viên nhỏ trên lá ở bàn, không che ATK và DEF, và trong chi tiết lá.",
						"Counter mất khi quái rời field.",
						"Cuối lượt: kích hoạt tự động ở đầu phase End của lượt người sở hữu, khi quái còn trên field.",
						"Dragon Whelp (Hiến tế 1): Tiêu diệt thì +1 counter Trưởng thành. Có 2 counter Trưởng thành thì chủ động (Mỗi lượt) hiến tế nó để Triệu hồi ĐB Legendary Dragon từ tay hoặc deck.",
						"Squire: Cuối lượt, nếu lượt này không tấn công thì +1 counter Thiện; Tiêu diệt thì +1 counter Ác. Có 2 counter Thiện hoặc Ác thì chủ động (Mỗi lượt) hiến tế nó để Triệu hồi ĐB Elite Swordsman (Thiện) hoặc Dark Knight (Ác) từ tay hoặc deck.",
					]}
				/>
			</Stack>
			<Stack gap="3" data-testid="elite-knights">
				<SectionTitle>Elite Swordsman, Dark Knight và đánh thêm</SectionTitle>
				<Bullets
					items={[
						"Elite Swordsman (Hiến tế 1): Trên sân, mọi quái khác của bạn, token cũng vậy, được +1 ATK; Bị phá thì Triệu hồi ĐB 1 Squire từ tay, mộ hoặc deck. Lấy từ mộ thì lá bay ra từ mộ của bạn và nhật ký ghi từ mộ.",
						"Dark Knight (Hiến tế 1): Khi tấn công, quái bị tấn công mất 1 ATK và 1 DEF trong trận đó. Mỗi lượt, trả 3 HP để được tấn công thêm 1 lần; chỉ khi HP của bạn lớn hơn 3. Kích hoạt Dark Knight ở Main 2, hoặc khi sau đó nó không thể tấn công (đang Phòng thủ và bạn không đổi thế, hoặc đã bị chặn), là phí mất 3 HP.",
							"Elf Archer: Khi tấn công, quái bị tấn công mất 3 DEF trong trận đó; có ích nhất khi đánh quái đang Phòng thủ.",
							"Dark Elf: Dưới mộ, trả 3 HP (chỉ khi HP của bạn lớn hơn 3) để Triệu hồi ĐB chính lá này từ mộ ở thế Phòng thủ. Còn đúng 1 ô trống thì lên ngay, nhiều ô thì bạn chọn ô. Kích hoạt khi hết ô trống hoặc HP không đủ thì không trả gì nhưng vẫn tính là đã dùng lượt này.",
						"ATK và DEF của quái bị tấn công không bao giờ xuống dưới 0 vì phần trừ này.",
							"Forest Guardian: Mỗi lượt, hiến tế chính nó để hồi 4 HP; chỉ kích hoạt được khi HP của bạn chưa đầy, và bạn có thể bỏ qua. Hồi không vượt HP tối đa (chỉ nhận phần còn thiếu).",
							"Treant: Mỗi lượt, hiến tế 1 quái khác của bạn rồi hồi HP bằng DEF in trên lá đó; chỉ kích hoạt được khi bạn có quái khác và HP chưa đầy. Chọn quái cần hiến tế hoặc bỏ qua. Hiến tế được cả token và quái Bất tử (Bất tử không cản hiến tế); token biến mất, quái thường vào mộ và Xuống mộ của nó chạy trước khi hồi.",
							"Battle Mage: Mỗi lượt, gây 2 sát thương cho đối thủ, luôn trừ thẳng vào HP và có thể kết thúc trận; sau đó nó không thể tấn công nữa trong lượt đó (kể cả đòn đánh thêm). Chỉ dùng được khi nó chưa tấn công lượt đó, ở thế Tấn công hay Phòng thủ, kể cả lượt đầu.",
							"Wolf Pup: Bị phá, bạn có thể Triệu hồi ĐB 1 Wolf Pup khác từ deck (chọn ô và thế, hoặc Bỏ qua). Bước chọn là riêng tư và luôn mở khi còn ô trống, kể cả khi deck không còn Wolf Pup, nên đối thủ không biết deck của bạn có hay không. Lấy từ deck thì deck được xáo lại. Bị hiến tế hay bị bỏ từ tay thì không kích hoạt.",
							"Stone Golem: Bị phá, Triệu hồi ĐB 2 token \"Rubble\" (ATK 0 / DEF 2) ở thế Phòng thủ; bạn chọn ô cho từng token (ô của Golem tính là trống, còn 1 ô thì lên ngay). Bắt buộc, không có Bỏ qua; còn 1 ô thì chỉ ra 1 token, hết ô thì không có gì. Rubble biến mất khi bị phá, như Baby Slime.",
							"Dragon Matriarch (Rồng Mẹ, Hiến tế 1): Mỗi lượt, Triệu hồi ĐB 1 Dragon Egg từ tay hoặc deck ở thế Phòng thủ (chọn nguồn và ô, hoặc Bỏ qua). Bước chọn là riêng tư và luôn mở khi còn ô trống, kể cả khi không có Egg, nên đối thủ không biết tay và deck của bạn. Chỉ kích hoạt được khi còn ô trống. Lấy từ deck thì deck được xáo lại.",
							"Fire Dragonkin (Hoả Long Nhân): Tiêu diệt, gây 2 sát thương cho đối thủ, trừ thẳng vào HP. Không chạy khi đòn đánh đã kết thúc trận.",
							"Goblin Elder (Goblin Già Làng): Mỗi lượt, hiến tế 1 quái Phe Goblin khác của bạn rồi rút 1 lá; chỉ kích hoạt được khi bạn có quái Phe Goblin khác (token không tính). Chọn quái hoặc bỏ qua. Xuống mộ của quái bị hiến tế chạy trước khi rút.",
							"Forest Cleric (Tu Sĩ Rừng): Mỗi lượt, hồi 2 HP, không có lựa chọn; chỉ kích hoạt được khi HP của bạn chưa đầy.",
							"Thornbush (Bụi Gai): Bị phá, đối thủ mất 2 HP. Bị hiến tế hay bị bỏ từ tay thì không kích hoạt, và đòn đánh kết thúc trận thì cũng không.",
							"Sylvan Sovereign (Thần Rừng, Hiến tế 2): Khi hồi máu, đối thủ mất số HP bằng số HP bạn vừa hồi, trừ thẳng. Chỉ tính khi HP của bạn thật sự tăng (hồi khi đã đầy thì không). Hai Sovereign trên sân thì cộng lại; hiệu ứng có thể kết thúc trận.",
							"Goblin Village (Làng Goblin, Môi trường Phe Goblin): Mỗi lượt, chọn 1: Triệu hồi ĐB 1 quái Phe Goblin (trừ King, Queen) từ tay; hoặc hiến tế 1 quái Phe Goblin của bạn, phá 1 lá Phép/Bẫy của đối thủ. Nhánh Triệu hồi như Goblin Queen (bước chọn riêng tư, luôn mở khi còn ô trống). Nhánh phá chọn quái cần hiến tế rồi lá cần phá; quái chỉ bị hiến tế khi bạn chọn xong lá bị phá, bỏ qua trước đó thì không mất gì.",
							"Forest Rain (Mưa Rừng): lá Phép Dùng ngay, hồi 4 HP; chỉ dùng được khi HP của bạn chưa đầy.",
							"Binding Roots (Rễ Quấn): lá Phép Dùng ngay Phe Rừng, chọn 1 quái của đối thủ (token và quái Phòng thủ cũng được): nó bị trói, không tấn công được trong lượt tới của đối thủ. Chỉ dùng được khi đối thủ có quái chưa bị trói. Quyết định công khai, không có bỏ qua.",
							"Forest Labyrinth (Mê Cung Rừng Rậm): lá Phép Liên tục Phe Rừng, tồn tại 3 lượt của bạn; khi lá còn trên sân, quái của đối thủ không tấn công được; mỗi End phase của bạn mất 3 HP (không đủ thì lá bị phá). Mỗi deck tối đa 1 bản.",
							"Barren Waste (Đồng Hoang): lá Phép Môi trường, không có aura; bên có nhiều quái hơn không tấn công được (kể cả chủ lá). Cuối mỗi lượt, nếu hai bên có số quái bằng nhau (cả hai trống cũng tính) thì lá bị phá.",
							"Seed of Life (Hạt Giống Sự Sống): lá Phép Trang bị Phe Rừng, chỉ gắn được cho quái Phe Rừng. Khi quái được gắn bị phá: hồi 4 HP (không vượt mức tối đa). Chạy sau sát thương của battle, nên không cứu được khi battle đã kết thúc trận.",
							"Voi Chín Ngà, Gà Chín Cựa, Ngựa Chín Hồng Mao (Nine-Tusk Elephant, Nine-Spur Rooster, Nine-Mane Horse, lá Phép Trang bị Phe Lạc Hồng, nhóm Lễ vật): quái được gắn +2 ATK và +2 DEF, chỉ gắn được cho quái Phe Lạc Hồng. Khi gắn, nếu quái là Sơn Tinh hoặc Thủy Tinh: bạn có thể Triệu hồi ĐB Mị Nương từ tay hoặc deck. Bước chọn là riêng tư: Từ tay / Từ deck (chỉ hiện khi nơi đó có Mị Nương) hoặc Bỏ qua, rồi chọn ô và thế. Bước luôn mở (khi còn ô trống và Mị Nương chưa trên sân của bạn), kể cả khi cả tay lẫn deck đều không có Mị Nương, nên đối thủ không biết gì về tay và deck của bạn. Mỗi lá còn một hiệu ứng riêng, dùng được trên mọi quái Phe Lạc Hồng: Voi Chín Ngà làm quái được gắn không bị Mực nước Thu hồi; Gà Chín Cựa làm nó không bị phá huỷ bởi hiệu ứng, và mỗi khi nó tiêu diệt quái đối thủ trong chiến đấu bạn rút 1 lá; Ngựa Chín Hồng Mao cho nó đánh thêm 1 lần trong lượt gắn.",
							"Ngựa Sắt (Iron Horse, lá Phép Trang bị, thuộc Phe Lạc Hồng nhưng gắn được cho quái của mọi phe): quái được gắn +2 ATK và có Bay cho tới khi lá rời sân.",
							'Vòng Kim Cô (Golden Headband, lá Phép Trang bị Phe Tây Du): gắn lên 1 quái của đối thủ (lá vẫn nằm ở ô Phép/Bẫy của bạn). Quái đó −2 ATK, nhưng ATK không bao giờ dưới 0 (trên sân hiện nhãn đỏ "−2"). Khi bạn có Đường Tăng trên sân, quái đó không tấn công được (nhãn "Bị trói"); Đường Tăng hay Vòng rời sân thì nó tấn công lại được ngay. Quái đó rời sân thì Vòng về mộ của bạn. Quái đeo Vòng tính là có trang bị (Tre Đằng Ngà chỉ cho +3).',
							"Mị Nương (Mi Nuong, 2/2, Phe Lạc Hồng): Trên sân, Sơn Tinh và Thủy Tinh của bạn +3 ATK và Bất tử (1), không áp dụng cho chính Mị Nương. Chỉ lên sân bằng hiệu ứng của lá Lễ vật: không Triệu hồi thường, không úp, và mọi cách Triệu hồi ĐB khác đều bị từ chối. Mỗi sân 1 lá: đã có Mị Nương trên sân thì không thêm được bản thứ hai.",
							"Knight's Page (Thị Đồng): Bị phá, Triệu hồi ĐB 1 Squire từ deck (chọn ô và thế, hoặc Bỏ qua). Bước chọn là riêng tư và luôn mở khi còn ô trống, kể cả khi deck không còn Squire. Bị hiến tế hay bị bỏ từ tay thì không kích hoạt.",
							"Cavalier (Kỵ Binh): Khi tấn công, quái bị tấn công mất 3 DEF trong trận đó, như Elf Archer.",
							"Dragon Scale Armor (Giáp Vảy Rồng, Trang bị Phe Rồng): quái được gắn có thêm 1 lần Bất tử. Chỉ gắn được cho quái Phe Rồng.",
							"Dragon Heart (Tim Rồng, lá Phép Dùng ngay): chọn 1 Dragon Whelp của bạn, +1 counter Trưởng thành. Chỉ dùng được khi có Dragon Whelp trên sân. Quyết định công khai, không có bỏ qua.",
							"Dragon Tomb (Long Mộ, lá Phép Dùng ngay): trả 3 HP, rồi Triệu hồi ĐB 1 quái Phe Rồng từ mộ của bạn. Chỉ dùng được khi HP của bạn lớn hơn 3, mộ của bạn có quái Phe Rồng và còn ô trống. Hai bước công khai (chọn lá trong mộ, rồi ô và thế), không có bỏ qua.",
							"Blood Resurrection (Huyết Tế Hồi Sinh, lá Phép Dùng ngay): trả 5 HP, Triệu hồi ĐB 1 quái từ mộ của bạn; sau đó có thể trả thêm 5 HP để Triệu hồi ĐB thêm 1 quái (lá thứ hai tuỳ chọn). Chỉ dùng được trong Main 1, khi HP của bạn lớn hơn 5, còn ô trống và mộ có quái hồi sinh được (lá Chỉ Triệu hồi thường thì không). Lượt này bạn không được vào Battle phase. Các bước đều công khai.",
							"Oath of Two Blades (Lời Thề Song Kiếm, lá Phép Dùng ngay, Phe Hiệp sĩ): chỉ dùng khi HP của bạn lớn hơn 5, có 1 Elite Swordsman và 1 Dark Knight trên tay hoặc trên sân, 1 Knight Commander trên tay hoặc trong deck, và còn chỗ cho nó (một vật liệu trên sân giải phóng ô của nó). Trả 5 HP và mất Battle phase lượt này (kể cả khi lá bị vô hiệu), gửi hai vật liệu vào mộ rồi Triệu hồi ĐB Knight Commander. Các bước là bước riêng: khi trên sân có vật liệu, bạn chọn gửi bản trên sân hay bản trên tay; nơi lấy Knight Commander (tay hoặc deck) luôn được hỏi.",
							"Fortune Reading (Bói Vận Mệnh, lá Phép Dùng ngay): lật 3 lá trên cùng deck của bạn cho cả hai người chơi xem, chọn công khai 1 lá lấy lên tay (hoặc Bỏ qua), rồi deck được xáo lại. Chỉ dùng được khi deck còn ít nhất 3 lá.",
							"Declaration of War (Lời Tuyên Chiến, lá Phép Dùng ngay): chọn 1 quái Phe Hiệp sĩ của bạn, nó được tấn công thêm 1 lần trong lượt này. Chỉ dùng được khi có quái Phe Hiệp sĩ (token không tính) của bạn trên sân. Lựa chọn công khai, không có Bỏ qua. Dùng ở Main 1, trước battle.",
							"Goblin Axe (Rìu Goblin, Trang bị Phe Goblin): quái được gắn +2 ATK cho mỗi quái Phe Goblin khác của bạn trên sân (tối đa +4). Chỉ gắn được cho quái Phe Goblin.",
							"Thánh Gióng (Saint Giong): Đầu lượt của bạn, +2 ATK và +2 DEF cho chính nó; mỗi chỉ số cộng tối đa +8 tổng cộng.",
							"Tre Đằng Ngà (Golden Bamboo, lá Phép Dùng ngay): chọn 1 quái Phe Lạc Hồng của bạn, +3 ATK trong lượt này; +5 nếu quái đó không có trang bị. Quyết định công khai. Chỉ dùng được khi bạn có quái Phe Lạc Hồng.",
							"50 Lên Non, 50 Xuống Biển (Fifty Up, Fifty Down, lá Phép Dùng ngay): lần lượt từng quái của bạn (token cũng vậy), chọn Lên non (chuyển sang Phòng thủ, +3 DEF đến hết lượt đối thủ) hoặc Xuống biển (+2 ATK trong lượt này). Quyết định công khai, không có bỏ qua.",
							"Núi Dâng (Rising Mountain, lá Bẫy): Khi quái của bạn bị tấn công: quái đó +3 DEF trong trận đó. Nếu là Sơn Tinh: huỷ đòn tấn công. Không dùng được khi đối phương đánh thẳng vào HP.",
							"Goblin Rally (Hiệu Triệu Khẩn Cấp, lá Phép Dùng ngay): chỉ dùng được khi bạn không có quái nào trên sân. Tối đa hai bước riêng tư, mỗi bước chọn 1 quái Phe Goblin trong deck (trừ King, Queen), Triệu hồi ĐB ở thế Phòng thủ vào ô bạn chọn. Mỗi bước có thể Bỏ qua; bỏ qua bước đầu thì hiệu ứng kết thúc.",
							"Knighting Ceremony (Lễ Phong Tước, lá Phép Dùng ngay): chọn Thiện hoặc Ác cho 1 Squire của bạn, +1 counter đó. Chỉ dùng được khi có Squire trên sân. Quyết định công khai, không có bỏ qua.",
							"Baby Goblin (Goblin Con): Khi được Triệu hồi thường, Triệu hồi ĐB 1 Baby Goblin khác từ tay hoặc deck (chọn nguồn, ô và thế, hoặc Bỏ qua). Bước chọn là riêng tư và luôn mở khi còn ô trống, kể cả khi không còn Baby Goblin nào. Baby Goblin được đưa vào bằng Triệu hồi ĐB thì không kích hoạt tiếp.",
							"Goblin Drummer (Goblin Đánh Trống): Đầu lượt, gây 1 sát thương cho đối thủ, trừ thẳng vào HP và có thể kết thúc ván. Đầu lượt kích hoạt tự động ở đầu lượt của người sở hữu, sau khi rút bài và trước Main 1, khi quái còn trên field.",
							"Flaming Mountains (Hoả Diệm Sơn, lá Phép Môi trường Phe Tây Du): +1 ATK cho quái Phe Tây Du. Đầu lượt của đối thủ: gây 1 sát thương cho đối thủ. Lá Môi trường có Đầu lượt kích hoạt ở đầu lượt của người sở hữu; có Đầu lượt của đối thủ thì kích hoạt ở đầu lượt của đối thủ, sau khi đối thủ rút bài, sau Đầu lượt của quái, khi lá còn trong ô Môi trường.",
							"Lang Lieu (Lang Liêu, quái Phe Lạc Hồng): Khi được Triệu hồi thường, thêm 1 lá Bánh Chưng (Square Rice Cake) vào tay, ở vị trí ngẫu nhiên; cả hai bên thấy lá được tạo. Lá tạo ra có nhãn \"Tạo ra\" và dùng như lá thường, nhưng không bao giờ vào mộ hay deck: dùng xong, bị bỏ hay bị phá thì biến mất.",
							"Mị Châu (My Chau, quái Phe Lạc Hồng): Trên sân, Nỏ Thần gây thêm 2 sát thương, nhưng đối thủ được xem các lá úp của bạn, kể cả lá úp sau đó; nàng rời sân thì các lá ẩn lại. Bị phá: để lại 1 token Ngọc Trai.",
							"Hoả Nhãn Kim Tinh (Fiery Golden Eyes, lá Bẫy Phe Tây Du): Khi đối thủ Triệu hồi thường, lật ngửa mọi lá úp của đối thủ: cả hai bên thấy chúng cho tới khi rời sân. Chỉ mở khi đối thủ có lá úp.",
							"Lá úp bị lộ: lá vẫn úp và vẫn kích hoạt được như thường, chỉ là cả hai bên đều thấy tên lá; ô có nhãn \"Lộ\", và log ghi lúc lá bị lộ.",
							"Âu Cơ (Au Co, quái Phe Lạc Hồng, Hiến tế 1): Khi được Triệu hồi thường, đặt 1 token Bọc Trăm Trứng (bạn chọn ô và thế). Xuống mộ: chọn 1 lá Phép hoặc Bẫy Phe Lạc Hồng trong deck lên tay (riêng tư, có Bỏ qua).",
							"Bọc Trăm Trứng (token 0/3): đầu mỗi lượt của chủ, +1 Trứng; đủ 2 Trứng thì Bọc rời sân và nở thành 2 token Con Lạc Việt 1/1 (chủ chọn ô và thế cho từng con; ô của Bọc tính là ô trống; hết ô thì ra ít hơn).",
							"Chú Cuội (Cuoi, quái Phe Lạc Hồng 4/2, Thu hồi): lần đầu mỗi lượt sắp bị một đòn tấn công trúng (sau cửa sổ bẫy), chủ được chọn chuyển đòn sang 1 quái khác của mình (bỏ qua Khiêu khích) hoặc Bỏ qua; chọn gì cũng tính là đã dùng lượt đó. Đòn đánh thẳng vào HP không kích hoạt.",
							"81 Kiếp Nạn (Eighty-One Tribulations, lá Phép Liên tục Phe Tây Du, không hết hạn; từ khoá Đầu lượt và Khi quái của bạn bị phá): +1 Nạn mỗi Đầu lượt của bạn, và +1 Nạn mỗi khi 1 quái Phe Tây Du đứng trên sân của bạn bị phá (trong chiến đấu, bởi hiệu ứng hoặc Tự huỷ; Hiến tế, Thu hồi, Bất tử giữ lại hay khiên chặn phá thì không tính), tối đa 9. Đủ 3 Nạn và đủ 6 Nạn: bạn rút 1 lá. Đủ 9 Nạn: bạn rút 2 lá, rồi phép này vào mộ (không tính là bị phá).",
							"Điều kiện tấn công: quái có ghi \"Chỉ tấn công khi có X trên sân của bạn\" chỉ tấn công được khi trên sân của bạn có một quái khác khớp X (token cũng tính theo tên). Chưa có thì quái hiện \"Đang ngủ\": vẫn đổi thế và kích hoạt hiệu ứng được, chỉ không tấn công.",
							"Wandering Scholar (Học Giả Lang Thang, quái không phe): Mỗi lượt, hiến tế chính nó và rút 2 lá ngay, không hỏi thêm. Hiến tế không phải bị phá: Bị phá không chạy và Bất tử không cản.",
							"Cataclysm (Đại Thảm Hoạ, lá Phép Dùng ngay, tối đa 1 bản mỗi deck): phá huỷ toàn bộ quái của cả hai bên, quái của người dùng trước, mỗi bên theo thứ tự ô. Bị phá và Xuống mộ vẫn chạy, Bất tử không cứu. Chỉ dùng được khi trên sân có quái mà nó phá được.",
							"Arcane Ward (Khiên Phép, lá Phép Trang bị): quái được gắn không bị phá huỷ bởi hiệu ứng của bất kỳ ai (Cataclysm, Goblin Trap); trên sân nó có nhãn \"Miễn phá\". Battle, Tự huỷ và hiến tế vẫn làm nó rời sân.",
							"Grave Calling (Chiêu Hồn, lá Phép Dùng ngay): chọn 1 quái trong deck của bạn đưa xuống mộ (Xuống mộ của nó vẫn chạy), rồi xào deck. Chỉ dùng được khi deck còn quái; chỉ bạn thấy danh sách, có thể Bỏ qua.",
							"Wayfinding (Dò Đường, lá Phép Dùng ngay): chọn 1 lá Môi trường trong deck của bạn đưa lên tay, rồi xào deck; đối thủ thấy lá bạn lấy. Chỉ dùng được khi deck còn lá Môi trường; có thể Bỏ qua.",
							"Tìm bài từ quái (Kinh Dương Vương, Cao Lỗ, Kim Giác Ngân Giác, Vua Hùng Thứ 18, Thái Thượng Lão Quân): khi bị phá, khi được Triệu hồi thường hoặc Mỗi lượt, bạn có thể lấy 1 lá trong deck lên tay hoặc bỏ qua; bước chọn luôn hiện dù deck không có lá đó (riêng Vua Hùng Thứ 18 chỉ kích hoạt được khi HP trên 2 và deck có lá Lễ vật), và lá lấy được là công khai. Nhóm Lễ vật gồm Lễ Vật Vua Hùng và Bánh Chưng.",
						"Khi tấn công: kích hoạt tự động khi quái tấn công một quái của đối phương, trước khi tính trận. Đánh thẳng thì không kích hoạt, và cũng không kích hoạt khi quái bị tấn công tự hủy lúc bị nhắm đến (\"khi bị nhắm đến\").",
						"Khi được Triệu hồi thường: chỉ chạy khi lá được Triệu hồi thường từ tay, sau khi trả chi phí và đặt xuống sân. Triệu hồi ĐB (từ tay, deck hay mộ), token và mọi cách đặt lá lên sân bằng hiệu ứng thì không kích hoạt.",
						"Trên sân cộng dồn: nhiều quái cùng có hiệu ứng Trên sân thì các phần cộng ATK vào quái khác cộng lại, tối đa 99.",
						"Lượt đánh thêm hiện thành nhãn +N lượt đánh trên lá ở bàn (không che ATK và DEF) và trong chi tiết lá; hết lượt thì mất.",
					]}
				/>
			</Stack>
			<Stack gap="3" data-testid="activated-effects">
				<SectionTitle>Hiệu ứng chủ động</SectionTitle>
				<Text>
					Hiệu ứng chủ động không tự kích hoạt: người sở hữu chọn lúc kích hoạt. <b>Mỗi lượt</b> dành cho quái đang trên field (và lá Môi trường có hiệu ứng này), <b>Dưới mộ</b> dành cho lá đang nằm trong mộ.
				</Text>
				<Bullets
					items={[
						"Chỉ kích hoạt được trong Main 1 hoặc Main 2 của lượt bạn, khi không có lựa chọn nào đang mở.",
						"Mỗi lá chỉ kích hoạt một lần mỗi lượt.",
						"Lá Dưới mộ kích hoạt xong vẫn nằm trong mộ.",
						"Quái trên field hoặc lá Môi trường của bạn: chọn lá rồi chọn Kích hoạt trong menu. Lá Dưới mộ: nhấn phím G hoặc bấm vào mộ để mở danh sách, rồi chọn Kích hoạt. Mộ của đối phương chỉ để xem.",
					]}
				/>
			</Stack>
			<Stack gap="3" data-testid="spell-cards">
				<SectionTitle>Lá Phép</SectionTitle>
				<Text>
					Lá Phép không phải quái: không có ATK/DEF và không bao giờ vào ô quái. Khung lá màu xanh lam, khung ảnh có đỉnh vòm, và đầu dòng tên có huy hiệu tròn mang biểu tượng loại phép (tia sáng là Dùng ngay); chỗ ATK/DEF chỉ còn một dải màu mỏng. Lá Phép Dùng ngay chạy
					hiệu ứng <b>Kích hoạt</b> của nó ngay khi bạn dùng, rồi vào mộ.
				</Text>
				<Bullets
					items={[
						"Chỉ dùng từ tay, trong Main 1 hoặc Main 2 của lượt bạn, khi không có lựa chọn nào đang mở.",
						"Dùng Lá Phép không tốn lượt summon, và mỗi lượt dùng bao nhiêu lá cũng được.",
						"Lá Phép trên tay vẫn tính vào giới hạn 5 lá.",
						"Lá Dùng ngay: hiệu ứng chạy ngay lúc dùng, xong thì lá vào mộ.",
						'Cách ghi trên lá: "trên sân" là cả hai field (của bạn và của đối phương); "trên sân của bạn" là chỉ field của bạn.',
						"Chọn Lá Phép trên tay rồi chọn Dùng trong menu.",
						"Lucky Rummage (Dùng ngay): Kích hoạt, bỏ 1 lá trên tay rồi rút 2 lá. Chỉ dùng được khi trên tay còn ít nhất 1 lá khác. Bạn chọn lá bỏ, đối phương không thấy các lựa chọn; lá bỏ vào mộ (Xuống mộ của nó vẫn chạy), rồi bạn rút 2 lá.",
					]}
				/>
			</Stack>
			<Stack gap="3" data-testid="field-spells">
				<SectionTitle>Lá Phép trên sân</SectionTitle>
				<Text>Lá Phép Trang bị (huy hiệu thanh kiếm), Lá Phép Môi trường (huy hiệu ngọn núi) và Lá Phép Liên tục (huy hiệu đồng hồ cát) ở lại trên sân sau khi dùng. Dòng chữ trên lá nói chúng làm gì. Lá Môi trường có thể có hiệu ứng Mỗi lượt (xem bên dưới); Lá Trang bị thì không.</Text>
				<Bullets
					items={[
						"Vùng: mỗi bên có 3 ô Phép/Bẫy, nằm phía xa giữa bàn so với hàng quái (dưới hàng quái của bạn, trên hàng quái của đối phương), và 1 ô Môi trường ngay cạnh hàng quái, sát cột deck/mộ. Ô trống chỉ có viền mờ.",
						"Trang bị: chọn Dùng rồi chọn quái của bạn sẽ nhận lá (← → đổi quái, Enter trang bị, Esc quay lại menu; chỉ có một quái hợp lệ thì trang bị ngay). Cần một ô Phép/Bẫy trống; lá vào ô trống thấp nhất. Quái được trang bị cộng thêm ATK của lá (Iron Sword +2), nhiều lá trên một quái thì cộng dồn. Lá Trang bị có thể chỉ gắn được cho quái một Phe, và có thể cho quái được gắn Bất tử (cộng vào Bất tử của quái); bỏ lá thì mất phần Bất tử đó, số lần đã dùng trong lượt vẫn tính. Lá Trang bị cũng có thể cho quái được gắn Khiêu khích (Knight's Shield, chỉ gắn cho quái Phe Hiệp sĩ): quái đó bị coi là quái Khiêu khích cho tới khi lá rời sân. Lá Trang bị cũng có thể cộng DEF (Voi Chín Ngà, Gà Chín Cựa, Ngựa Chín Hồng Mao: +2 DEF; DEF của quái là tổng các lá, tối đa 99, tính cả trong battle và khi Mực nước dâng) hoặc cho Bay (Ngựa Sắt): quái có Bay nhờ lá thì đánh thẳng như quái Bay, và vẫn bị Khiêu khích chặn. Lá và quái mang cùng một huy hiệu (thanh kiếm và số ô Phép).",
						"Môi trường có hiệu ứng Mỗi lượt: lá ở ô Môi trường của bạn có thể có hiệu ứng Mỗi lượt. Chọn lá Môi trường rồi chọn Kích hoạt trong menu (hoặc bấm vào lá); một lần mỗi lượt, trong Main 1 hoặc Main 2 của lượt bạn, và lá mờ đi khi đã dùng. Lá Môi trường của đối phương chỉ để xem.",
						"Môi trường: dùng trong Main 1 hoặc Main 2 là vào ô Môi trường của bạn; lá môi trường cũ của bạn (nếu có) vào mộ trước. Hai bên có thể cùng có môi trường. Bonus áp cho mọi quái đúng Phe trên cả hai field, trừ khi lá ghi “của bạn” (Ancient Forest: quái Phe Rừng của bạn +1 ATK / +2 DEF, và mỗi khi bạn hồi HP thì hồi thêm 1); token không thuộc Phe nào. Dragon Sanctuary: quái Phe Rồng +1 ATK, và Dragon Egg của chủ lá tính là 2 vật hiến tế. Môi trường cũng có thể cho DEF (Hung Temple: quái Phe Lạc Hồng +1 DEF); DEF đó cũng tính khi Mực nước dâng. Có môi trường chỉ có hiệu ứng, không cộng chỉ số (Khu Rừng Tối: Mỗi lượt đặt 1 token Sói Con).",
						"Liên tục (huy hiệu đồng hồ cát): dùng trong Main 1 hoặc Main 2 khi còn ô Phép/Bẫy trống; lá vào ô trống thấp nhất, không gắn vào quái nào, và ở lại một số lượt của bạn (tính cả lượt dùng), hiện thành nhãn N lượt trên ô. Ở mỗi End phase của bạn, sau các hiệu ứng Cuối lượt và trước khi bỏ bài, lá trả phí duy trì bằng HP (nếu có) rồi bớt 1 lượt; hết lượt thì vào mộ. HP của bạn không lớn hơn phí thì lá bị phá thay vì trả, không mất HP. Phá được như mọi lá Phép/Bẫy (Gust, Làng Goblin).",
						"Liên tục có hiệu ứng: lá Liên tục có thể mang counter như Lẫy hoặc Kim Đan (hiện thành nhãn dưới ô, ai cũng thấy; mất khi lá rời sân), có thể hành động ở đầu hoặc cuối lượt của bạn, và vài lá kích hoạt được một lần mỗi lượt từ ô của nó: chọn lá rồi chọn Kích hoạt trong menu, trong Main 1 hoặc Main 2 của lượt bạn; lá mờ đi khi đã dùng.",
						"Quái bị vô hiệu (nhãn Bị vô hiệu trên ô): khi còn trên sân, quái mất mọi hiệu ứng và từ khoá in trên lá (Trên sân, Khi tấn công, Tiêu diệt, Đầu lượt, Cuối lượt, Mỗi lượt, Khiêu khích, Bay, Bất tử, Thu hồi, Tự huỷ...). Nó vẫn giữ ATK/DEF in trên lá, phần ATK/DEF đã được cộng trên sân và mọi thứ lá Trang bị cho nó. Rời sân thì Bị phá, Xuống mộ và Rời sân của nó vẫn chạy. Ấn Phong Ấn (Silencing Seal, lá Phép Liên tục): trả 4 HP khi dùng (cần trên 4 HP), tồn tại 3 lượt; khi lá còn trên sân, mọi quái trên sân cả hai bên bị vô hiệu. Chiếu Chỉ (Royal Edict, Dùng ngay, cần đối thủ có quái): đến hết lượt, mọi quái của đối thủ bị vô hiệu, kể cả quái lên sân sau đó; đổi lại, lượt này đối thủ không nhận sát thương chiến đấu (sát thương từ hiệu ứng vẫn tính).",
						"Giới hạn phe: Luật Độc Tôn (Law of One) và Cờ Đơn Phe (Single Banner) là lá Phép Liên tục không phe, tồn tại 5 lượt. Khi lá còn trên sân (ô của bên nào cũng vậy), mỗi bên chỉ được có 1 quái mỗi phe (Luật Độc Tôn; quái không phe và token tự do) hoặc chỉ quái của 1 phe (Cờ Đơn Phe; quái không phe và token tính là 1 phe riêng); lần triệu hồi phá giới hạn thì không làm được. Khi lá vào sân, bên vượt giới hạn (bên dùng lá trước) chọn từng quái đưa vào mộ (như Hiến tế: Xuống mộ vẫn chạy, không tính là bị phá) cho đến khi hết vượt. Quái đổi chủ thì không bị chặn.",
						"Rời sân: lá trang bị vào mộ khi bị phá, hoặc khi quái của nó rời field bằng bất kỳ cách nào (bị phá, hiến tế, Thu hồi...), ngay sau quái đó. Bất tử cứu quái thì lá trang bị vẫn ở lại. Lá vào mộ từ sân không kích hoạt gì.",
						"ATK và DEF hiển thị đã gồm bonus trang bị và môi trường, và battle dùng đúng con số đó.",
						"Hung Temple (Đền Hùng, lá Phép Môi trường Phe Lạc Hồng): +1 DEF cho quái Phe Lạc Hồng. Mỗi lượt: chọn 1 quái Phe Lạc Hồng trong mộ của bạn (lựa chọn công khai, không bỏ qua), xáo nó vào deck, rồi hồi 2 HP (đầy máu thì không hồi thêm). Chỉ kích hoạt được khi mộ của bạn có quái Phe Lạc Hồng.",
						"Gust (Dùng ngay): Kích hoạt, phá 1 lá Phép/Bẫy trên sân, của bên nào cũng được, kể cả lá Môi trường. Chỉ dùng được khi trên sân có ít nhất 1 lá như vậy. Lựa chọn công khai: hộp thoại hiệu ứng liệt kê các lá đó, không có Bỏ qua.",
					]}
				/>
			</Stack>
			<Stack gap="3" data-testid="traps">
				<SectionTitle>Lá Bẫy</SectionTitle>
				<Text>Lá Bẫy không phải quái và không dùng ngay: bạn úp nó xuống một ô Phép/Bẫy, và nó chờ đối phương tấn công, Triệu hồi thường hoặc kích hoạt hiệu ứng, hoặc chờ một quái của bạn bị phá trong chiến đấu. Khung lá màu hồng-đỏ, khung ảnh vát góc, và đầu dòng tên có huy hiệu vuông.</Text>
				<Bullets
					items={[
						"Úp bẫy: chọn Lá Bẫy trên tay rồi chọn Úp trong menu. Chỉ úp được trong Main 1 hoặc Main 2 của lượt bạn, khi không có lựa chọn nào đang mở và còn một ô Phép/Bẫy trống; lá vào ô trống thấp nhất. Úp bẫy không tốn lượt summon.",
						"Lá úp: bạn thấy tên lá của mình (có đánh dấu úp). Đối phương chỉ thấy một lá úp trống, không tên, không nội dung.",
						"Không kích hoạt trong lượt úp: bẫy chỉ bật được từ lượt sau của đối phương.",
						"Kích hoạt: khi đối phương tuyên bố một đòn tấn công và một bẫy của bạn dùng được cho đòn đó, trận đánh tạm dừng và bạn được hỏi có kích hoạt không. Chọn một bẫy, hoặc Bỏ qua. Nếu bạn không chọn trong 45 giây thì tự Bỏ qua. Nếu không bẫy nào dùng được, đòn tấn công diễn ra bình thường và bạn không bị hỏi.",
						"Bẫy đáp lại bẫy bằng chuỗi, xem bên dưới.",
						"Bẫy đã kích hoạt được lật ra, chạy hiệu ứng rồi vào mộ; sau đó đòn tấn công tiếp tục với hiệu ứng của nó, trừ khi bẫy huỷ đòn đó. Đòn bị huỷ không giao chiến, không gây sát thương, không kích hoạt hiệu ứng nào của đòn đánh, nhưng quái tấn công vẫn tính là đã tấn công lượt đó.",
						"Gust phá được lá úp: nó hiện là \"Lá úp (ô N)\" cho tới khi bị phá, lúc đó lá được lật ra và vào mộ.",
						"Ancient Oath (Lời Thề Cổ Xưa): Khi bị tấn công: nếu mục tiêu là quái Phe Rồng của bạn, quái tấn công -3 ATK trong trận đó. Không dùng được khi đối phương đánh thẳng vào HP hoặc đánh quái Phe khác.",
						"Bẫy Khi đối thủ Triệu hồi thường: ngay sau khi đối phương Triệu hồi thường một quái (đã trả giá, quái đã lên field), nếu một bẫy như vậy của bạn dùng được, bạn được hỏi có kích hoạt không, với cùng 45 giây và Bỏ qua. Nó đến trước hiệu ứng Khi được Triệu hồi thường của quái đó. Triệu hồi ĐB và token không mở được. Lượt summon của đối phương vẫn tính là đã dùng.",
						"Goblin Trap (Bẫy Goblin): Khi đối thủ Triệu hồi thường: quái đó trở về tay chủ nó (vị trí ngẫu nhiên, như Thu hồi). Nếu bạn có quái Phe Goblin trên sân (token không tính), quái đó bị phá thay vì trả về tay. Chặn mọi quái, không kể ATK; deck nào cũng dùng được.",
						"Knight's Challenge (Lời Thách Đấu): Khi bị tấn công: chọn 1 quái Phe Hiệp sĩ khác của bạn làm mục tiêu mới của đòn đánh đó, kể cả khi đối phương đánh thẳng vào HP. Chỉ dùng được khi bạn có một quái Phe Hiệp sĩ (token không tính) khác quái đang bị tấn công. Có một hiệp sĩ như vậy thì đòn đánh chuyển sang nó ngay; có nhiều thì bạn chọn (lựa chọn công khai, không có Bỏ qua). Trận đánh tính với mục tiêu mới, bỏ qua Khiêu khích.",
						"Vine Trap (Bẫy Dây Leo): Khi bị tấn công: huỷ đòn tấn công đó, quái tấn công chuyển sang thế Phòng thủ. Dùng được với mọi đòn tấn công, kể cả khi đối phương đánh thẳng vào HP. Quái tấn công mất lượt đánh đó (kể cả lượt đánh thêm), và chủ nó đổi lại thế Tấn công được từ lượt sau của họ.",
						"Bẫy hành động sau khi kích hoạt: một bẫy có thể làm thêm sau khi chạy hiệu ứng. 72 Phép Thần Thông: nếu quái bị tấn công là Tôn Ngộ Không, đặt thêm 1 token Khỉ Phân Thân (bạn chọn thế, và chọn ô khi có nhiều ô trống; hết ô thì không đặt). Tơ Nhện (Phe Tây Du): huỷ đòn tấn công, và quái tấn công bị trói đến hết lượt kế tiếp của chủ nó. Bức Tường Gạch (Phe Cổ Tích): Triệu hồi ĐB Heo Nhà Gạch từ tay hoặc deck, rồi chuyển đòn tấn công sang nó; chủ bẫy chọn riêng tư Từ tay hay Từ deck (bước này luôn hiện khi có bản sao, nên đối phương không đoán được gì), rồi chọn thế, và chọn ô khi có nhiều ô trống. Hết ô trống hoặc hết Heo thì đòn tấn công diễn ra như thường. Con Thoi Nguyền Rủa (Phe Cổ Tích): Khi đối thủ Triệu hồi thường: quái đó chuyển sang thế Phòng thủ và bị trói đến hết lượt kế tiếp của chủ nó. Quái bị trói không tấn công được nhưng vẫn đổi thế và kích hoạt hiệu ứng.",
						"Bẫy Khi quái của bạn bị phá trong chiến đấu: ngay sau khi một quái của bạn bị phá trong chiến đấu (đối phương tấn công và thắng, hoặc bạn tấn công và quái của bạn thua), nếu một bẫy như vậy của bạn dùng được, bạn được hỏi có kích hoạt không, với cùng 45 giây và Bỏ qua. Cửa sổ này có thể mở ngay trong lượt của bạn. Nó đến trước hiệu ứng Bị phá và Xuống mộ của quái bị phá, và trước Tiêu diệt, Thu hồi của quái đã phá nó. Hai quái cùng bị phá, hoặc quái được Bất tử cứu, không mở cửa sổ; quái bị phá bởi hiệu ứng, Tự huỷ hay Hiến tế cũng không.",
						"Promise (Lời Hẹn Ước): Khi quái của bạn bị phá trong chiến đấu: quái đã phá nó cũng bị phá. Quái đó được tính là bị phá bởi hiệu ứng, nên Khiên Phép (Arcane Ward) giữ được nó. Bất tử không cứu được. Bẫy Phe Lạc Hồng.",
							"Chuỗi: mọi lần kích hoạt hiệu ứng (Mỗi lượt, Dưới mộ, Môi trường), mọi lần dùng lá Phép, mọi bẫy được kích hoạt và mọi hiệu ứng tự chạy (Bị phá, Xuống mộ, Tiêu diệt, Cuối lượt, Đầu lượt, Khi được Triệu hồi thường, Khi hồi máu, Khi quái được gắn bị phá, Khi tấn công) là một mắt của chuỗi. Bên đối diện với mắt mới nhất được đáp lại bằng một bẫy Khi đối thủ kích hoạt hiệu ứng: bẫy úp từ lượt trước, dùng được cho mắt đó. Chỉ khi có bẫy như vậy bạn mới bị hỏi (riêng tư, 45 giây, Bỏ qua), nên ván không có bẫy này không bị dừng. Bẫy bạn chọn là mắt mới, và bên kia có thể đáp lại nó; bạn không đáp lại mắt của chính mình.",
							"Khi chuỗi đóng (bên được hỏi bỏ qua hoặc không có bẫy dùng được), các mắt chạy từ mắt mới nhất về mắt đầu tiên: vào sau, ra trước. Mắt bị vô hiệu không chạy hiệu ứng, nhưng cái đã trả để kích hoạt vẫn mất: máu đã trả, lượt Mỗi lượt đã dùng, lá Phép hoặc lá Bẫy vẫn vào mộ.",
							"Sealing Rune (Bùa Phong Ấn): Khi đối thủ kích hoạt hiệu ứng: vô hiệu hiệu ứng của một quái đối phương, dù là Mỗi lượt, Dưới mộ hay hiệu ứng tự chạy như Bị phá và Tiêu diệt. Không đáp lại lá Phép, lá Bẫy hay quái của chính bạn.",
							"Nullify (Hư Không Hoá): Khi đối thủ kích hoạt hiệu ứng: vô hiệu hoá hiệu ứng đó (quái, Phép hay Bẫy), rồi đối thủ rút 1 lá. Giới hạn 1 bản trong deck.",
							"Bottomless Well (Giếng Không Đáy): Khi đối thủ kích hoạt hiệu ứng rút bài hoặc tìm bài: đối thủ đưa 3 lá trên cùng deck xuống mộ, trước khi hiệu ứng đó chạy, nên họ rút lá nằm dưới các lá vừa mất. Tính cả hiệu ứng mà chính họ rút bài (kể cả khi bạn cũng rút), tìm bài trong deck hay lấy lá đã lật; không tính hiệu ứng chỉ cho bạn rút bài (như Heaven's Bounty, Nullify), lượt rút bài thường, lấy bài từ mộ hay cướp bài trên tay. Deck còn ít hơn 3 lá thì đưa hết; mất bài như vậy không thua, nhưng nếu sau đó họ phải rút từ deck trống thì thua.",
							"Một bẫy có thể ghi cả Khi bị tấn công lẫn Khi đối thủ kích hoạt hiệu ứng: bẫy đó đáp lại được cả đòn tấn công lẫn hiệu ứng của đối phương.",
							"Guardian Veil (Màn Chắn Thiêng): Khi bị tấn công hoặc Khi đối thủ kích hoạt hiệu ứng: hết lượt này, quái của bạn không bị phá huỷ, kể cả trong chiến đấu hay bởi hiệu ứng. Đòn tấn công vẫn diễn ra và vẫn gây sát thương. Hiến tế, Tự huỷ và Thu hồi vẫn đưa quái khỏi sân. Quái được giữ lại không bị phá nên không chạy Bị phá, Xuống mộ, Tiêu diệt và không tốn lượt Bất tử. Có thể dùng cả hai lá cùng một lượt.",
							"Warding Charm (Bùa Hộ Thân): Khi bị tấn công hoặc Khi đối thủ kích hoạt hiệu ứng: hết lượt này, bạn không nhận sát thương từ chiến đấu lẫn hiệu ứng. Quái vẫn giao chiến và vẫn bị phá bình thường. Máu trả làm cái giá (Trả máu) vẫn mất. Dùng cùng Guardian Veil thì quái không bị phá và bạn không mất máu.",
						"Từ tay: quái có Từ tay (Hồn Bướm Đêm, Quạ Câm, Cú Mèo Canh Đêm) đáp lại hiệu ứng của đối thủ ngay từ trên tay. Sau mỗi mắt xích của đối thủ, nếu tay bạn không trống và bạn chưa dùng lá Từ tay nào trong lượt này, bạn được hỏi: hộp thoại Phản hồi hiệu ứng liệt kê thêm các lá trên tay dùng được (bên cạnh bẫy và Bỏ qua). Hộp thoại mở dù tay bạn có lá dùng được hay không, nên đối thủ không đoán được tay bạn; khi chỉ có Bỏ qua thì nó tự bỏ qua, bạn không thấy. Mỗi bên dùng tối đa 1 lá Từ tay mỗi lượt; lá đó vào mộ rồi hiệu ứng của nó là mắt xích tiếp theo (đối thủ vẫn đáp lại được).",
						"Hồn Bướm Đêm (Moth Spirit, quái 0/2): Từ tay, khi đối thủ dùng 1 lá Phép: bỏ lá này vào mộ, vô hiệu lá Phép đó. Quạ Câm (Hush Crow, quái 1/1): Từ tay, nếu đối thủ kích hoạt hiệu ứng: bỏ lá này vào mộ; đến hết lượt, đối thủ không thêm được lá nào từ deck lên tay bằng hiệu ứng (rút, tìm bài, lật bài lấy lên; bước Rút bài đầu lượt vẫn rút bình thường). Cú Mèo Canh Đêm (Night Owl, quái 1/1): Từ tay, chỉ trong lượt đối thủ, khi đối thủ kích hoạt hiệu ứng: bỏ lá này vào mộ; đến hết lượt, mỗi khi đối thủ Triệu hồi ĐB 1 quái (token cũng tính), bạn rút 1 lá, tối đa 2 lần. Chòi Canh (Lookout Tower, Phép Liên tục, 3 lượt): Khi đối thủ Triệu hồi ĐB, lần đầu trong mỗi lượt của đối thủ, bạn rút 1 lá. Bị vô hiệu quái không chặn được các lá này: Từ tay chỉ xét lá trên tay.",
						"Triệu hồi lá thứ 3: mỗi quái bạn Triệu hồi trong lượt của mình tính 1 (Triệu hồi thường, Triệu hồi ĐB và token đều tính, một đợt 4 token tính 4); đủ 3 thì đối thủ được hỏi một lần trong lượt, sau khi lần triệu hồi đó và mọi hiệu ứng nó gây ra giải quyết xong. Hộp thoại Phản hồi Triệu hồi lá thứ 3 liệt kê bẫy Khi đối thủ Triệu hồi lá thứ 3 đã úp từ lượt trước và các lá Từ tay dùng được ở đây (mỗi lượt chỉ 1 lá Từ tay, chung với hộp thoại trên). Hộp thoại mở khi đối thủ có bẫy dùng được, hoặc tay không trống và chưa dùng lá Từ tay, dù tay có lá dùng được hay không, nên không lộ tay; khi chỉ có Bỏ qua thì nó tự bỏ qua. Một lá Từ tay chỉ hiện ở đây nếu chính nó có điều kiện mở cho cửa sổ này; Hồn Bướm Đêm, Quạ Câm, Cú Mèo Canh Đêm chỉ đáp mắt xích, không đáp lần triệu hồi. Chỉ một lá đáp mỗi lần, rồi bạn đáp lại được như một mắt xích thường.",
						"Sao Chổi Điềm Dữ (Omen Comet, quái 6/2, chỉ Triệu hồi ĐB): Từ tay, trong lượt đối thủ, khi họ Triệu hồi lá thứ 3: hiến tế mọi quái trên sân cả hai bên (Xuống mộ chạy, không có Bị phá, Bất tử không cứu, token biến mất), rồi Triệu hồi ĐB lá này từ mộ lên sân bạn; đối thủ nhận 1 token Mảnh Sao (6/2) bằng một Triệu hồi ĐB của bạn. Lá này còn bị chặn nếu giới hạn Triệu hồi ĐB của chính nó không cho. Mưa Sao Băng (Falling Stars, Bẫy): Khi đối thủ Triệu hồi lá thứ 3: phá mọi quái đối thủ đã Triệu hồi trong lượt này bằng hiệu ứng (Bất tử không cứu; khiên chặn phá vẫn chặn được).",
						"Xuống theo quân (Thiên Binh / Heavenly Soldier, quái 4/2 Phe Tây Du, Hiện diện Phe Tây Du): khi một quái Phe Tây Du khác (không phải Thiên Binh) được triệu hồi lên sân bạn (Triệu hồi thường hoặc Triệu hồi ĐB, kể cả lá tự lên sân bằng hiệu ứng), nếu tay bạn có Thiên Binh và sân còn ô trống, bạn được hỏi: chọn ô và thế để Triệu hồi ĐB 1 Thiên Binh từ tay (không trả Hiện diện, không dùng lượt Triệu hồi thường, tính vào số lần Triệu hồi), hoặc Bỏ qua. Câu hỏi đến sau khi lần triệu hồi đó và mọi hiệu ứng nó gây ra giải quyết xong, trước hộp thoại Triệu hồi lá thứ 3. Không giới hạn mỗi lượt, nhưng Thiên Binh lên sân không kéo thêm Thiên Binh. Câu hỏi chỉ mở khi bạn thật sự có Thiên Binh trên tay, nên đối thủ thấy nó mở là biết bạn đang giữ Thiên Binh (chủ trò chấp nhận điều này, chỉ riêng lá này). Xuống mộ: lấy Đường Tăng từ deck lên tay.",
					]}
				/>
			</Stack>
		</Section>
	);
}

const TRIGGER_ROWS: { when: string; destroyed: boolean; graveyard: boolean; kill: boolean }[] = [
	{ when: "Quái thua trận đánh (bị phá)", destroyed: true, graveyard: true, kill: false },
	{ when: "Lá bị bỏ từ tay ở phase End", destroyed: false, graveyard: true, kill: false },
	{ when: "Quái bị hiến tế", destroyed: false, graveyard: true, kill: false },
	{ when: "Quái tự huỷ (Tự huỷ)", destroyed: true, graveyard: true, kill: false },
	{ when: "Quái tấn công phá được quái của đối phương", destroyed: true, graveyard: true, kill: true },
];

/** When each Tự huỷ condition is checked, keyed by condition id; the labels come from the keyword. */
const SELF_DESTRUCT_TIMING: Record<string, string> = {
	after_attack: "Ngay sau khi quái này tấn công xong, kể cả khi mục tiêu của nó cũng tự huỷ vì bị nhắm đến.",
	own_turn_end: "Khi phase End của người sở hữu bắt đầu, trước khi bỏ bài.",
	opponent_turn_end: "Khi phase End của đối phương bắt đầu, trước khi họ bỏ bài.",
	hand_empty: "Ngay khi người sở hữu hết bài trên tay, kể cả khi vừa summon lá cuối cùng. Chỉ kiểm tra một lần sau mỗi hành động.",
	targeted: "Khi bị chọn làm mục tiêu tấn công: quái bị phá trước khi trận đánh diễn ra, kẻ tấn công vẫn tính là đã tấn công và không ai mất HP.",
};

function SelfDestructConditions({ keywords }: { keywords?: Keyword[] }) {
	const conditions = keywords?.find((keyword) => keyword.id === "self_destruct")?.conditions;
	if (!conditions?.length) return null;
	return (
		<Stack gap="2">
			<SectionTitle>Điều kiện Tự huỷ</SectionTitle>
			<Text>
				Lá có Tự huỷ ghi một hoặc nhiều điều kiện; chỉ cần một điều kiện xảy ra là quái bị phá (Bị phá rồi Xuống mộ, không mất HP). Mỗi lần kiểm tra chụp lại field một lần, rồi xét lần lượt từng ô, người đang có lượt trước. Chỉ kiểm tra khi ván chưa kết thúc.
			</Text>
			<List.Root as="ul" aria-label="Điều kiện Tự huỷ" listStyleType="none" ps="0" gap="2">
				{conditions.map((condition) => (
					<List.Item key={condition.id} data-condition={condition.id}>
						<Text>
							<b>{condition.label}</b>: {SELF_DESTRUCT_TIMING[condition.id] ?? ""}
						</Text>
					</List.Item>
				))}
			</List.Root>
		</Stack>
	);
}

function KeywordsSection({ keywords }: { keywords?: Keyword[] }) {
	return (
		<Section>
			<Text>Từ khoá cho biết khi nào hiệu ứng của một lá kích hoạt. Rê chuột lên từ khoá trên lá để đọc lại giải thích.</Text>
			<List.Root as="ul" aria-label="Từ khoá" listStyleType="none" ps="0" gap="2">
				{(keywords ?? []).map((keyword) => (
					<List.Item key={keyword.id}>
						<EffectText trigger={keyword.id} text={keyword.explain} keywords={keywords} />
					</List.Item>
				))}
			</List.Root>
			<SelfDestructConditions keywords={keywords} />
			<SectionTitle>Khi nào kích hoạt</SectionTitle>
			<Table.Root size="sm" variant="outline" bg="transparent">
				<Table.Header>
					<Table.Row bg="blackAlpha.400">
						<Table.ColumnHeader color="panel.fg">Tình huống</Table.ColumnHeader>
						<Table.ColumnHeader color="panel.fg">Bị phá</Table.ColumnHeader>
						<Table.ColumnHeader color="panel.fg">Xuống mộ</Table.ColumnHeader>
						<Table.ColumnHeader color="panel.fg">Tiêu diệt</Table.ColumnHeader>
					</Table.Row>
				</Table.Header>
				<Table.Body>
					{TRIGGER_ROWS.map((row) => (
						<Table.Row key={row.when} bg="transparent">
							<Table.Cell color="panel.fg">{row.when}</Table.Cell>
							<Table.Cell color="panel.fg">{row.destroyed ? "Kích hoạt" : "-"}</Table.Cell>
							<Table.Cell color="panel.fg">{row.graveyard ? "Kích hoạt" : "-"}</Table.Cell>
							<Table.Cell color="panel.fg">{row.kill ? "Kích hoạt" : "-"}</Table.Cell>
						</Table.Row>
					))}
				</Table.Body>
			</Table.Root>
			<Text>
				<b>Tiêu diệt</b> chỉ kích hoạt khi quái đó đang tấn công, phá được quái của đối phương và còn sống sau trận đánh; đánh thẳng, hòa (cả hai bị phá) hay đang phòng thủ thì không. Token bị phá vẫn tính. Thứ tự: trận đánh (sát thương vào HP được tính trước), rồi <b>Bị phá</b> và <b>Xuống mộ</b> của quái bị phá, rồi <b>Tiêu diệt</b> của quái tấn công, cuối cùng <b>Tự huỷ</b> sau khi đánh. Nếu sát thương đã kết thúc ván thì các hiệu ứng đó không chạy; hồi máu từ chúng không bao giờ cứu bạn khỏi một đòn chí mạng.
			</Text>
		</Section>
	);
}

const KEY_ROWS: { keys: string[]; what: string }[] = [
	{ keys: ["←", "↑", "→", "↓"], what: "Di chuyển con trỏ trên tay, field, ô HP" },
	{ keys: ["Enter"], what: "Chọn / chơi hành động đang trỏ (chỉ khi hợp lệ)" },
	{ keys: ["Esc"], what: "Huỷ lựa chọn" },
	{ keys: ["V"], what: "Xem bài: con trỏ tới được mọi lá đang thấy, của bạn và của đối phương" },
	{ keys: ["B"], what: "Vào Battle" },
	{ keys: ["E"], what: "Kết thúc Battle" },
	{ keys: ["T"], what: "Kết thúc lượt" },
	{ keys: ["L"], what: "Mở / đóng nhật ký (không có tác dụng khi Log bị ẩn trong Cài đặt)" },
	{ keys: ["C"], what: "Vào ô chat (Enter gửi, Esc về bàn đấu; không có tác dụng khi Chat bị ẩn trong Cài đặt)" },
	{ keys: ["←", "↑", "→", "↓", "Enter"], what: "Hộp thoại hiệu ứng: mũi tên đổi lựa chọn, Enter chọn. Esc không làm gì; muốn từ chối thì chọn Bỏ qua" },
	{ keys: ["←", "→", "Enter"], what: "Bước hiến tế (lá có giá Hiến tế, sau khi chọn thế): ← → trỏ quái, Enter bật/tắt chọn, rồi chọn ô. Esc lùi một bước" },
	{ keys: ["←", "→", "Enter"], what: "Bước trang bị (khi Dùng lá Trang bị): ← → đổi quái được trang bị, Enter trang bị, Esc về menu của lá" },
	{ keys: ["Space"], what: "Bỏ qua phát lại nước đi của đối phương" },
	{ keys: ["G"], what: "Mở mộ của bạn: ↑ ↓ chọn lá, Enter kích hoạt lá Dưới mộ, Esc đóng" },
	{ keys: ["H"], what: "Mở hướng dẫn này" },
	{ keys: ["S"], what: "Mở Cài đặt: ngôn ngữ lá bài, ẩn / hiện các khung bên phải. Esc đóng" },
	{ keys: ["Q"], what: "Đầu hàng (cũng là nút Đầu hàng ở panel phải): hỏi lại trước, nút mặc định là Huỷ; Claude thắng ván" },
];

function KeysSection() {
	return (
		<Section>
			<Text>Chơi được bằng bàn phím hoặc chuột. Chọn từng lá bài để xem chi tiết.</Text>
			<Table.Root size="sm" variant="outline" bg="transparent">
				<Table.Header>
					<Table.Row bg="blackAlpha.400">
						<Table.ColumnHeader color="panel.fg">Phím</Table.ColumnHeader>
						<Table.ColumnHeader color="panel.fg">Tác dụng</Table.ColumnHeader>
					</Table.Row>
				</Table.Header>
				<Table.Body>
					{KEY_ROWS.map((row) => (
						<Table.Row key={row.what} bg="transparent">
							<Table.Cell whiteSpace="nowrap">
								<HStack gap="1">
									{row.keys.map((key) => (
										<Kbd key={key} size="sm">
											{key}
										</Kbd>
									))}
								</HStack>
							</Table.Cell>
							<Table.Cell color="panel.fg">{row.what}</Table.Cell>
						</Table.Row>
					))}
				</Table.Body>
			</Table.Root>
		</Section>
	);
}
