import { Box, Flex, Text, VisuallyHidden } from "@chakra-ui/react";
import { useTranslation } from "react-i18next";
import { useSettings } from "@/hooks";
import type { Faction, Keyword, Unit } from "@/types";
import { CARD_BOX, CardFace } from "@/components/card";
import { EFFECT_MS } from "@/consts";
import { attackLockNote, cardLabel, keywordLabel, effectiveUndying, negatedNote, unitBonus, unitDefBonus, type CardArtResult } from "@/utils";
import { CounterPills } from "./CounterPills";
import { EquipMark } from "./EquipMark";
import { ZONE_SIZE } from "./zone";

export interface FieldZoneProps {
	/** 0-based slot index; shown 1-based in the accessible name. */
	index: number;
	unit?: Unit;
	/** Printing, art and rarity of the unit's card, from `cardArt`. */
	art?: CardArtResult;
	cursor?: boolean;
	target?: boolean;
	used?: boolean;
	/** The unit has no legal action; drawn dimmed unless it is the cursor, a target or used. */
	dimmed?: boolean;
	/** The unit was just summoned: it fades in as its flying copy lands (`EffectsLayer`). */
	arriving?: boolean;
	/** Bất tử just saved this unit in this step: its shield flashes, or breaks and fades when that was the last save. */
	protecting?: boolean;
	/** An equip just kept this unit from an effect destroy in this step: its ward shield flashes (EFX-055). */
	warding?: boolean;
	/** An empty slot the summon being placed may land in (the slot step of the keyboard). */
	pickable?: boolean;
	/** The summon being placed gives this unit up: `offered` may be toggled, `chosen` is picked. */
	sacrifice?: "offered" | "chosen";
	/** Equip spells attached to this unit: their Phép/Bẫy zone (the badge both carry) and name. */
	equips?: { zone: number; name: string; opp?: boolean }[];
	/** The equip spell being cast may go on this unit (the target step of the keyboard). */
	equipTarget?: boolean;
	/** Name of the other side's continuous spell that locks this side's attacks (RUL-015, EFX-046); the unit shows "Bị trói". */
	sideLock?: string;
	/** The served keyword catalogue (the shield note names Undying), localized by the page. */
	keywords?: Keyword[];
	/** The served faction catalogue (an equip lock names a faction), localized by the page. */
	factions?: Faction[];
	/** Which row the zone sits in; a foreign unit (RUL-021) names its owner as the other side. */
	fieldOwner?: "me" | "opponent";
}

/**
 * The Bất tử shield over a slot: a flame-orange ring and glow around the zone plus a small shield
 * badge in its corner. Shown while the unit still has a save this turn; gone once spent, so a
 * slot without it reads "this one can be destroyed now". At rest it is static. A save in this step
 * plays `motion`: `flash` (a save is left) flares it once; `break` (the last save was just spent)
 * flares it, then swells and fades it out, so the shield leaves visibly. The caller passes no
 * motion under reduced motion (`protectingIdxs` is empty then).
 */
function Shield({ motion }: { motion?: "flash" | "break" }) {
	const breaking = motion === "break";
	return (
		<Box
			aria-hidden
			position="absolute"
			inset="0"
			pointerEvents="none"
			zIndex="1"
			{...(breaking ? { "data-shield-breaking": true } : { "data-shield": true })}
			{...(motion && {
				animationName: breaking ? "shieldBreak" : "shieldFlash",
				animationDuration: `${breaking ? 2 * EFFECT_MS : EFFECT_MS}ms`,
				animationTimingFunction: "ease-out",
				animationFillMode: "forwards",
			})}
		>
			<Box
				position="absolute"
				inset="-3px"
				rounded="xl"
				borderWidth="2px"
				borderColor="keyword.undying.textOnDark"
				boxShadow="0 0 14px {colors.keyword.undying.textOnDark}, inset 0 0 10px {colors.keyword.undying.textOnDark}"
				opacity={0.85}
				pointerEvents="none"
				zIndex="1"
			/>
			<Flex
				aria-hidden
				position="absolute"
				top="-8px"
				right="-8px"
				w="22px"
				h="22px"
				rounded="full"
				align="center"
				justify="center"
				bg="keyword.undying.text"
				borderWidth="1.5px"
				borderColor="keyword.undying.textOnDark"
				color="keyword.undying.textOnDark"
				boxShadow="0 0 8px {colors.keyword.undying.textOnDark}"
				pointerEvents="none"
				zIndex="2"
			>
				<svg width="12" height="12" viewBox="0 0 24 24" fill="currentColor">
					<path d="M12 2 4 5v6c0 5 3.4 9.7 8 11 4.6-1.3 8-6 8-11V5l-8-3z" />
				</svg>
			</Flex>
		</Box>
	);
}

