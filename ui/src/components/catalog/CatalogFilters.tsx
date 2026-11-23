import type { RefObject } from "react";
import { Input, NativeSelect, Stack, Text } from "@chakra-ui/react";
import type { Rarity } from "@/types";
import { RARITY_LABEL, type CatalogFilter, type Tri } from "@/utils";

export interface CatalogFiltersProps {
	filter: CatalogFilter;
	onChange(filter: CatalogFilter): void;
	total: number;
	shown: number;
	searchRef: RefObject<HTMLInputElement | null>;
}

const RARITIES = Object.keys(RARITY_LABEL) as Rarity[];

function Pick({ label, value, options, onPick }: { label: string; value: string; options: [string, string][]; onPick(value: string): void }) {
	return (
		<Stack gap="1">
			<Text as="span" fontSize="xs" fontWeight="600" color="panel.muted">
				{label}
			</Text>
			<NativeSelect.Root size="sm" w="full">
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

/** Search plus rarity / art / effect / token filters and the `N / M lá` count, stacked in one column. */
export function CatalogFilters({ filter, onChange, total, shown, searchRef }: CatalogFiltersProps) {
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
			<Text fontSize="sm" color="panel.muted">
				{shown} / {total} lá
			</Text>
		</Stack>
	);
}
