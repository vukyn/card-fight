import type { Viewport } from "storybook/viewport";

// The duel table is a desktop screen; 1440x900 is the default, the smaller
// presets exist to check the layout shrinks without clipping.
const device = (name: string, width: number, height: number, type: Viewport["type"]): Viewport => ({
	name: `${name} · ${width}×${height}`,
	styles: { width: `${width}px`, height: `${height}px` },
	type,
});

export const CARD_FIGHT_VIEWPORTS: Record<string, Viewport> = {
	desktop: device("Desktop", 1440, 900, "desktop"),
	laptop: device("Laptop", 1280, 720, "desktop"),
	tablet_landscape: device("Tablet ngang", 1024, 768, "tablet"),
};