/**
 * The Arcane Ward shield over a slot (EFX-055), beside Bất tử's: an azure ring just outside the
 * orange one and a hexagon badge in the opposite (top-left) corner, so both read at once. Shown while
 * an attached equip keeps the unit from effect destroys; a ward save in this step (`flash`) flares it
 * once, like Bất tử's flash. It never breaks: it leaves with the equip.
 */
function WardShield({ flash }: { flash: boolean }) {
	return (
		<Box
			aria-hidden
			position="absolute"
			inset="0"
			pointerEvents="none"
			zIndex="1"
			data-ward-shield
			{...(flash && {
				"data-ward-flash": true,
				animationName: "shieldFlash",
				animationDuration: `${EFFECT_MS}ms`,
				animationTimingFunction: "ease-out",
				animationFillMode: "forwards",
			})}
		>
			<Box
				position="absolute"
				inset="-6px"
				rounded="xl"
				borderWidth="2px"
				borderStyle="dashed"
				borderColor="ward.ring"
				boxShadow="0 0 14px {colors.ward.ring}"
				opacity={0.85}
				pointerEvents="none"
			/>
			<Flex
				position="absolute"
				top="-8px"
				left="-8px"
				w="22px"
				h="22px"
				rounded="full"
				align="center"
				justify="center"
				bg="ward.badge"
				borderWidth="1.5px"
				borderColor="ward.ring"
				color="ward.ring"
				boxShadow="0 0 8px {colors.ward.ring}"
				pointerEvents="none"
				zIndex="2"
			>
				<svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5">
					<path d="M12 2 21 7v10l-9 5-9-5V7z" />
				</svg>
			</Flex>
		</Box>
	);
}

/**
 * One monster slot. The slot is square and as wide as a card is tall, so a
 * defense card lying sideways fits inside it and never reaches its neighbour.
 */
