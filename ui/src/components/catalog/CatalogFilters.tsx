import type { RefObject } from "react";
import { useTranslation } from "react-i18next";
import { Input, NativeSelect, Stack, Text } from "@chakra-ui/react";
import type { Faction, Rarity } from "@/types";
import { FACTIONLESS, RARITIES, rarityLabel, type CatalogFilter, type Tri } from "@/utils";

export interface CatalogFiltersProps {
	filter: CatalogFilter;
	onChange(filter: CatalogFilter): void;
	total: number;
	shown: number;
	searchRef: RefObject<HTMLInputElement | null>;
	/** True when the collection did not load: the `Sở hữu` filter is disabled and a note says why. */
	collectionFailed?: boolean;
	/** Factions (Phe) from the API, in order; absent or empty (not loaded): the `Phe` select still offers `Tất cả`. */
	factions?: Faction[];
	/** The series of the listed cards, by code (`catalogSeries`); the `Series` select offers `Tất cả` plus each. */
	series?: { code: string; name: string }[];
}

function Pick({ label, value, options, onPick, disabled }: { label: string; value: string; options: [string, string][]; onPick(value: string): void; disabled?: boolean }) {
	return (
		<Stack gap="1">
			<Text as="span" fontSize="xs" fontWeight="600" color="panel.muted">
				{label}
			</Text>
			<NativeSelect.Root size="sm" w="full" disabled={disabled}>
				<NativeSelect.Field aria-label={label} value={value} onChange={(event) => onPick(event.target.value)}>
					{options.map(([optionValue, text]) => (
						<option key={optionValue} value={optionValue}>
							{text}
						</option>
					))}
				</NativeSelect.Field>
				<NativeSelect.Indicator />
			</NativeSelect.Root>
		</Stack>
	);
}

const TRI = (all: string, yes: string, no: string): [string, string][] => [
	["all", all],
	["yes", yes],
	["no", no],
];

/** Search plus rarity / series / faction / art / effect / token filters and the `N / M lá` count, stacked in one column. */
export function CatalogFilters({ filter, onChange, total, shown, searchRef, collectionFailed = false, factions, series }: CatalogFiltersProps) {
	const { t } = useTranslation();
	const all = t("catalog.filters.all");
	const set = (patch: Partial<CatalogFilter>) => onChange({ ...filter, ...patch });
	return (
		<Stack gap="4">
			<Input
				ref={searchRef}
				type="search"
				size="sm"
				placeholder={t("catalog.filters.searchPlaceholder")}
				aria-label={t("catalog.filters.searchAria")}
				value={filter.query}
				onChange={(event) => set({ query: event.target.value })}
			/>
			<Pick
				label={t("catalog.filters.rarity")}
				value={filter.rarity}
				options={[["all", all], ...RARITIES.map((rarity): [string, string] => [rarity, rarityLabel(rarity)])]}
				onPick={(value) => set({ rarity: value as Rarity | "all" })}
			/>
			<Pick
				label={t("catalog.filters.series")}
				value={filter.series}
				options={[["all", all], ...(series ?? []).map((entry): [string, string] => [entry.code, `${entry.code} · ${entry.name}`])]}
				onPick={(value) => set({ series: value })}
			/>
			<Pick
				label={t("catalog.filters.faction")}
				value={filter.faction}
				options={[["all", all], ...(factions ?? []).map((faction): [string, string] => [faction.id, faction.label]), [FACTIONLESS, t("catalog.filters.factionless")]]}
				onPick={(value) => set({ faction: value })}
			/>
			<Pick label={t("catalog.filters.art")} value={filter.art} options={TRI(all, t("catalog.filters.hasArt"), t("catalog.filters.noArt"))} onPick={(value) => set({ art: value as Tri })} />
			<Pick label={t("catalog.filters.effect")} value={filter.effect} options={TRI(all, t("catalog.filters.hasEffect"), t("catalog.filters.noEffect"))} onPick={(value) => set({ effect: value as Tri })} />
			<Pick
				label={t("catalog.filters.token")}
				value={filter.token}
				options={[
					["hide", t("catalog.filters.hideTokens")],
					["only", t("catalog.filters.onlyTokens")],
					["all", all],
				]}
				onPick={(value) => set({ token: value as CatalogFilter["token"] })}
			/>
			<Pick label={t("catalog.filters.owned")} value={filter.owned} options={TRI(all, t("catalog.filters.ownedYes"), t("catalog.filters.ownedNo"))} disabled={collectionFailed} onPick={(value) => set({ owned: value as Tri })} />
			{collectionFailed && (
				<Text role="status" fontSize="xs" color="stat.atk">
					{t("catalog.filters.collectionFailed")}
				</Text>
			)}
			<Text fontSize="sm" color="panel.muted">
				{shown} / {total} {t("cards.unit")}
			</Text>
		</Stack>
	);
}
