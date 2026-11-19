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
				},
				stat: {
					atk: { value: "#ff7a7a" },
					def: { value: "#7ab8ff" },
				},
				parchment: {
					bg: { value: "#f1e4c3" },
					edge: { value: "#8a6d3b" },
					ink: { value: "#2b2012" },
				},
				panel: {
					bg: { value: "#1b1f2a" },
					fg: { value: "#e8eaf0" },
				},
			},
		},
	},
});

export const system = createSystem(defaultConfig, config);
