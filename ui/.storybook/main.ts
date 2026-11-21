import type { StorybookConfig } from "@storybook/react-vite";

// Storybook is card-fight's design system of record: stories sit beside the
// components they render, so a design and the shipped UI cannot drift apart.
const config: StorybookConfig = {
	stories: ["../src/**/*.mdx", "../src/**/*.stories.@(ts|tsx)"],
	// addon-vitest powers the "Run component tests" sidebar widget; the headless
	// gate (`npm run test-storybook`) runs the same project from vitest.config.ts.
	addons: ["@storybook/addon-docs", "@storybook/addon-a11y", "@storybook/addon-vitest"],
	framework: { name: "@storybook/react-vite", options: {} },
	// Fixture card art (`/fixtures/*.svg`) lives here; nothing serves it otherwise
	// and every story would silently fall back to the no-art pattern.
	// Real card art from data/cards/images, at the same URL the Go server serves it.
	staticDirs: ["./public", { from: "../../data/cards/images", to: "/cards/img" }],
	// @chakra-ui/react declares a `storybook` field that would be auto-composed
	// cross-origin and fail with a CORS "Failed to fetch". Compose nothing.
	refs: () => ({}),
	typescript: { reactDocgen: "react-docgen-typescript" },
};

export default config;
