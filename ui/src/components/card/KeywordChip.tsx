import { useContext, useEffect, useState, type ReactNode } from "react";
import { chakra, Portal, Tooltip } from "@chakra-ui/react";
import type { Keyword } from "@/types";
import { KeywordToneContext } from "./keywordTone";

export interface KeywordChipProps {
	keyword: Keyword;
	/** The keyword's text; its own label when absent. */
	children?: ReactNode;
	/** Let a long text break across lines; a keyword alone never does. */
	wrap?: boolean;
}

/**
 * A keyword drawn as coloured bold text (no fill); hover shows what it means. The tooltip is
 * hover-only: the keyword is not focusable, any keydown closes it (without being handled, so duel
 * keys still work), and it never takes focus.
 */
export function KeywordChip({ keyword, children, wrap }: KeywordChipProps) {
	const [open, setOpen] = useState(false);
	const tone = useContext(KeywordToneContext);

	useEffect(() => {
		if (!open) return;
		const close = () => setOpen(false);
		window.addEventListener("keydown", close, { capture: true, passive: true });
		return () => window.removeEventListener("keydown", close, { capture: true });
	}, [open]);

	return (
		<Tooltip.Root
			open={open}
			onOpenChange={(details) => setOpen(details.open)}
			openDelay={150}
			closeDelay={0}
			positioning={{ placement: "top" }}
			interactive={false}
		>
			<Tooltip.Trigger asChild>
				<chakra.span
					data-keyword={keyword.id}
					fontStyle="normal"
					// The full-art face shadows its rules text for the art behind it; the keyword's own colour reads without it.
					textShadow="none"
					fontWeight="700"
					// A keyword reads as one word: the line breaks around it, never inside it.
					whiteSpace={wrap ? "normal" : "nowrap"}
					cursor="help"
					color={`${keyword.color}.${tone === "light" ? "text" : "textOnDark"}`}
				>
					{children ?? keyword.label}
				</chakra.span>
			</Tooltip.Trigger>
			<Portal>
				<Tooltip.Positioner>
					<Tooltip.Content maxW="64" bg="panel.bg" color="panel.fg" fontStyle="normal" fontFamily="body">
						{keyword.explain}
					</Tooltip.Content>
				</Tooltip.Positioner>
			</Portal>
		</Tooltip.Root>
	);
}
