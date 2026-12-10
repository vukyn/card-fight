import i18next from "i18next";
import { initReactI18next } from "react-i18next";
import { readSettings, type Lang } from "@/utils/settingsStorage";
import { en } from "./en";
import { vi } from "./vi";

/** String leaves; a vi `x_other` plural also admits the `x_one` form English needs. */
type Widen<T> = { [K in keyof T]: T[K] extends string ? string : Widen<T[K]> } & {
	[K in keyof T as K extends `${infer Base}_other` ? `${Base}_one` : never]?: string;
};

/** The shape of `vi` with string leaves: `en` is typed with it, so a missing key fails `tsc`. */
export type Messages = Widen<typeof vi>;

export { en, vi };

/** The app's one i18next instance, built at module load with both bundles inline (no backend, no suspense). */
export const i18n = i18next.createInstance();
void i18n.use(initReactI18next).init({
	resources: { vi: { translation: vi }, en: { translation: en } },
	lng: readSettings().uiLang,
	fallbackLng: "vi",
	initAsync: false,
	interpolation: { escapeValue: false },
});

if (typeof document !== "undefined") document.documentElement.lang = i18n.language;

/** Switches the interface language and the `<html lang>` of the page. */
export function setUiLanguage(lang: Lang): void {
	void i18n.changeLanguage(lang);
	if (typeof document !== "undefined") document.documentElement.lang = lang;
}

export default i18n;
