"use client";

import { useRef, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { Button, Dialog, Portal } from "@chakra-ui/react";

export interface ConfirmDialogProps {
	open: boolean;
	title: string;
	body: ReactNode;
	confirmLabel?: string;
	cancelLabel?: string;
	onConfirm(): void;
	onCancel(): void;
	/**
	 * Where focus goes when the dialog closes; defaults to the element that opened it. Pass it
	 * when that element would make Enter reopen the dialog (a button that keeps its native keys).
	 */
	finalFocusEl?: () => HTMLElement | null;
}

/**
 * A yes/no question whose confirm is destructive. Focus starts on Cancel, so a stray `Enter`
 * keeps things as they are; confirming takes Tab + Enter or a click, and `Esc` cancels (the
 * dialog's own close). The duel keys must be off while it is open (`useDuelKeys` swallows Enter),
 * which the caller does by passing `enabled = !open`.
 */
export function ConfirmDialog({ open, title, body, confirmLabel, cancelLabel, onConfirm, onCancel, finalFocusEl }: ConfirmDialogProps) {
	const { t } = useTranslation();
	const cancelRef = useRef<HTMLButtonElement>(null);
	return (
		<Dialog.Root
			open={open}
			role="alertdialog"
			placement="center"
			initialFocusEl={() => cancelRef.current}
			finalFocusEl={finalFocusEl}
			onOpenChange={(details) => {
				if (!details.open) onCancel();
			}}
		>
			<Portal>
				<Dialog.Backdrop />
				<Dialog.Positioner>
					<Dialog.Content bg="panel.bg" color="panel.fg" borderWidth="1px" borderColor="table.zoneLine">
						<Dialog.Header>
							<Dialog.Title>{title}</Dialog.Title>
						</Dialog.Header>
						<Dialog.Body>{body}</Dialog.Body>
						<Dialog.Footer>
							<Button ref={cancelRef} variant="outline" onClick={onCancel}>
								{cancelLabel ?? t("common.cancelDefault")}
							</Button>
							<Button data-confirm bg="cursor.ring" color="cursor.ink" _hover={{ bg: "cursor.ring" }} onClick={onConfirm}>
								{confirmLabel ?? t("common.confirmDefault")}
							</Button>
						</Dialog.Footer>
					</Dialog.Content>
				</Dialog.Positioner>
			</Portal>
		</Dialog.Root>
	);
}
