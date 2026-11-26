import type { RefObject } from "react";
import { Input, NativeSelect, Stack, Text } from "@chakra-ui/react";
import type { Faction, Rarity } from "@/types";
import { MERCENARY_LABEL, RARITY_LABEL, type CatalogFilter, type Tri } from "@/utils";

export interface CatalogFiltersProps {
	filter: CatalogFilter;
	onChange(filter: CatalogFilter): void;
	total: number;
	shown: number;
	searchRef: RefObject<HTMLInputElement | null>;
	/** True when the collection did not load: the `Sở hữu` filter is disabled and a note says why. */
	collectionFailed?: boolean;
	/** Factions (Phe) from the API, in order; absent or empty (not loaded): the `Phe` select still offers `Tất cả` and `Đánh thuê`. */
	factions?: Faction[];
}

const RARITIES = Object.keys(RARITY_LABEL) as Rarity[];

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

const TRI = (yes: string, no: string): [string, string][] => [
	["all", "Tất cả"],
	["yes", yes],
	["no", no],
];

/** Search plus rarity / faction / art / effect / token filters and the `N / M lá` count, stacked in one column. */
export function CatalogFilters({ filter, onChange, total, shown, searchRef, collectionFailed = false, factions }: CatalogFiltersProps) {
	const set = (patch: Partial<CatalogFilter>) => onChange({ ...filter, ...patch });
	return (
		<Stack gap="4">
			<Input
				ref={searchRef}
				type="search"
				size="sm"
				placeholder="Tìm tên hoặc id  (/)"
				aria-label="Tìm lá bài"
				value={filter.query}
				onChange={(event) => set({ query: event.target.value })}
			/>
			<Pick
				label="Độ hiếm"
				value={filter.rarity}
				options={[["all", "Tất cả"], ...RARITIES.map((rarity): [string, string] => [rarity, RARITY_LABEL[rarity]])]}
				onPick={(value) => set({ rarity: value as Rarity | "all" })}
			/>
			<Pick
				label="Phe"
				value={filter.faction}
				options={[["all", "Tất cả"], ...(factions ?? []).map((faction): [string, string] => [faction.id, faction.label]), ["none", MERCENARY_LABEL]]}
				onPick={(value) => set({ faction: value })}
			/>
			<Pick label="Art" value={filter.art} options={TRI("Có art", "Thiếu art")} onPick={(value) => set({ art: value as Tri })} />
			<Pick label="Hiệu ứng" value={filter.effect} options={TRI("Có hiệu ứng", "Thiếu hiệu ứng")} onPick={(value) => set({ effect: value as Tri })} />
			<Pick
				label="Token"
				value={filter.token}
				options={[
					["hide", "Ẩn token"],
					["only", "Chỉ token"],
					["all", "Tất cả"],
				]}
				onPick={(value) => set({ token: value as CatalogFilter["token"] })}
			/>
			<Pick label="Sở hữu" value={filter.owned} options={TRI("Đã có", "Chưa có")} disabled={collectionFailed} onPick={(value) => set({ owned: value as Tri })} />
			{collectionFailed && (
				<Text role="status" fontSize="xs" color="stat.atk">
					Không tải được bộ sưu tập
				</Text>
			)}
			<Text fontSize="sm" color="panel.muted">
				{shown} / {total} lá
			</Text>
		</Stack>
	);
}
