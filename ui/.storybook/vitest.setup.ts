import { setProjectAnnotations } from "@storybook/react-vite";
import { configure } from "storybook/test";
import * as a11yAddonAnnotations from "@storybook/addon-a11y/preview";
import * as previewAnnotations from "./preview";
import { setUiLanguage } from "@/i18n";
import { updateSettings } from "@/hooks/useSettings";
import { DEFAULT_SETTINGS } from "@/utils/settingsStorage";

// Every story runs under the SAME preview the Storybook UI uses (Chakra
// provider, viewport), so a story that renders in the browser renders
// identically in the test, and one that crashes in one crashes in the other.
// addon-vitest skips injecting addon annotations once this call exists, so the
// a11y addon's afterEach (which reads `a11y.test`) must be passed explicitly.
setProjectAnnotations([a11yAddonAnnotations, previewAnnotations]);

// testing-library's 1000ms findBy* default is tight when many stories share one
// headless browser; a story would fail on its first findBy and read as a bug.
configure({ asyncUtilTimeout: 5000 });

// Each file starts from the defaults: the last story of the previous file may have left English in storage, and
// anything translated at import time would read it.
updateSettings(DEFAULT_SETTINGS);
setUiLanguage("vi");
