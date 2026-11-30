"use client";

import { useId, useMemo, type ReactNode } from "react";
import { Box, Heading, HStack, SegmentGroup, Separator, Stack, Switch, Text } from "@chakra-ui/react";
import { LuInfo } from "react-icons/lu";
import { EffectText } from "@/components/card";
import type { CardInfo, Keyword } from "@/types";
import { localizeCard, localizeKeywords, type AgentView, type Lang, type PanelId, type Settings } from "@/utils";

/** One settings change, the shape `useSettings().update` takes. */
export type SettingsPatch = Partial<Omit<Settings, "version">>;

export interface SettingsFormProps {
	settings: Settings;
	/** One patch per change; the form keeps no state of its own. */
	onChange(patch: SettingsPatch): void;
	/** False when the browser refused to store the settings: the form then says they last this session only. */
	persisted?: boolean;
	/** The card catalogue (GET /api/cards) for the language preview; the preview is hidden without its card. */
	catalog?: Record<string, CardInfo>;
	/** Effect keywords, so the preview colours the trigger; without them only the effect body shows. */
	keywords?: Keyword[];
}

/** The card the language preview shows: a short effect with a trigger keyword and a Vietnamese name. */
export const PREVIEW_CARD_ID = "goblin_scout";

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

/** A group: a heading and its rows. */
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

/** Label and hint on the left of a row; the label wraps, the control beside it never does. */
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

/** A choice between a few values as a segmented control (a radiogroup: the arrows move and select). */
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

/** One panel's show/hide switch; the whole row is its label, so a click anywhere on it toggles. */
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

/** The "this session only" note shown when the browser refused to store the settings. */
function StorageNote() {
	return (
		<HStack role="status" align="start" gap="2" px="3" py="2" rounded="md" borderWidth="1px" borderColor="cursor.ring" bg="blackAlpha.400" data-storage-blocked>
			<Box as={LuInfo} aria-hidden flexShrink={0} mt="0.5" color="cursor.ring" />
			<Text fontSize="sm">Không lưu được cài đặt, chỉ áp dụng trong phiên này</Text>
		</HStack>
	);
}

/** One card rendered in the chosen languages, through the same localizer the rest of the UI uses. */
function LanguagePreview({ settings, catalog, keywords }: { settings: Settings; catalog?: Record<string, CardInfo>; keywords?: Keyword[] }) {
	const nameLang = settings.cardNameLang;
	const textLang = settings.cardTextLang;
	const card = useMemo(() => {
		const info = catalog?.[PREVIEW_CARD_ID];
		return info && catalog ? localizeCard(info, { catalog, nameLang, textLang }) : undefined;
	}, [catalog, nameLang, textLang]);
	const localKeywords = useMemo(() => keywords && localizeKeywords(keywords, textLang), [keywords, textLang]);
	const effect = card?.effects?.[0];
	if (!card || !effect) return null;
	return (
		<Box px="3" py="2" rounded="md" bg="blackAlpha.400" fontSize="sm" data-language-preview>
			<Text fontSize="xs" color="panel.muted">
				Xem trước
			</Text>
			<Text>
				<Text as="span" fontWeight="700">
					{card.name}
				</Text>
				{" · "}
				<EffectText trigger={effect.trigger} text={effect.text} keywords={localKeywords} tone="dark" />
			</Text>
		</Box>
	);
}

/**
 * The settings form, shared by the settings page and the in-match dialog. Controlled: every change is reported as
 * one patch and applies at once, so there is no Save button.
 */
export function SettingsForm({ settings, onChange, persisted = true, catalog, keywords }: SettingsFormProps) {
	return (
		<Stack gap="5" data-settings-form>
			{!persisted && <StorageNote />}

			<Group title="Ngôn ngữ lá bài" hint="Áp dụng ngay, kể cả giữa ván. Nút bấm và câu log vẫn là tiếng Việt.">
				<Segmented label="Tên lá" hint="Trên mặt bài, trong chi tiết và trong log" value={settings.cardNameLang} items={LANG_ITEMS} onValue={(value) => onChange({ cardNameLang: value as Lang })} />
				<Segmented label="Text lá" hint="Hiệu ứng, từ khoá, phe và counter" value={settings.cardTextLang} items={LANG_ITEMS} onValue={(value) => onChange({ cardTextLang: value as Lang })} />
				<LanguagePreview settings={settings} catalog={catalog} keywords={keywords} />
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