export function FieldZone({ index, unit, art, cursor = false, target = false, used = false, dimmed = false, arriving = false, protecting = false, warding = false, pickable = false, sacrifice, equips = [], equipTarget = false, keywords, factions, sideLock, fieldOwner }: FieldZoneProps) {
	const { t } = useTranslation();
	const textLang = useSettings().settings.cardTextLang;
	const parts = [t("duel.board.slot", { slot: index + 1 }), unit ? cardLabel(unit.card, unit.stance, unitBonus(unit), unitDefBonus(unit), t) : t("duel.board.empty")];
	if (unit?.counters?.length) parts.push(unit.counters.map((counter) => `${counter.label} ${counter.count}`).join(", "));
	if (unit?.extra_attacks) parts.push(t("pills.extraAttacks", { count: unit.extra_attacks }));
	// Worded so it holds in both turns the lock covers: the caster's (ends after the owner's next turn) and the owner's (ends with it).
	if (unit?.attack_lock_while) parts.push(attackLockNote(unit, t, factions) ?? "");
	else if (unit?.attack_locked) parts.push(t("duel.board.locked"));
	if (unit && sideLock) parts.push(sideLock);
	const locked = unit !== undefined && (unit.attack_locked === true || sideLock !== undefined);
	const immune = unit?.effect_immune === true;
	const asleep = unit?.attack_asleep === true;
	const negated = unit?.negated === true;
	const foreignLabel = unit?.foreign ? t(fieldOwner === "opponent" ? "duel.board.foreignMine" : "duel.board.foreignOpponent") : undefined;
	if (foreignLabel) parts.push(t(fieldOwner === "opponent" ? "duel.board.foreignOnOpponent" : "duel.board.foreignOnMine"));
	const material = unit?.material;
	if (material) parts.push(t("duel.board.material", { name: material.name }));
	if (asleep) parts.push(t("duel.board.asleep"));
	if (immune) parts.push(t("duel.board.immune"));
	if (negated) parts.push(negatedNote(t));
	const attached = unit ? equips : [];
	if (attached.length > 0) parts.push(t("duel.board.equips", { names: attached.map((equip) => (equip.opp ? t("duel.board.equipOther", { name: equip.name }) : equip.name)).join(", ") }));
	// Bất tử with a save left this turn: it cannot be destroyed in battle yet. Read from the view only.
	const shielded = unit !== undefined && effectiveUndying(unit) > (unit.undying_used ?? 0);
	if (shielded) parts.push(t("duel.board.shielded", { undying: keywordLabel("undying", keywords, textLang) }));
	if (unit && used) parts.push(t("duel.board.used"));
	if (target) parts.push(t("duel.board.target"));
	const open = pickable && !unit;
	if (open) parts.push(t("duel.board.slotPick"));
	if (sacrifice === "chosen") parts.push(t("duel.board.sacrificeChosen", { sacrifice: keywordLabel("sacrifice", keywords, textLang).toLowerCase() }));
	else if (sacrifice === "offered") parts.push(t("duel.board.sacrificeOffered", { sacrifice: keywordLabel("sacrifice", keywords, textLang).toLowerCase() }));
	const lit = equipTarget && unit !== undefined;
	if (lit) parts.push(t("duel.board.equipTarget"));
	const inactive = unit !== undefined && dimmed && !cursor && !target && !used && !lit;

	return (
		<Flex
			role="listitem"
			aria-current={cursor ? "true" : undefined}
			aria-disabled={inactive ? "true" : undefined}
			data-zone={index}
			data-target={target || undefined}
			data-pickable={open || undefined}
			data-sacrifice={sacrifice}
			data-equip-target={lit || undefined}
			position="relative"
			flexShrink={0}
			align="center"
			justify="center"
			w={`${ZONE_SIZE}px`}
			h={`${ZONE_SIZE}px`}
			rounded="lg"
			bg={open ? "whiteAlpha.100" : "blackAlpha.300"}
			borderWidth="1.5px"
			borderStyle="dashed"
			borderColor={target || sacrifice === "chosen" ? "stat.atk" : open || sacrifice === "offered" || lit ? "cursor.ring" : unit ? "transparent" : "table.zoneLine"}
			boxShadow={
				target || sacrifice === "chosen"
					? "0 0 0 2px {colors.stat.atk}, 0 0 16px {colors.stat.atk}"
					: open || sacrifice === "offered" || lit
						? "0 0 12px {colors.cursor.ring}"
						: undefined
			}
			// Empty slot under the cursor (the summon slot step) still shows the ring.
			{...(cursor &&
				!unit && { outline: "3px solid", outlineColor: "cursor.ring", outlineOffset: "2px" })}
		>
			<VisuallyHidden>{parts.join(", ")}</VisuallyHidden>
			{unit && (unit.counters?.length || unit.extra_attacks || locked || immune || asleep || material || foreignLabel || negated) ? (
				// Never over the stats row: an attack card (112 tall) takes the zone, so the pills sit over the top of its art;
				// a defense card is turned sideways and leaves a band under it. The name above already says them: sight only.
				<Box
					aria-hidden
					position="absolute"
					{...(unit.stance === "defense" ? { bottom: "1" } : { top: "6" })}
					left="0"
					right="0"
					px="1"
					zIndex="1"
					pointerEvents="none"
				>
					<CounterPills counters={unit.counters} extraAttacks={unit.extra_attacks} attackLocked={locked} effectImmune={immune} asleep={asleep} merged={material !== undefined} foreign={foreignLabel} negated={negated} compact />
				</Box>
			) : null}
			{attached.length > 0 && (
				// The badge the equip's own zone carries, so the two read as linked; under the card's corner, clear of the shield.
				<Flex aria-hidden position="absolute" bottom="-8px" left="-8px" gap="1" zIndex="2" pointerEvents="none">
					{attached.map((equip) => (
						<EquipMark key={`${equip.opp ? "o" : "m"}${equip.zone}`} zone={equip.zone} />
					))}
				</Flex>
			)}
			{shielded ? <Shield motion={protecting ? "flash" : undefined} /> : unit && protecting ? <Shield motion="break" /> : null}
			{immune && <WardShield flash={warding} />}
			{material && (
				// The second card lies under the top: its edge peeks out behind the card's right and bottom sides.
				<Box
					aria-hidden
					data-material={material.id}
					position="absolute"
					w={`${CARD_BOX.board.w}px`}
					h={`${CARD_BOX.board.h}px`}
					rounded="md"
					bg="blackAlpha.700"
					borderWidth="2px"
					borderColor="counter.merged.fg"
					transform="translate(7px, 6px)"
					pointerEvents="none"
				/>
			)}
			{unit ? (
				<Box
					aria-hidden
					data-arriving={arriving || undefined}
					{...(arriving && { animationName: "boardLand", animationDuration: `${EFFECT_MS}ms`, animationTimingFunction: "ease-out" })}
				>
					<CardFace
						card={unit.card}
						image={art?.image} focusY={art?.focusY}
						style={art?.style ?? "normal"}
						rarity={art?.info?.rarity}
						size="board"
						atkBonus={unitBonus(unit)}
						defBonus={unitDefBonus(unit)}
						stance={unit.stance}
						state={cursor ? "cursor" : used ? "used" : inactive ? "dimmed" : "idle"}
					/>
				</Box>
			) : (
				<Text aria-hidden fontSize="xs" color={open ? "cursor.ring" : "panel.muted"} fontWeight={open ? "700" : undefined} letterSpacing="wide">
					{open ? t("duel.board.slot", { slot: index + 1 }) : t("duel.board.empty")}
				</Text>
			)}
		</Flex>
	);
}
