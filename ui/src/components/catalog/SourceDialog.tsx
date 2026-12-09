"use client";

import { isValidElement, useEffect, useRef, useState, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { Box, Button, Dialog, IconButton, Portal, Text } from "@chakra-ui/react";
import { LuCheck, LuCopy } from "react-icons/lu";
import Markdown, { type Components } from "react-markdown";
import remarkGfm from "remark-gfm";
import { highlightCode } from "@/utils";

/** What `navigator.clipboard` offers; null hides every copy button (plain HTTP has no clipboard API). */
export type ClipboardLike = Pick<Clipboard, "writeText">;

export interface SourceDialogProps {
	open: boolean;
	/** `<card name> · <file name>`. */
	title: string;
	/** `script`: the whole file is one highlighted Lua code box. `record`: Markdown (GFM); fenced blocks are code boxes. */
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
	const { t } = useTranslation();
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
	const label = copied ? t("catalog.source.copied") : t("catalog.source.copy");
	return (
		<IconButton
			aria-label={label}
			title={label}
			size="2xs"
			variant="ghost"
			color={copied ? "green.300" : "panel.muted"}
			_hover={{ color: "panel.fg", bg: "whiteAlpha.100" }}
			onClick={copy}
			aria-live="polite"
		>
			{copied ? <LuCheck /> : <LuCopy />}
		</IconButton>
	);
}

/** highlight.js token colours on the dark panel (only the classes the Lua grammar emits). */
const CODE_COLOURS = {
	"& .hljs-keyword, & .hljs-built_in": { color: "purple.300" },
	"& .hljs-string": { color: "green.300" },
	"& .hljs-number, & .hljs-literal": { color: "orange.300" },
	"& .hljs-comment": { color: "gray.400", fontStyle: "italic" },
	"& .hljs-title, & .hljs-title.function_": { color: "blue.300" },
	"& .hljs-params": { color: "panel.fg" },
	"& .hljs-meta": { color: "cyan.300" },
} as const;

function CodeBox({ body, language, clipboard }: { body: string; language?: string; clipboard: ClipboardLike | null }) {
	const html = highlightCode(body, language);
	return (
		<Box data-source-code position="relative" borderWidth="1px" borderColor="table.zoneLine" rounded="md" bg="blackAlpha.400">
			{clipboard && (
				<Box position="absolute" top="1" right="1">
					<CopyButton text={body} clipboard={clipboard} />
				</Box>
			)}
			{html !== null ? (
				<Box
					as="pre"
					m="0"
					p="3"
					pr="9"
					fontFamily="mono"
					fontSize="xs"
					whiteSpace="pre-wrap"
					overflowX="auto"
					tabIndex={0}
					data-language={language}
					css={CODE_COLOURS}
					// highlight.js escapes the source; the HTML holds only its own token spans.
					dangerouslySetInnerHTML={{ __html: html }}
				/>
			) : (
				<Box as="pre" m="0" p="3" pr="9" fontFamily="mono" fontSize="xs" whiteSpace="pre-wrap" overflowX="auto" tabIndex={0}>
					{body}
				</Box>
			)}
		</Box>
	);
}

/** The text of a fenced block's `<code>` child, and its `language-…` class. */
function fenceOf(children: ReactNode): { body: string; language?: string } {
	const code = Array.isArray(children) ? children[0] : children;
	if (!isValidElement<{ className?: string; children?: ReactNode }>(code)) return { body: String(children ?? "") };
	const text = String(code.props.children ?? "").replace(/\n$/, "");
	const language = /language-([\w-]+)/.exec(code.props.className ?? "")?.[1];
	return { body: text, language };
}

/** Markdown for a prompt record, in the panel's own type scale; fenced blocks are code boxes. Raw HTML is not rendered. */
function RecordMarkdown({ text, clipboard }: { text: string; clipboard: ClipboardLike | null }) {
	const components: Components = {
		pre: ({ children }) => {
			const { body, language } = fenceOf(children);
			return <CodeBox body={body} language={language} clipboard={clipboard} />;
		},
		code: ({ children }) => (
			<Box as="code" fontFamily="mono" fontSize="0.85em" px="1" py="0.5" rounded="sm" bg="whiteAlpha.100">
				{children}
			</Box>
		),
	};
	return (
		<Box
			data-source-markdown
			fontSize="sm"
			lineHeight="1.6"
			css={{
				"& > * + *": { mt: "3" },
				"& h1": { fontSize: "lg", fontWeight: "700" },
				"& h2": { fontSize: "md", fontWeight: "700", mt: "5" },
				"& h3": { fontSize: "sm", fontWeight: "700", mt: "4" },
				"& ul, & ol": { ps: "5" },
				"& ul": { listStyleType: "disc" },
				"& ol": { listStyleType: "decimal" },
				"& li + li": { mt: "1" },
				"& strong": { fontWeight: "700" },
				"& a": { color: "blue.300", textDecoration: "underline" },
				"& blockquote": { borderStartWidth: "3px", borderColor: "table.zoneLine", ps: "3", color: "panel.muted" },
				"& table": { borderCollapse: "collapse" },
				"& th, & td": { borderWidth: "1px", borderColor: "table.zoneLine", px: "2", py: "1" },
			}}
		>
			<Markdown remarkPlugins={[remarkGfm]} components={components}>
				{text}
			</Markdown>
		</Box>
	);
}

function SourceBody({ kind, load, clipboard }: Pick<SourceDialogProps, "kind" | "load"> & { clipboard: ClipboardLike | null }) {
	const { t } = useTranslation();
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

	if (result.state === "loading") {
		return (
			<Text role="status" color="panel.muted">
				{t("common.loading")}
			</Text>
		);
	}
	if (result.state === "error") {
		return (
			<Text role="alert" color="stat.atk" fontWeight="600">
				{t("catalog.source.loadFailed")}
			</Text>
		);
	}
	return kind === "script" ? (
		<CodeBox body={result.text} language="lua" clipboard={clipboard} />
	) : (
		<RecordMarkdown text={result.text} clipboard={clipboard} />
	);
}

/** A card's script (Lua, highlighted) or art prompt record (Markdown) in a dialog, fetched when it opens; every code box carries a copy icon. Esc closes only this dialog. */
export function SourceDialog({ open, title, kind, load, onClose, clipboard, finalFocusEl }: SourceDialogProps) {
	const { t } = useTranslation();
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
								{t("common.close")}
							</Button>
						</Dialog.Footer>
					</Dialog.Content>
				</Dialog.Positioner>
			</Portal>
		</Dialog.Root>
	);
}
