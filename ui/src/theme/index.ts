import { createSystem, defaultConfig, defineConfig } from "@chakra-ui/react";

/*
 * card-fight theme — a dark-only duel table: green felt, a gold cursor ring,
 * red ATK / blue DEF stat colours, and two card skins (parchment is the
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
		tokens: {
			fonts: {
				heading: { value: "'Be Vietnam Pro', system-ui, sans-serif" },
				body: { value: "'Be Vietnam Pro', system-ui, sans-serif" },
				// Card text on the parchment skin.
				parchment: { value: "Georgia, 'Times New Roman', serif" },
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
				stat: {
					atk: { value: "#ff7a7a" },
					def: { value: "#7ab8ff" },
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
				},
			},
		},
	},
});

export const system = createSystem(defaultConfig, config);
