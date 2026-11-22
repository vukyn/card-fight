"use client";

import { useEffect, useState, type ReactNode } from "react";
import { Box, Button, Flex, Heading, HStack, Kbd, Stack, Text } from "@chakra-ui/react";
import { OddsTable, PackCardList, PackTile } from "@/components/shop";
import { getCards, getPacks } from "@/apis";
import type { CardInfo, PackInfo } from "@/types";

export interface ShopPageApi {
	getPacks: () => Promise<PackInfo[]>;
	/** The card catalogue, for names; when absent or failing, cards show their ids. */
	getCards?: () => Promise<Record<string, CardInfo>>;
}

export interface ShopPageProps {
	/** Back to the start screen (`Về shop`, or `Esc`). */
	onBack: () => void;
	/**
	 * The opening of the selected pack, shown after `Mở gói`; `back` returns to the shop.
	 * Absent: a placeholder is shown instead.
	 */
	renderOpening?: (pack: PackInfo, back: () => void) => ReactNode;
	/** Swapped for a fake in stories. */
	api?: ShopPageApi;
}

const REAL_API: ShopPageApi = { getPacks, getCards };

const message = (error: unknown) => (error instanceof Error ? error.message : String(error));

type Load = { state: "loading" } | { state: "error"; message: string } | { state: "ready"; packs: PackInfo[] };

/** The shop: one tile per pack; the selected pack shows its published odds, its cards and `Mở gói`. */
export function ShopPage({ onBack, renderOpening, api = REAL_API }: ShopPageProps) {
	const [load, setLoad] = useState<Load>({ state: "loading" });
	const [attempt, setAttempt] = useState(0);
	const [selectedId, setSelectedId] = useState<string>();
	const [opening, setOpening] = useState(false);
	const [names, setNames] = useState<Record<string, string>>({});

	useEffect(() => {
		let alive = true;
		api.getCards?.().then(
			(catalogue) => alive && setNames(Object.fromEntries(Object.values(catalogue).map((card) => [card.id, card.name]))),
			() => undefined,
		);
		return () => {
			alive = false;
		};
	}, [api]);

	useEffect(() => {
		let alive = true;
		api.getPacks().then(
			(packs) => alive && setLoad({ state: "ready", packs }),
			(failure) => alive && setLoad({ state: "error", message: message(failure) }),
		);
		return () => {
			alive = false;
		};
	}, [api, attempt]);

	const packs = load.state === "ready" ? load.packs : [];
	const selected = packs.find((pack) => pack.id === selectedId) ?? packs[0];

	// Esc leaves the shop; while a pack is opening, the opening owns Esc.
	useEffect(() => {
		if (opening) return;
		const onKey = (event: KeyboardEvent) => {
			if (event.key === "Escape") onBack();
		};
		window.addEventListener("keydown", onKey);
		return () => window.removeEventListener("keydown", onKey);
	}, [opening, onBack]);

	if (opening && selected) {
		const back = () => setOpening(false);
		if (renderOpening) return <>{renderOpening(selected, back)}</>;
		return (
			<Flex as="main" aria-label="Mở gói" minH="100dvh" direction="column" align="center" justify="center" gap="4" color="panel.fg">
				<Text>Đang mở {selected.name}…</Text>
				<Button onClick={back}>Quay lại gói</Button>
			</Flex>
		);
	}

	return (
		<Flex as="main" aria-label="Cửa hàng" minH="100dvh" justify="center" px="4" py="8" color="panel.fg">
			<Stack gap="6" w="full" maxW="4xl">
				<HStack justify="space-between">
					<Heading as="h1" size="2xl" fontWeight="800">
						Cửa hàng
					</Heading>
					<Button variant="outline" onClick={onBack}>
						Về shop
					</Button>
				</HStack>

				{load.state === "loading" && (
					<Text role="status" color="panel.muted">
						Đang tải gói bài…
					</Text>
				)}
				{load.state === "error" && (
					<Box role="alert" px="3" py="2" rounded="md" borderWidth="1px" borderColor="stat.atk" bg="blackAlpha.400">
						<Text fontSize="sm" color="stat.atk" fontWeight="600">
							Không tải được gói bài
						</Text>
						<Text fontSize="sm" mb="2">
							{load.message}
						</Text>
						<Button size="sm" onClick={() => {
							setLoad({ state: "loading" });
							setAttempt((count) => count + 1);
						}}>
							Thử lại
						</Button>
					</Box>
				)}
				{load.state === "ready" && packs.length === 0 && <Text color="panel.muted">Chưa có gói bài nào.</Text>}

				{selected && (
					<>
						<HStack gap="4" wrap="wrap" role="group" aria-label="Các gói bài">
							{packs.map((pack) => (
								<PackTile key={pack.id} pack={pack} selected={pack.id === selected.id} onSelect={() => setSelectedId(pack.id)} />
							))}
						</HStack>

						<Stack gap="4" p="5" rounded="xl" bg="panel.bg" borderWidth="1px" borderColor="table.zoneLine">
							<Heading as="h2" size="lg">
								{selected.name}
							</Heading>
							<Text fontSize="sm" color="panel.muted">
								{selected.series.name} ({selected.series.code}) · {selected.size} lá mỗi gói
							</Text>
							<Flex gap="8" wrap="wrap">
								<Box flex="1" minW="56">
									<OddsTable pack={selected} />
								</Box>
								<Box flex="1" minW="56">
									<PackCardList cards={selected.cards} names={names} />
								</Box>
							</Flex>
							<Button alignSelf="start" size="lg" bg="cursor.ring" color="cursor.ink" fontWeight="700" _hover={{ bg: "cursor.ring" }} onClick={() => setOpening(true)}>
								Mở gói
							</Button>
						</Stack>
					</>
				)}

				<Text fontSize="xs" color="panel.muted">
					<Kbd size="sm">Tab</Kbd> chọn · <Kbd size="sm">Enter</Kbd> xác nhận · <Kbd size="sm">Esc</Kbd> về màn hình chính
				</Text>
			</Stack>
		</Flex>
	);
}
