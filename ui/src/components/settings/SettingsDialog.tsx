"use client";

import { useRef } from "react";
import { Box, CloseButton, Dialog, Kbd, Portal, Text } from "@chakra-ui/react";
import { useTranslation } from "react-i18next";
import { LuSettings } from "react-icons/lu";
import { SettingsForm, type SettingsFormProps } from "./SettingsForm";

export interface SettingsDialogProps extends SettingsFormProps {
	open: boolean;
	/** Esc, the close button or a click outside. */
	onClose(): void;
	/** Where focus goes once the dialog closes (the duel table, never the button that opened it). */
	finalFocusEl?: () => HTMLElement | null;
}

/**
 * The settings form in a dialog, in the duel's dark panel look. Controlled: the caller owns `open`
 * and the settings; every change is applied at once, so there is no Save button.
 */
export function SettingsDialog({ open, onClose, finalFocusEl, ...form }: SettingsDialogProps) {
	const { t } = useTranslation();
	const bodyRef = useRef<HTMLDivElement>(null);
	return (
		<Dialog.Root
			open={open}
			placement="center"
			size="md"
			scrollBehavior="inside"
			// Start on the first selected choice, so the arrows act on the form at once.
			initialFocusEl={() => bodyRef.current?.querySelector<HTMLElement>("input:checked") ?? null}
			finalFocusEl={finalFocusEl}
			onOpenChange={(details) => {
				if (!details.open) onClose();
			}}
		>
			<Portal>
				<Dialog.Backdrop />
				<Dialog.Positioner>
					<Dialog.Content bg="panel.bg" color="panel.fg" borderWidth="1px" borderColor="table.zoneLine">
						<Dialog.Header>
							<Dialog.Title display="flex" alignItems="center" gap="2">
								<Box as={LuSettings} aria-hidden />
								{t("settings.title")}
							</Dialog.Title>
						</Dialog.Header>
						<Dialog.Body ref={bodyRef}>
							<SettingsForm {...form} />
						</Dialog.Body>
						<Dialog.Footer justifyContent="space-between">
							<Text fontSize="xs" color="panel.muted">
								{t("settings.appliedAtOnce")}
							</Text>
							<Text fontSize="xs" color="panel.muted">
								<Kbd size="sm">Esc</Kbd> {t("settings.escClose")}
							</Text>
						</Dialog.Footer>
						<Dialog.CloseTrigger asChild>
							<CloseButton size="sm" aria-label={t("common.close")} />
						</Dialog.CloseTrigger>
					</Dialog.Content>
				</Dialog.Positioner>
			</Portal>
		</Dialog.Root>
	);
}
