"use client";

import { useId, useMemo, type ReactNode } from "react";
import { Box, Heading, HStack, SegmentGroup, Separator, Stack, Switch, Text } from "@chakra-ui/react";
import { useTranslation } from "react-i18next";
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

// Labels are not translated: both languages stay findable, so a player who switched by mistake can switch back.
const UI_LANG_ITEMS = [
	{ value: "vi", label: "Tiếng Việt" },
	{ value: "en", label: "English" },
];

const PANEL_IDS: PanelId[] = ["bubble", "agent", "chat", "log"];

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
function PanelSwitch({ id, label, hint, checked, disabled, onChecked }: { id: string; label: string; hint: string; checked: boolean; disabled?: boolean; onChecked?(checked: boolean): void }) {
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
			data-panel-switch={id}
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
	const { t } = useTranslation();
	return (
		<HStack role="status" align="start" gap="2" px="3" py="2" rounded="md" borderWidth="1px" borderColor="cursor.ring" bg="blackAlpha.400" data-storage-blocked>
			<Box as={LuInfo} aria-hidden flexShrink={0} mt="0.5" color="cursor.ring" />
			<Text fontSize="sm">{t("settings.storageBlocked")}</Text>
		</HStack>
	);
}

/** One card rendered in the chosen languages, through the same localizer the rest of the UI uses. */
function LanguagePreview({ settings, catalog, keywords }: { settings: Settings; catalog?: Record<string, CardInfo>; keywords?: Keyword[] }) {
	const { t } = useTranslation();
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
				{t("settings.cardLang.preview")}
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
	const { t } = useTranslation();
	const agentViewItems = [
		{ value: "basic", label: t("settings.agent.basic") },
		{ value: "advanced", label: t("settings.agent.advanced") },
	];
	return (
		<Stack gap="5" data-settings-form>
			{!persisted && <StorageNote />}

			<Group title={t("settings.cardLang.title")} hint={t("settings.cardLang.hint")}>
				<Segmented label={t("settings.uiLang")} hint={t("settings.uiLangHint")} value={settings.uiLang} items={UI_LANG_ITEMS} onValue={(value) => onChange({ uiLang: value as Lang })} />
				<Segmented label={t("settings.cardLang.name")} hint={t("settings.cardLang.nameHint")} value={settings.cardNameLang} items={LANG_ITEMS} onValue={(value) => onChange({ cardNameLang: value as Lang })} />
				<Segmented label={t("settings.cardLang.text")} hint={t("settings.cardLang.textHint")} value={settings.cardTextLang} items={LANG_ITEMS} onValue={(value) => onChange({ cardTextLang: value as Lang })} />
				<LanguagePreview settings={settings} catalog={catalog} keywords={keywords} />
			</Group>

			<Separator borderColor="table.zoneLine" />

			<Group title={t("settings.panels.title")} hint={t("settings.panels.hint")}>
				<PanelSwitch id="details" label={t("settings.panels.details")} hint={t("settings.panels.detailsHint")} checked disabled />
				{PANEL_IDS.map((id) => (
					<PanelSwitch key={id} id={id} label={t(`settings.panels.${id}`)} hint={t(`settings.panels.${id}Hint`)} checked={settings.panels[id]} onChecked={(checked) => onChange({ panels: { ...settings.panels, [id]: checked } })} />
				))}
			</Group>

			<Separator borderColor="table.zoneLine" />

			<Group title={t("settings.agent.title")}>
				<Segmented
					label={t("settings.agent.view")}
					hint={t("settings.agent.viewHint")}
					value={settings.agentView}
					items={agentViewItems}
					onValue={(value) => onChange({ agentView: value as AgentView })}
				/>
			</Group>
		</Stack>
	);
}
