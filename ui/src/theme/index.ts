import { createSystem, defaultConfig, defineConfig } from "@chakra-ui/react";

/*
 * card-fight theme — a dark-only duel table: green felt, a gold cursor ring,
 * red ATK / blue DEF stat colours, and five card printings (normal is the
 * default; its serif face is system Georgia).
 *
 * ⚠️ Chakra v3 drops an unknown token SILENTLY — `bg="table.feltt"` is an
 * invisible wrong colour, never an error. `Theme.stories.tsx` asserts the
 * computed colour of every semantic token below; add a new token there too.
 */
const config = defineConfig({
	globalCss: {
		body: { fontFamily: "body" },
	},
	theme: {
		/*
		 * Board effects (EffectsLayer). ⚠️ Keyframes written inline in a style prop are dropped
		 * silently; they must live here. `boardFly` moves by `--fly-x` / `--fly-y`, set on the
		 * element. EffectsLayer.stories asserts each one really runs.
		 */
		keyframes: {
			// Foil card sheen: slides a wide rainbow band across the art window. Reduced motion parks it (FoilFace).
			foilSheen: {
				from: { backgroundPosition: "0% 50%" },
				to: { backgroundPosition: "100% 50%" },
			},
			// Shop: the selected pack bobs gently on the shelf (PackShelf). Reduced motion drops it.
			packBob: {
				"0%, 100%": { transform: "translateY(0)" },
				"50%": { transform: "translateY(-6px)" },
			},
			/*
			 * Pack opening (PackOpening, RevealCard, TornPack). PackOpening.stories asserts each one runs
			 * in its step, and that under reduced motion every one of them is swapped for `fadeIn`.
			 * `cardDeal` starts at `--deal-x`, `packTear` drifts by `--tear-dir` (-1 left half, 1 right),
			 * `rarityGlow` pulses in `--glow` (the rarity's colour).
			 */
			fadeIn: {
				from: { opacity: "0" },
				to: { opacity: "1" },
			},
			// A spell leaving its zone under reduced motion: the zone's highlight fades away in place.
			fadeOut: {
				from: { opacity: "1" },
				to: { opacity: "0" },
			},
			packZoom: {
				from: { transform: "translateY(48px) scale(0.55)", opacity: "0" },
				"70%": { transform: "translateY(-4px) scale(1.04)", opacity: "1" },
				to: { transform: "translateY(0) scale(1)", opacity: "1" },
			},
			packTear: {
				from: { transform: "translate(0, 0) rotate(0deg)", opacity: "1" },
				"30%": { transform: "translate(calc(var(--tear-dir) * 6px), -4px) rotate(calc(var(--tear-dir) * 3deg))", opacity: "1" },
				to: { transform: "translate(calc(var(--tear-dir) * 90px), 36px) rotate(calc(var(--tear-dir) * 18deg))", opacity: "0" },
			},
			cardDeal: {
				from: { transform: "translate(var(--deal-x), -160px) scale(0.5) rotate(-10deg)", opacity: "0" },
				"20%": { opacity: "1" },
				to: { transform: "translate(0, 0) scale(1) rotate(0deg)", opacity: "1" },
			},
			rarityGlow: {
				"0%, 100%": { boxShadow: "0 0 6px 1px var(--glow)" },
				"50%": { boxShadow: "0 0 22px 7px var(--glow)" },
			},
			cardFlip: {
				from: { transform: "rotateY(180deg)" },
				to: { transform: "rotateY(0deg)" },
			},
			// Builds up: small tremors first, the widest swings just before the flash.
			legendaryShake: {
				"0%, 100%": { transform: "translate(0, 0) rotate(0deg)" },
				"8%": { transform: "translate(-1px, 0) rotate(-1deg)" },
				"16%": { transform: "translate(1px, 0) rotate(1deg)" },
				"24%": { transform: "translate(-2px, 1px) rotate(-1deg)" },
				"32%": { transform: "translate(2px, -1px) rotate(1deg)" },
				"40%": { transform: "translate(-3px, 1px) rotate(-2deg)" },
				"48%": { transform: "translate(3px, -1px) rotate(2deg)" },
				"56%": { transform: "translate(-4px, 0) rotate(-3deg)" },
				"64%": { transform: "translate(4px, 1px) rotate(3deg)" },
				"72%": { transform: "translate(-5px, -1px) rotate(-3deg)" },
				"80%": { transform: "translate(5px, 1px) rotate(3deg)" },
				"88%": { transform: "translate(-3px, 0) rotate(-2deg)" },
				"94%": { transform: "translate(2px, 0) rotate(1deg)" },
			},
			flashBurst: {
				from: { transform: "scale(0.4)", opacity: "0" },
				"35%": { transform: "scale(1.1)", opacity: "1" },
				to: { transform: "scale(1.8)", opacity: "0" },
			},
			printingFlash: {
				from: { backgroundPosition: "130% 0", opacity: "0" },
				"30%": { opacity: "0.9" },
				to: { backgroundPosition: "-30% 0", opacity: "0" },
			},
			overviewSettle: {
				from: { transform: "translateY(-18px) scale(0.9)", opacity: "0.6" },
				to: { transform: "translateY(0) scale(1)", opacity: "1" },
			},
			packFlyIn: {
				from: { transform: "translate(-70vw, -20vh) rotate(-28deg) scale(0.6)", opacity: "0" },
				"60%": { opacity: "1" },
				to: { transform: "translate(0, 0) rotate(0deg) scale(1)", opacity: "1" },
			},
			boardShake: {
				"0%, 100%": { transform: "translateX(0)" },
				"20%": { transform: "translateX(-6px)" },
				"40%": { transform: "translateX(6px)" },
				"60%": { transform: "translateX(-4px)" },
				"80%": { transform: "translateX(4px)" },
			},
			boardRise: {
				from: { transform: "translate(-50%, 0)", opacity: "1" },
				to: { transform: "translate(-50%, -32px)", opacity: "0" },
			},
			boardFly: {
				from: { transform: "translate(0, 0) scale(1)", opacity: "1" },
				"70%": { opacity: "1" },
				to: { transform: "translate(var(--fly-x), var(--fly-y)) scale(0.85)", opacity: "0" },
			},
			// A summoned card's copy: reaches its slot at 80 %, then fades into the card there.
			boardSummon: {
				from: { transform: "translate(0, 0)", opacity: "1" },
				"80%": { transform: "translate(var(--fly-x), var(--fly-y))", opacity: "1" },
				to: { transform: "translate(var(--fly-x), var(--fly-y))", opacity: "0" },
			},
			// The summoned card in its slot, showing as the copy lands on it.
			boardLand: {
				"0%, 80%": { opacity: "0" },
				to: { opacity: "1" },
			},
			// Bất tử save with a save left: the shield flares once and settles (FieldZone).
			shieldFlash: {
				"0%, 100%": { transform: "scale(1)", opacity: "0.85" },
				"40%": { transform: "scale(1.08)", opacity: "1" },
			},
			// Bất tử's last save spent: the shield flares, then swells and fades away (FieldZone).
			shieldBreak: {
				"0%": { transform: "scale(1)", opacity: "0.85" },
				"30%": { transform: "scale(1.08)", opacity: "1" },
				to: { transform: "scale(1.3)", opacity: "0" },
			},
			// Deck shuffle (EffectsLayer): one card-back half slides out by `--side` (-1 left, 1
			// right) and back over the pile, twice. Reduced motion swaps it for `fadeIn`.
			deckShuffle: {
				"0%, 50%, 100%": { transform: "translateX(0) rotate(0deg)" },
				"25%, 75%": { transform: "translateX(calc(var(--side) * 55%)) rotate(calc(var(--side) * 6deg))" },
			},
			// Coin toss (CoinToss): spins on its vertical axis and lands on `--land` (0deg = "Bạn"
			// face, 180deg = "Claude" face). Reduced motion swaps it for `fadeIn`.
			coinFlip: {
				from: { transform: "rotateY(0deg) translateY(0)" },
				"50%": { transform: "rotateY(calc(900deg + var(--land) / 2)) translateY(-40px)" },
				to: { transform: "rotateY(calc(1800deg + var(--land))) translateY(0)" },
			},
		},
		tokens: {
			fonts: {
				heading: { value: "'Be Vietnam Pro', system-ui, sans-serif" },
				body: { value: "'Be Vietnam Pro', system-ui, sans-serif" },
				// Card text on the normal (parchment) printing. Bundled Noto Serif first: Windows' Georgia
				// has no precomposed Vietnamese letters with two marks and splits them apart.
				parchment: { value: "'Noto Serif', Georgia, 'Times New Roman', serif" },
			},
		},
		semanticTokens: {
			colors: {
				table: {
					felt: { value: "#14301f" },
					feltEdge: { value: "#0b1d13" },
					zoneLine: { value: "#4f7a5f" },
				},
				cursor: {
					ring: { value: "#ffd23f" },
					// Text on a cursor-gold fill (current phase, focused menu row).
					ink: { value: "#1f1a0a" },
				},
				// Overlay arrow of a replayed attack.
				replay: {
					arrow: { value: "#ff6b4a" },
				},
				// Status dot of a running agent.
				agent: {
					running: { value: "#4ade80" },
				},
				// Counter pills on a board unit: white-ish text on a deep fill, one hue per kind.
				counter: {
					growth: { bg: { value: "#14532d" }, fg: { value: "#bbf7d0" } },
					good: { bg: { value: "#854d0e" }, fg: { value: "#fef3c7" } },
					evil: { bg: { value: "#581c87" }, fg: { value: "#f3e8ff" } },
					// "+N lượt đánh": extra attacks this turn, not a counter kind.
					extra: { bg: { value: "#155e75" }, fg: { value: "#cffafe" } },
					// "Bị trói": the attack lock (EFX-046), not a counter kind; the Phe Rừng hue (`faction.forest.text`).
					locked: { bg: { value: "#0b5f59" }, fg: { value: "#ccfbf1" } },
					// "Miễn phá": an equip keeps the unit from effect destroys (EFX-055); the azure spell tone.
					immune: { bg: { value: "#1e3a8a" }, fg: { value: "#dbeafe" } },
					// "Đang ngủ": the unit's attack condition is unmet (EFX-072); a night lilac.
					asleep: { bg: { value: "#4c1d95" }, fg: { value: "#ede9fe" } },
					// "Khắc nhập": the unit holds a material card (RUL-022); a bamboo green.
					merged: { bg: { value: "#3f6212" }, fg: { value: "#ecfccb" } },
					// "Của đối thủ" / "Của bạn": the unit is owned by the other player (RUL-021); a muted violet.
					foreign: { bg: { value: "#5b3a8c" }, fg: { value: "#f3ecff" } },
					// "Bị vô hiệu": the unit's effects and keywords are off (EFX-080); a muted slate.
					negated: { bg: { value: "#3f3f46" }, fg: { value: "#f4f4f5" } },
					ward: { bg: { value: "#134e4a" }, fg: { value: "#ccfbf1" } },
				},
				// The Mực nước marker on the table (RUL-020): a deep sea fill with sky-blue pips, lit up to the level.
				water: {
					bg: { value: "#0c4a6e" },
					fg: { value: "#e0f2fe" },
					pipOn: { value: "#7dd3fc" },
					pipOff: { value: "#075985" },
				},
				// The Arcane Ward shield around a slot (EFX-055): an azure ring outside Bất tử's orange one.
				ward: {
					ring: { value: "#60a5fa" },
					badge: { value: "#1e3a8a" },
				},
				stat: {
					atk: { value: "#ff7a7a" },
					def: { value: "#7ab8ff" },
					// HP gained: a `+N` over the HP box; clears 4.5:1 on felt (#14301f) and panel.bg.
					heal: { value: "#4ade80" },
					// A stat lowered by an opponent's equip (EFX-068): the "−N" pill's fill; white text on it clears 4.5:1.
					malus: { value: "#b91c1c" },
				},
					// Effect keyword text colours (no fill): `text` is for light faces (parchment, manga, colorless,
					// foil, token), `textOnDark` for the dark panel and the full-art scrim. Each keeps its hue and
					// clears 4.5:1 on every surface of its kind. Yellow and red are the owner's choice.
					keyword: {
						destroyed: { text: { value: "#783a00" }, textOnDark: { value: "#ffa94d" } },
						graveyard: { text: { value: "#52239a" }, textOnDark: { value: "#c9adff" } },
						presence: { text: { value: "#166534" }, textOnDark: { value: "#86efac" } },
						sacrifice: { text: { value: "#634c00" }, textOnDark: { value: "#f2c94c" } },
						blood: { text: { value: "#951f14" }, textOnDark: { value: "#ff8f80" } },
						self_destruct: { text: { value: "#3f4653" }, textOnDark: { value: "#c4cad4" } },
						taunt: { text: { value: "#1a4490" }, textOnDark: { value: "#8fb8ff" } },
						// Bay: sky blue, apart from the azure of cast and the cyan of attack.
						flying: { text: { value: "#3b5f8a" }, textOnDark: { value: "#b4cdea" } },
						kill: { text: { value: "#8f0f3f" }, textOnDark: { value: "#ff80b0" } },
						// Bất tử: phoenix flame orange; it also tints the field shield.
						undying: { text: { value: "#9a3412" }, textOnDark: { value: "#fb923c" } },
						// Thu hồi: tan, the colour of a card going back into the hand.
						recall: { text: { value: "#713f12" }, textOnDark: { value: "#e7b98a" } },
						// Khi hồi máu: sea green, the healing tone, a cooler mint than Hiện diện's leaf green.
						heal: { text: { value: "#047857" }, textOnDark: { value: "#6ee7b7" } },
						// Khi quái được gắn bị phá (EFX-048): muted moss, an equip's trigger, duller than Cuối lượt's lime.
						equip_destroyed: { text: { value: "#4a5a1c" }, textOnDark: { value: "#cddc8a" } },
						// Khi gắn (EFX-061): the equip's other trigger, a cooler pine green than Khi quái được gắn bị phá's moss.
						equip_attached: { text: { value: "#1f6a4c" }, textOnDark: { value: "#8ee3bf" } },
						attack: { text: { value: "#155e75" }, textOnDark: { value: "#67e8f9" } },
						turn_end: { text: { value: "#3f6212" }, textOnDark: { value: "#bef264" } },
						// Đầu lượt (EFX-050): dawn amber-orange, the start of the turn opposite Cuối lượt's lime; warmer than Trên sân's amber.
						turn_start: { text: { value: "#9a4a0a" }, textOnDark: { value: "#fdba74" } },
						// Đầu lượt của đối thủ (EFX-071): ember red, Đầu lượt's dawn turned against the other side.
						opp_turn_start: { text: { value: "#a12a12" }, textOnDark: { value: "#fca48a" } },
						// Đầu lượt của người điều khiển (EFX-077): molten crimson-orange, a dawn that burns whoever holds it.
						controller_turn_start: { text: { value: "#b3360b" }, textOnDark: { value: "#ffb37a" } },
						// Rời sân (RUL-021): slate violet, the quiet exit.
						leave: { text: { value: "#5b3a8c" }, textOnDark: { value: "#c9b0f2" } },
						// Khi quái của bạn bị phá (EFX-069): dusk maroon, the loss counted rather than answered.
						ally_destroyed: { text: { value: "#7a2e3b" }, textOnDark: { value: "#e8a3ae" } },
						per_turn: { text: { value: "#0a524c" }, textOnDark: { value: "#4fd1c5" } },
						from_graveyard: { text: { value: "#3730a3" }, textOnDark: { value: "#aab6ff" } },
						on_field: { text: { value: "#7a4a00" }, textOnDark: { value: "#f6c453" } },
						special_summon: { text: { value: "#86198f" }, textOnDark: { value: "#f0abfc" } },
						// Triệu hồi thường (EFX-043): steel blue, a quiet foil to the violet special summon.
						normal_summon: { text: { value: "#334e68" }, textOnDark: { value: "#9fb3c8" } },
						// Khi được Triệu hồi thường (EFX-039): goblin green-teal, near the steel blue of the summon it
						// follows yet clear of the emerald `presence` and the teal `per_turn`.
						summoned: { text: { value: "#2f6b3a" }, textOnDark: { value: "#8fd19e" } },
						// Kích hoạt (a spell's cast): azure, the Lá Phép tone (`card.spell`), well away from the
						// violet `graveyard` it used to sit beside.
						cast: { text: { value: "#075985" }, textOnDark: { value: "#5fb6f2" } },
						// Khi bị tấn công (a trap's trigger): magenta-rose, the Lá Bẫy tone (`card.trap`).
						attacked: { text: { value: "#9a1660" }, textOnDark: { value: "#f08cbc" } },
						// Khi đối thủ Triệu hồi thường (a trap's trigger, EFX-033): plum, a darker neighbour of the trap tone.
						opp_summon: { text: { value: "#7a1f6e" }, textOnDark: { value: "#e3a2da" } },
						opp_effect: { text: { value: "#4b2a7a" }, textOnDark: { value: "#c7b0ef" } },
						// Khi đối thủ kích hoạt hiệu ứng rút bài hoặc tìm bài (a trap's trigger, EFX-086): well-water indigo, a deeper
						// neighbour of `opp_effect`, which answers any effect where this one answers only a draw.
						opp_draw_effect: { text: { value: "#27306e" }, textOnDark: { value: "#a9b4f2" } },
						// Từ tay (RUL-030): moth-wing brown, an answer held in the hand rather than set on the field.
						from_hand: { text: { value: "#5c3d2e" }, textOnDark: { value: "#e4b9a0" } },
						// Khi đối thủ Triệu hồi ĐB (EFX-082): watchtower olive, a lookout on the opponent's side of the field.
						opp_special_summon: { text: { value: "#55661c" }, textOnDark: { value: "#cbe07f" } },
						// Khi quái của bạn bị phá trong chiến đấu (a trap's trigger, EFX-064): crimson-rose, the red end of the trap family.
						// Khi đối thủ Triệu hồi lá thứ 3 (a trap's trigger, EFX-078): comet indigo, a night-sky blue clear of the plum `opp_summon` and the violet `opp_effect`.
						opp_third_summon: { text: { value: "#2b3f9e" }, textOnDark: { value: "#a9b8f5" } },
						// Xuống theo quân (CRD-040): heavenly-army gold, a banner that follows its general down.
						follow_summon: { text: { value: "#7a5a00" }, textOnDark: { value: "#f0cf6a" } },
						ally_battle_destroyed: { text: { value: "#a32d3c" }, textOnDark: { value: "#f19aa5" } },
					},
					// Faction (Phe) text colours, same convention as `keyword` (the API names the pair). `textOnDark` is
					// what `FactionLine` uses on the dark panel; `text` is for light surfaces and is currently unused.
					// Hues far apart (red, lime, teal, blue, gold, orange); `textOnDark` clears 4.5:1 on the panel.
					faction: {
						dragon: { text: { value: "#9b1c1c" }, textOnDark: { value: "#ff8a8a" } },
						goblin: { text: { value: "#3f6212" }, textOnDark: { value: "#bef264" } },
						forest: { text: { value: "#0b5f59" }, textOnDark: { value: "#5eead4" } },
						knight: { text: { value: "#1d4ed8" }, textOnDark: { value: "#93c5fd" } },
						// Lạc Hồng (MYT, CRD-015): bronze-drum gold, apart from the four BAS hues.
						lac_hong: { text: { value: "#92400e" }, textOnDark: { value: "#fcd34d" } },
						// Tây Du (MYT, CRD-016): monk-robe red ochre (cà sa) on light, orange on dark.
						tay_du: { text: { value: "#b91c1c" }, textOnDark: { value: "#fb923c" } },
						// Cổ Tích (MYT, CRD-011): storybook rose.
						fairy_tale: { text: { value: "#be185d" }, textOnDark: { value: "#f9a8d4" } },
					},
					parchment: {
					bg: { value: "#f1e4c3" },
					edge: { value: "#8a6d3b" },
					ink: { value: "#2b2012" },
					// Name band and inner rim of the parchment frame.
					band: { value: "#e6d5ab" },
					rim: { value: "#e2cf9f" },
					// Stripes of the sunken pattern shown when a card has no art.
					pattern: { value: "#cfc4ab" },
					patternAlt: { value: "#ddd3bb" },
				},
				fullart: {
					frame: { value: "#2d3340" },
					// Chip fills: white text on them must clear 4.5:1 (axe runs at error level).
					atk: { value: "#c43d1a" },
					def: { value: "#1f6fbf" },
					pattern: { value: "#3b4a5e" },
					patternAlt: { value: "#334155" },
				},
				// Manga printing: ink on white paper, screentone dots behind the art.
				manga: {
					paper: { value: "#fbfbf8" },
					ink: { value: "#111111" },
					tone: { value: "#9a9a9a" },
				},
				// Frame tones per card type; a monster keeps its printing's own colours. The type reads by
				// colour (Lá Phép azure, Lá Bẫy magenta-rose) on the border, the art window's edge, the
				// footer strip and the type emblem, whose fill carries the `*Ink` (6.8:1 spell, 7.3:1 trap).
				// `*Rim` is the parchment inner rim, `*Band` its name and rules bands (keyword text on a
				// band clears 5.9:1).
				card: {
					spell: { value: "#0a5c8c" },
					spellInk: { value: "#eef7ff" },
					spellRim: { value: "#b9d3e4" },
					spellBand: { value: "#d9e7ef" },
					trap: { value: "#9a1660" },
					trapInk: { value: "#fff0f6" },
					trapRim: { value: "#e7bfd0" },
					trapBand: { value: "#f1dbe5" },
				},
				// Gem colours of the rarity mark (decorative; the mark's label carries the name).
				rarity: {
					common: { value: "#7b8494" },
					rare: { value: "#2f7fd6" },
					epic: { value: "#9b5de5" },
					legendary: { value: "#f2b705" },
				},
				// Token frame (a card an effect created): silver dashed border and a circled "T" mark.
				// The edge is dark enough to read on both parchment and the felt; mark ink on its fill clears 4.5:1.
				token: {
					// Cool silver paper for a token's parchment face, so it never reads as a real (cream) card.
					paper: { value: "#dce3ea" },
					band: { value: "#c6cfd9" },
					edge: { value: "#9aa4b4" },
					tab: { value: "#e3e7ee" },
					ink: { value: "#1b2230" },
				},
				cardBack: {
					bg: { value: "#241a33" },
					pattern: { value: "#33264a" },
					edge: { value: "#c9a24a" },
					fg: { value: "#f3e6c4" },
				},
				panel: {
					bg: { value: "#1b1f2a" },
					fg: { value: "#e8eaf0" },
					// Secondary text (key hints, captions); clears 4.5:1 on felt and panel.bg.
					muted: { value: "#a9bdb3" },
				},
				// Game-log highlights; each clears 4.5:1 on panel.bg.
				log: {
					card: { value: "#ffd23f" },
					me: { value: "#6ee7b7" },
					opponent: { value: "#c4b5fd" },
					damage: { value: "#ff8a8a" },
					heal: { value: "#4ade80" },
				},
			},
		},
	},
});

export const system = createSystem(defaultConfig, config);
