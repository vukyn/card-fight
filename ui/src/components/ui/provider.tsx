import type { ReactNode } from "react";
import { ChakraProvider } from "@chakra-ui/react";
import { ThemeProvider } from "next-themes";
import "@fontsource/be-vietnam-pro/400.css";
import "@fontsource/be-vietnam-pro/500.css";
import "@fontsource/be-vietnam-pro/600.css";
import "@fontsource/be-vietnam-pro/700.css";
// Parchment card text: a serif with full Vietnamese coverage. Windows' Georgia lacks the letters
// with two marks (ế, ấ, ở ...), so the browser drew them as a base letter plus a detached mark.
import "@fontsource/noto-serif/400.css";
import "@fontsource/noto-serif/400-italic.css";
import "@fontsource/noto-serif/700.css";
import "@fontsource/noto-serif/700-italic.css";
import { system } from "@/theme";

export type ColorMode = "light" | "dark";

// The one place the Chakra system is chosen: the app (main.tsx) and Storybook
// (.storybook/preview.tsx) both mount this, so a story renders under the same
// theme and font as the shipped UI. The duel table is dark-only, so the colour
// mode is pinned to dark.
export function Provider({
	children,
	forcedColorMode = "dark",
}: {
	children: ReactNode;
	forcedColorMode?: ColorMode;
}) {
	return (
		<ChakraProvider value={system}>
			<ThemeProvider attribute="class" defaultTheme="dark" disableTransitionOnChange forcedTheme={forcedColorMode}>
				{children}
			</ThemeProvider>
		</ChakraProvider>
	);
}
