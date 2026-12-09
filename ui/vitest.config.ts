import { defineConfig } from "vitest/config";
import react from "@vitejs/plugin-react";
import { storybookTest } from "@storybook/addon-vitest/vitest-plugin";
import { playwright } from "@vitest/browser-playwright";
import path from "path";

/**
 * Two projects under one `vitest run`:
 *
 *  - `unit`      — the `*.test.ts` files, in node;
 *  - `storybook` — EVERY story, rendered in headless Chromium, with its play
 *                  function executed.
 *
 * ⚠️ The last exists because `storybook build` bundles stories and never
 * renders them: a story whose component threw on mount passes the build and sits
 * broken until someone clicks it. This is the gate that actually opens them.
 */
export default defineConfig({
	resolve: { alias: { "@": path.resolve(__dirname, "./src") } },
	test: {
		projects: [
			{
				extends: true,
				test: {
					name: "unit",
					environment: "node",
					include: ["src/**/*.test.{ts,tsx}"],
					exclude: ["node_modules/**"],
					env: { TZ: "UTC" },
				},
			},
			{
				extends: true,
				// react() must be explicit: the Storybook UI inherits it through its
				// framework preset, this vitest project does not.
				plugins: [react(), storybookTest({ configDir: path.join(__dirname, ".storybook") })],
				// Pre-bundle everything stories import so vite never re-optimizes
				// (and reloads the page) mid-run on a cold cache.
				optimizeDeps: { include: ["react-icons/lu", "i18next", "react-i18next"] },
				test: {
					name: "storybook",
					// Story files run one at a time: CDP emulation overrides are
					// page-wide and would race across files.
					fileParallelism: false,
					browser: {
						enabled: true,
						headless: true,
						provider: playwright(),
						instances: [{ browser: "chromium" }],
					},
					setupFiles: [".storybook/vitest.setup.ts"],
				},
			},
		],
	},
});
