import { ENDPOINTS } from "@/consts";
import type { Collection } from "@/types";
import { getJson } from "./http";

/** The signed-in account's wallet and owned printings. */
export const getCollection = (): Promise<Collection> => getJson<Collection>(ENDPOINTS.collection);
