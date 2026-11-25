"use client";

import { useEffect, useMemo, useRef, useState } from "react";
import { Box, Button, Dialog, Portal, Stack, Text } from "@chakra-ui/react";
import { splitFences } from "@/utils";

/** What `navigator.clipboard` offers; null hides every copy button (plain HTTP has no clipboard API). */
export type ClipboardLike = Pick<Clipboard, "writeText">;

export interface SourceDialogProps {
	open: boolean;
	/** `<card name> · <file name>`. */
	title: string;
	/** `script`: the whole file is one code box. `record`: fenced blocks are code boxes, the rest is prose. */
	kind: "script" | "record";
	/** Fetches the text on open; keep it stable per target, a new function reloads. */
	load: () => Promise<string>;
	onClose(): void;
	/** Swapped in stories; defaults to `navigator.clipboard`. */
	clipboard?: ClipboardLike | null;
	finalFocusEl?: () => HTMLElement | null;
}

type Load = { state: "loading" } | { state: "error" } | { state: "ready"; text: string };

const COPIED_MS = 1500;

function defaultClipboard(): ClipboardLike | null {
	return typeof navigator !== "undefined" && typeof navigator.clipboard?.writeText === "function" ? navigator.clipboard : null;
}

function CopyButton({ text, clipboard }: { text: string; clipboard: ClipboardLike }) {
	const [copied, setCopied] = useState(false);
	const timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
	useEffect(() => () => clearTimeout(timer.current), []);
	const copy = () => {
		clipboard.writeText(text).then(
			() => {
				setCopied(true);
				clearTimeout(timer.current);
				timer.current = setTimeout(() => setCopied(false), COPIED_MS);
			},
			() => undefined,
		);
	};
	return (
		<Button size="xs" variant="outline" borderColor="table.zoneLine" color="panel.fg" onClick={copy} aria-live="polite">
			{copied ? "Đã chép" : "Sao chép"}
		</Button>
	);
}

function CodeBox({ body, clipboard }: { body: string; clipboard: ClipboardLike | null }) {
	return (
		<Box data-source-code borderWidth="1px" borderColor="table.zoneLine" rounded="md" bg="blackAlpha.400">
			{clipboard && (
				<Box display="flex" justifyContent="flex-end" px="2" pt="2">
					<CopyButton text={body} clipboard={clipboard} />
				</Box>
			)}
			<Box as="pre" m="0" p="3" fontFamily="mono" fontSize="xs" whiteSpace="pre-wrap" overflowX="auto" tabIndex={0}>
				{body}
			</Box>
		</Box>
	);
}

function SourceBody({ kind, load, clipboard }: Pick<SourceDialogProps, "kind" | "load"> & { clipboard: ClipboardLike | null }) {
	const [result, setResult] = useState<Load>({ state: "loading" });
	useEffect(() => {
		let alive = true;
		Promise.resolve()
			.then(load)
			.then(
				(text) => alive && setResult({ state: "ready", text }),
				() => alive && setResult({ state: "error" }),
			);
		return () => {
			alive = false;
		};
	}, [load]);

	const parts = useMemo(() => {
		if (result.state !== "ready") return [];
		return kind === "script" ? [{ kind: "code" as const, body: result.text }] : splitFences(result.text);
	}, [kind, result]);

	if (result.state === "loading") {
		return (
			<Text role="status" color="panel.muted">
				Đang tải…
			</Text>
		);
	}
	if (result.state === "error") {
		return (
			<Text role="alert" color="stat.atk" fontWeight="600">
				Không tải được tệp
			</Text>
		);
	}
	return (
		<Stack gap="3">
			{parts.map((part, index) =>
				part.kind === "code" ? (
					<CodeBox key={index} body={part.body} clipboard={clipboard} />
				) : (
					<Text key={index} fontSize="sm" whiteSpace="pre-wrap">
						{part.body}
					</Text>
				),
			)}
		</Stack>
	);
}

/** A card's script or art prompt record in a dialog, fetched when it opens; code blocks carry a copy button. Esc closes only this dialog. */
export function SourceDialog({ open, title, kind, load, onClose, clipboard, finalFocusEl }: SourceDialogProps) {
	const copyTarget = clipboard === undefined ? defaultClipboard() : clipboard;
	return (
		<Dialog.Root open={open} placement="center" lazyMount unmountOnExit scrollBehavior="inside" onOpenChange={(details) => !details.open && onClose()} finalFocusEl={finalFocusEl}>
			<Portal>
				<Dialog.Backdrop />
				<Dialog.Positioner>
					<Dialog.Content data-source-dialog bg="panel.bg" color="panel.fg" borderWidth="1px" borderColor="table.zoneLine" maxW="3xl">
						<Dialog.Header>
							<Dialog.Title fontFamily="mono" fontSize="md">
								{title}
							</Dialog.Title>
						</Dialog.Header>
						<Dialog.Body>
							<SourceBody kind={kind} load={load} clipboard={copyTarget} />
						</Dialog.Body>
						<Dialog.Footer>
							<Button variant="outline" borderColor="table.zoneLine" color="panel.fg" onClick={onClose}>
								Đóng
							</Button>
						</Dialog.Footer>
					</Dialog.Content>
				</Dialog.Positioner>
			</Portal>
		</Dialog.Root>
	);
}
