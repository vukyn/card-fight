import { setUiLanguage } from "@/i18n";
import { updateSettings } from "@/hooks/useSettings";
import { DEFAULT_SETTINGS } from "@/utils/settingsStorage";
import type { Preview } from "@storybook/react-vite";
import { Box } from "@chakra-ui/react";
import "@/index.css";
import { Provider } from "@/components/ui/provider";
import { CARD_FIGHT_VIEWPORTS } from "./viewports";

const preview: Preview = {
	// Every story starts from the default settings (Vietnamese UI and card text), so a story that changed one cannot leak it into the next.
	beforeEach: () => {
		updateSettings(DEFAULT_SETTINGS);
		setUiLanguage("vi");
	},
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
