import { createContext } from "react";

/** The surface keyword text sits on: `light` for parchment-like faces, `dark` (the default) for panels and full art. */
export type KeywordTone = "light" | "dark";

export const KeywordToneContext = createContext<KeywordTone>("dark");
