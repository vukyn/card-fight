"use client";

import { useRef } from "react";
import { useTranslation } from "react-i18next";
import { Dialog, HStack, IconButton, Kbd, Portal, Tabs, Text } from "@chakra-ui/react";
import { LuX } from "react-icons/lu";
import type { CardInfo, PackInfo, Rarity } from "@/types";
import { localName, type Lang } from "@/utils";
import { OddsTable } from "./OddsTable";
import { PackCardList } from "./PackCardList";

const RARITIES: Rarity[] = ["common", "rare", "epic", "legendary"];

export interface PackDetailDialogProps {
	pack: PackInfo;
	open: boolean;
	onClose(): void;
	/** Card names by id, for the card list; a card missing here shows its id. */
	names?: Record<string, string>;
	/** The card catalogue, for the face shown when a listed card is hovered or focused. */
	catalog?: Record<string, CardInfo>;
}

/**
 * A pack's details, kept off the shop screen: its published odds and every card it can hold, in two
 * tabs (←/→ on the tab list switch them; ↑/↓ and PageUp/PageDown scroll it). Esc, `I` or the close button closes it.
 */
export function PackDetailDialog({ pack, open, onClose, names, catalog }: PackDetailDialogProps) {
	const { t, i18n } = useTranslation();
	const body = useRef<HTMLDivElement>(null);
	const total = RARITIES.reduce((sum, rarity) => sum + (pack.cards[rarity]?.length ?? 0), 0);
	return (
		<Dialog.Root open={open} placement="center" lazyMount unmountOnExit scrollBehavior="inside" onOpenChange={(details) => !details.open && onClose()}>
			<Portal>
				<Dialog.Backdrop />
				<Dialog.Positioner>
					<Dialog.Content
						data-pack-detail
						bg="panel.bg"
						color="panel.fg"
						borderWidth="1px"
						borderColor="table.zoneLine"
						rounded="2xl"
						maxW="3xl"
						onKeyDown={(event) => {
							// `I` closes as it opened; the tabs keep their own ←/→.
							if ((event.key === "i" || event.key === "I") && !event.repeat) {
								event.preventDefault();
								onClose();
								return;
							}
							// ↑/↓ and PageUp/PageDown scroll the body (the card list is long) wherever focus sits in the dialog.
							const step = { ArrowUp: -60, ArrowDown: 60, PageUp: -0.9, PageDown: 0.9 }[event.key];
							if (step !== undefined && body.current) {
								event.preventDefault();
								const by = Math.abs(step) < 1 ? step * body.current.clientHeight : step;
								body.current.scrollBy({ top: by, behavior: "smooth" });
							}
						}}
					>
						<Dialog.Header>
							<HStack justify="space-between" w="full" align="start" gap="4">
								<Dialog.Title fontSize="xl" fontWeight="800">
									{localName(pack, i18n.language as Lang)}
								</Dialog.Title>
								<Dialog.CloseTrigger asChild position="static">
									<IconButton aria-label={t("common.close")} variant="ghost" size="sm" color="panel.muted" _hover={{ color: "panel.fg", bg: "whiteAlpha.100" }}>
										<LuX />
									</IconButton>
								</Dialog.CloseTrigger>
							</HStack>
						</Dialog.Header>
						<Dialog.Body ref={body}>
							<Text fontSize="sm" color="panel.muted" mb="4">
								{pack.series.name} ({pack.series.code}) · {t("shop.perPack", { size: pack.size })} · {pack.price} {t("shop.gold")}
							</Text>
							<Tabs.Root defaultValue="odds" variant="enclosed" lazyMount>
								<Tabs.List aria-label={t("shop.dialog.ariaLabel")}>
									<Tabs.Trigger value="odds">{t("shop.odds.title")}</Tabs.Trigger>
									<Tabs.Trigger value="cards">{t("shop.dialog.cardsTab", { total })}</Tabs.Trigger>
								</Tabs.List>
								<Tabs.Content value="odds">
									<OddsTable pack={pack} />
								</Tabs.Content>
								<Tabs.Content value="cards">
									<PackCardList cards={pack.cards} names={names} catalog={catalog} />
								</Tabs.Content>
							</Tabs.Root>
						</Dialog.Body>
						<Dialog.Footer justifyContent="flex-start">
							<Text fontSize="xs" color="panel.muted">
								<Kbd size="sm">←</Kbd> <Kbd size="sm">→</Kbd> {t("shop.dialog.keyTab")} · <Kbd size="sm">↑</Kbd> <Kbd size="sm">↓</Kbd> {t("shop.dialog.keyScroll")} · <Kbd size="sm">Esc</Kbd> {t("shop.dialog.keyOr")} <Kbd size="sm">I</Kbd> {t("shop.dialog.keyClose")}
							</Text>
						</Dialog.Footer>
					</Dialog.Content>
				</Dialog.Positioner>
			</Portal>
		</Dialog.Root>
	);
}
