"use client";

import { useEffect, useRef, useState } from "react";
import { Box, Button, Flex, Heading, HStack, Stack, Text } from "@chakra-ui/react";
import { useTranslation } from "react-i18next";
import { getCards, getKeywords } from "@/apis";
import { SettingsForm } from "@/components/settings";
import { useSettings } from "@/hooks";
import type { CardInfo, Keyword } from "@/types";

export interface SettingsPageApi {
	/** The catalogue for the language preview; when failing, the preview is hidden. */
	getCards: () => Promise<Record<string, CardInfo>>;
	/** Effect keywords for the preview; when absent or failing, it shows the effect body only. */
	getKeywords?: () => Promise<Keyword[]>;
}

export interface SettingsPageProps {
	/** Back to the start screen (`Về màn hình chính`, or `Esc`). */
	onBack: () => void;
	/** Swapped for a fake in stories. Read once per load, so an inline object does not refetch. */
	api?: SettingsPageApi;
}

const REAL_API: SettingsPageApi = { getCards, getKeywords };

/** `#settings`: the player's settings, saved in this browser and applied to every match. */
export function SettingsPage({ onBack, api = REAL_API }: SettingsPageProps) {
	const { t } = useTranslation();
	const { settings, persisted, update } = useSettings();
	const [catalog, setCatalog] = useState<Record<string, CardInfo>>();
	const [keywords, setKeywords] = useState<Keyword[]>();
	// The latest api and onBack, read by the effects below: rebuilt props must not refetch or rebind.
	const apiRef = useRef(api);
	const onBackRef = useRef(onBack);
	useEffect(() => {
		apiRef.current = api;
		onBackRef.current = onBack;
	});

	useEffect(() => {
		let alive = true;
		Promise.resolve()
			.then(() => apiRef.current.getCards())
			.then(
				(cards) => alive && setCatalog(cards ?? undefined),
				() => undefined,
			);
		Promise.resolve()
			.then(() => apiRef.current.getKeywords?.())
			.then(
				(list) => alive && list && setKeywords(list),
				() => undefined,
			);
		return () => {
			alive = false;
		};
	}, []);

	useEffect(() => {
		const onKeyDown = (event: KeyboardEvent) => {
			if (event.key !== "Escape" || event.repeat) return;
			onBackRef.current();
		};
		window.addEventListener("keydown", onKeyDown);
		return () => window.removeEventListener("keydown", onKeyDown);
	}, []);

	return (
		<Flex as="main" aria-label={t("settings.title")} minH="100dvh" justify="center" px="4" py="8" color="panel.fg">
			<Stack gap="5" w="full" maxW="2xl">
				<HStack justify="space-between" data-native-keys>
					<Heading as="h1" size="2xl" fontWeight="800">
						{t("settings.title")}
					</Heading>
					<Button variant="outline" onClick={onBack}>
						{t("settings.backHome")}
					</Button>
				</HStack>
				<Text fontSize="sm" color="panel.muted">
					{t("settings.intro")}
				</Text>
				<Box bg="panel.bg" rounded="md" p={{ base: "4", md: "6" }} borderWidth="1px" borderColor="table.zoneLine">
					<SettingsForm settings={settings} onChange={update} persisted={persisted} catalog={catalog} keywords={keywords} />
				</Box>
			</Stack>
		</Flex>
	);
}
