"use client";

// Story-local mock of the settings UI (Task 9, design). NOT production code: the stories in
// `components/settings/*.stories.tsx` and `pages/SettingsPage.stories.tsx` render these until the
// real components land. Every `Mock…` here is a `TODO(coder):` — build the real component with the
// same props, then point the story at it and delete this file.

import { useEffect, useId, useRef, type ReactNode } from "react";
import { Box, Button, CloseButton, Dialog, Flex, Heading, HStack, Kbd, Portal, SegmentGroup, Separator, Stack, Switch, Text } from "@chakra-ui/react";
import { LuInfo, LuSettings } from "react-icons/lu";
import type { AgentView, Lang, PanelId, Settings } from "@/utils";

type SettingsPatch = Partial<Omit<Settings, "version">>;

export interface MockSettingsFormProps {
	settings: Settings;
	/** One patch per change, the shape `useSettings().update` takes. */
	onChange(patch: SettingsPatch): void;
	/**
	 * False when localStorage refused the write: the form then says the choices last this session only.
	 * TODO(coder): today `writeSettings` swallows the failure and `useSettings` exposes nothing; make
	 * `writeSettings` return a boolean and the hook expose `persisted: boolean` (true until a write fails).
	 */
	persisted?: boolean;
}

// The language preview uses a real shipped card (Goblin Scout, `data/cards/basic.yaml`) and the
// glossary's keyword label, so the owner sees what each choice really changes.
const PREVIEW = {
	name: { en: "Goblin Scout", vi: "Goblin Trinh Sát" },
	keyword: { en: "Sent to Graveyard", vi: "Xuống mộ" },
	text: { en: "draw 1 card.", vi: "rút 1 lá." },
} as const;

const LANG_ITEMS = [
	{ value: "en", label: "EN" },
	{ value: "vi", label: "VI" },
];

const AGENT_VIEW_ITEMS = [
	{ value: "basic", label: "Cơ bản" },
	{ value: "advanced", label: "Nâng cao" },
];

const PANEL_ROWS: { id: PanelId; label: string; hint: string }[] = [
	{ id: "bubble", label: "Bong bóng lý do", hint: "Lý do Claude đưa kèm nước đi vừa rồi" },
	{ id: "agent", label: "Agent", hint: "Trạng thái và luồng của Claude" },
	{ id: "chat", label: "Chat", hint: "Tán gẫu với Claude. Khi ẩn, phím C không làm gì" },
	{ id: "log", label: "Log", hint: "Diễn biến ván. Khi ẩn, phím L không làm gì" },
];

/** A group: a heading and its rows, separated from the next group by a rule. */
function Group({ title, hint, children }: { title: string; hint?: string; children: ReactNode }) {
	const id = useId();
	return (
		<Stack as="section" aria-labelledby={id} gap="3">
			<Box>
				<Heading as="h2" id={id} size="sm" fontWeight="700">
					{title}
				</Heading>
				{hint && (
					<Text fontSize="sm" color="panel.muted">
						{hint}
					</Text>
				)}
			</Box>
			<Stack gap="3">{children}</Stack>
		</Stack>
	);
}

/** Label and hint on the left, the control on the right; the label wraps, the control never does. */
function RowText({ id, label, hint }: { id?: string; label: string; hint?: string }) {
	return (
		<Box flex="1" minW="0">
			<Text id={id} fontSize="sm" fontWeight="600" lineHeight="1.4">
				{label}
			</Text>
			{hint && (
				<Text fontSize="xs" color="panel.muted" lineHeight="1.4" mt="0.5">
					{hint}
				</Text>
			)}
		</Box>
	);
}

/** A two- or more-way choice as a segmented control (a radiogroup: arrows move and select). */
function Segmented({ label, hint, value, items, onValue }: { label: string; hint?: string; value: string; items: { value: string; label: string }[]; onValue(value: string): void }) {
	const labelId = useId();
	return (
		<HStack justify="space-between" align="center" gap="4">
			<RowText id={labelId} label={label} hint={hint} />
			<SegmentGroup.Root
				size="sm"
				flexShrink={0}
				aria-labelledby={labelId}
				value={value}
				onValueChange={(details) => details.value && onValue(details.value)}
				bg="blackAlpha.500"
				css={{ "& [data-part=item][data-state=checked]": { color: "cursor.ink" } }}
			>
				<SegmentGroup.Indicator bg="cursor.ring" />
				<SegmentGroup.Items items={items} minW="16" justifyContent="center" fontWeight="600" whiteSpace="nowrap" />
			</SegmentGroup.Root>
		</HStack>
	);
}

