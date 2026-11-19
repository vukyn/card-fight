"use client";

import { useRef, type ReactNode } from "react";
import { Button, Dialog, Portal } from "@chakra-ui/react";

export interface ConfirmDialogProps {
	open: boolean;
	title: string;
	body: ReactNode;
	confirmLabel?: string;
	cancelLabel?: string;
	onConfirm(): void;
	onCancel(): void;
}

/**
 * A yes/no question. Focus starts on the confirm button, so `Enter` confirms and `Esc` cancels
 * (the dialog's own close). The duel keys must be off while it is open (`useDuelKeys` swallows
 * Enter), which the caller does by passing `enabled = !open`.
 */
export function ConfirmDialog({ open, title, body, confirmLabel = "Đồng ý", cancelLabel = "Huỷ", onConfirm, onCancel }: ConfirmDialogProps) {
	const confirmRef = useRef<HTMLButtonElement>(null);
	return (
		<Dialog.Root
			open={open}
			role="alertdialog"
			placement="center"
			initialFocusEl={() => confirmRef.current}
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
							<Button variant="outline" onClick={onCancel}>
								{cancelLabel}
							</Button>
							<Button ref={confirmRef} data-confirm bg="cursor.ring" color="cursor.ink" _hover={{ bg: "cursor.ring" }} onClick={onConfirm}>
								{confirmLabel}
							</Button>
						</Dialog.Footer>
					</Dialog.Content>
				</Dialog.Positioner>
			</Portal>
		</Dialog.Root>
	);
}
