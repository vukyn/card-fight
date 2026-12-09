import "@/i18n";
import type { Preview } from "@storybook/react-vite";
import { Box } from "@chakra-ui/react";
import "@/index.css";
import { Provider } from "@/components/ui/provider";
import { CARD_FIGHT_VIEWPORTS } from "./viewports";

const preview: Preview = {
	parameters: {
		layout: "fullscreen",
		backgrounds: { disable: true },
		a11y: { test: "error" },
		viewport: { options: CARD_FIGHT_VIEWPORTS },
	},
	initialGlobals: { viewport: { value: "desktop", isRotated: false } },
	decorators: [
		(Story) => (
			<Provider forcedColorMode="dark">
				<Box minH="100dvh" bg="table.felt" color="panel.fg">
					<Story />
				</Box>
			</Provider>
		),
	],
};

export default preview;