/** One panel's show/hide switch; the whole row is its label, so a click anywhere toggles it. */
function PanelSwitch({ label, hint, checked, disabled, onChecked }: { label: string; hint: string; checked: boolean; disabled?: boolean; onChecked?(checked: boolean): void }) {
	return (
		<Switch.Root
			checked={checked}
			disabled={disabled}
			onCheckedChange={(details) => onChecked?.(details.checked)}
			display="flex"
			w="full"
			justifyContent="space-between"
			alignItems="center"
			gap="4"
			data-panel-switch={label}
		>
			<Switch.HiddenInput />
			<Switch.Label flex="1" minW="0" fontWeight="normal" lineHeight="normal">
				<RowText label={label} hint={hint} />
			</Switch.Label>
			<Switch.Control flexShrink={0} _checked={{ bg: "cursor.ring" }}>
				<Switch.Thumb />
			</Switch.Control>
		</Switch.Root>
	);
}

/** The "only this session" note shown when localStorage refused the last write. */
function StorageNote() {
	return (
		<HStack role="status" align="start" gap="2" px="3" py="2" rounded="md" borderWidth="1px" borderColor="cursor.ring" bg="blackAlpha.400" data-storage-blocked>
			<Box as={LuInfo} aria-hidden flexShrink={0} mt="0.5" color="cursor.ring" />
			<Text fontSize="sm">Không lưu được cài đặt, chỉ áp dụng trong phiên này</Text>
		</HStack>
	);
}

/**
 * TODO(coder): `ui/src/components/settings/SettingsForm.tsx` — `SettingsForm({ settings, onChange, persisted })`.
 * One form for the page and the dialog; changes apply at once (no Save button). New settings land as
 * new `Group`s. The card-language preview reads the catalogue's Goblin Scout through the localizer in
 * the real component (fallback: hide the preview when the card is missing).
 */
export function MockSettingsForm({ settings, onChange, persisted = true }: MockSettingsFormProps) {
	const name = PREVIEW.name[settings.cardNameLang];
	const keyword = PREVIEW.keyword[settings.cardTextLang];
	const text = PREVIEW.text[settings.cardTextLang];
	return (
		<Stack gap="5" data-settings-form>
			{!persisted && <StorageNote />}

			<Group title="Ngôn ngữ lá bài" hint="Áp dụng ngay, kể cả giữa ván. Nút bấm và câu log vẫn là tiếng Việt.">
				<Segmented label="Tên lá" hint="Trên mặt bài, trong chi tiết và trong log" value={settings.cardNameLang} items={LANG_ITEMS} onValue={(value) => onChange({ cardNameLang: value as Lang })} />
				<Segmented label="Text lá" hint="Hiệu ứng, từ khoá, phe và counter" value={settings.cardTextLang} items={LANG_ITEMS} onValue={(value) => onChange({ cardTextLang: value as Lang })} />
				<Box px="3" py="2" rounded="md" bg="blackAlpha.400" fontSize="sm" data-language-preview>
					<Text fontSize="xs" color="panel.muted">
						Xem trước
					</Text>
					<Text>
						<Text as="span" fontWeight="700">
							{name}
						</Text>
						{" · "}
						<Text as="span" fontWeight="700" color="keyword.graveyard.textOnDark">
							{keyword}:
						</Text>{" "}
						{text}
					</Text>
				</Box>
			</Group>

			<Separator borderColor="table.zoneLine" />

			<Group title="Bảng trong trận" hint="Khối bị ẩn nhường chỗ cho các khối còn lại.">
				<PanelSwitch label="Chi tiết bài" hint="Luôn hiện" checked disabled />
				{PANEL_ROWS.map((row) => (
					<PanelSwitch key={row.id} label={row.label} hint={row.hint} checked={settings.panels[row.id]} onChecked={(checked) => onChange({ panels: { ...settings.panels, [row.id]: checked } })} />
				))}
			</Group>

			<Separator borderColor="table.zoneLine" />

			<Group title="Agent">
				<Segmented
					label="Chế độ xem"
					hint="Cơ bản: lời và nước đi. Nâng cao: mọi lệnh gọi công cụ."
					value={settings.agentView}
					items={AGENT_VIEW_ITEMS}
					onValue={(value) => onChange({ agentView: value as AgentView })}
				/>
			</Group>
		</Stack>
	);
}

export interface MockSettingsDialogProps extends MockSettingsFormProps {
	open: boolean;
	/** Esc, the close button or a click outside. */
	onClose(): void;
}

/**
 * TODO(coder): `ui/src/components/settings/SettingsDialog.tsx` — `SettingsDialog({ open, onClose, settings, onChange, persisted })`.
 * Opened from the duel by `S` (free: the duel uses arrows, Enter, Esc, Space, V B E T K L G H C) and by
 * the `Cài đặt` button; `duelKeysEnabled` must take `settingsOpen` so no duel key acts while it is open.
 * On close focus returns to the table (`data-duel-root`), never to the button (Enter would reopen it).
 */
export function MockSettingsDialog({ open, onClose, ...form }: MockSettingsDialogProps) {
	const firstRef = useRef<HTMLDivElement>(null);
	return (
		<Dialog.Root
			open={open}
			placement="center"
			size="md"
			scrollBehavior="inside"
			initialFocusEl={() => firstRef.current?.querySelector<HTMLElement>("input:checked") ?? null}
			onOpenChange={(details) => {
				if (!details.open) onClose();
			}}
		>
			<Portal>
				<Dialog.Backdrop />
				<Dialog.Positioner>
					<Dialog.Content bg="panel.bg" color="panel.fg" borderWidth="1px" borderColor="table.zoneLine">
						<Dialog.Header>
							<Dialog.Title display="flex" alignItems="center" gap="2">
								<Box as={LuSettings} aria-hidden />
								Cài đặt
							</Dialog.Title>
						</Dialog.Header>
						<Dialog.Body ref={firstRef}>
							<MockSettingsForm {...form} />
						</Dialog.Body>
						<Dialog.Footer justifyContent="space-between">
							<Text fontSize="xs" color="panel.muted">
								Thay đổi áp dụng ngay
							</Text>
							<Text fontSize="xs" color="panel.muted">
								<Kbd size="sm">Esc</Kbd> đóng
							</Text>
						</Dialog.Footer>
						<Dialog.CloseTrigger asChild>
							<CloseButton size="sm" aria-label="Đóng" />
						</Dialog.CloseTrigger>
					</Dialog.Content>
				</Dialog.Positioner>
			</Portal>
		</Dialog.Root>
	);
}

export interface MockSettingsPageProps extends MockSettingsFormProps {
	/** `Về màn hình chính` and Esc (outside a form field). */
	onBack(): void;
}

/**
 * TODO(coder): `ui/src/pages/SettingsPage.tsx` — `SettingsPage({ onBack })`, route `#settings` in `App.tsx`,
 * reading `useSettings()` itself; a `Cài đặt` entry on `StartScreen` (`onSettings?`, beside `Tra cứu bài`).
 * Same header as `CardsPage`. Esc leaves (a held Esc never repeats), as in the catalogue and the shop.
 */
export function MockSettingsPage({ onBack, ...form }: MockSettingsPageProps) {
	useEffect(() => {
		const onKeyDown = (event: KeyboardEvent) => {
			if (event.key !== "Escape" || event.repeat) return;
			onBack();
		};
		window.addEventListener("keydown", onKeyDown);
		return () => window.removeEventListener("keydown", onKeyDown);
	}, [onBack]);
	return (
		<Flex as="main" aria-label="Cài đặt" minH="100dvh" justify="center" px="4" py="8" color="panel.fg">
			<Stack gap="5" w="full" maxW="2xl">
				<HStack justify="space-between" data-native-keys>
					<Heading as="h1" size="2xl" fontWeight="800">
						Cài đặt
					</Heading>
					<Button variant="outline" onClick={onBack}>
						Về màn hình chính
					</Button>
				</HStack>
				<Text fontSize="sm" color="panel.muted">
					Lưu trên trình duyệt này, áp dụng cho mọi ván.
				</Text>
				<Box bg="panel.bg" rounded="md" p={{ base: "4", md: "6" }} borderWidth="1px" borderColor="table.zoneLine">
					<MockSettingsForm {...form} />
				</Box>
			</Stack>
		</Flex>
	);
}

/**
 * TODO(coder): an always-visible row at the top of `SidePanel` (new prop `actions?: ReactNode`), holding
 * `Cách chơi`, `Ván mới` (moved out of `AgentPanel`, which would otherwise take them away when the agent
 * panel is hidden) and the new `Cài đặt` button that opens the dialog.
 */
export function MockDuelToolbar({ onHelp, onNewGame, onSettings }: { onHelp?(): void; onNewGame?(): void; onSettings?(): void }) {
	return (
		<HStack gap="1" justify="flex-end" data-native-keys data-mock-toolbar>
			<Button size="xs" variant="outline" colorPalette="gray" onClick={onHelp}>
				Cách chơi
			</Button>
			<Button size="xs" variant="outline" colorPalette="gray" onClick={onNewGame}>
				Ván mới
			</Button>
			<Button size="xs" variant="outline" colorPalette="gray" onClick={onSettings} aria-keyshortcuts="S">
				<LuSettings aria-hidden />
				Cài đặt
			</Button>
		</HStack>
	);
}
