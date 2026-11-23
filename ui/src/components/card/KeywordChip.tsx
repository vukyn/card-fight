import { useEffect, useState, type ReactNode } from "react";
import { chakra, Portal, Tooltip } from "@chakra-ui/react";
import type { Keyword } from "@/types";

export interface KeywordChipProps {
	keyword: Keyword;
	/** The chip's text; the keyword's own label when absent. */
	children?: ReactNode;
}

/**
 * A coloured keyword chip; hover shows what the keyword means. The tooltip is hover-only: the chip
 * is not focusable, any keydown closes it (without being handled, so duel keys still work), and it
 * never takes focus.
 */
export function KeywordChip({ keyword, children }: KeywordChipProps) {
	const [open, setOpen] = useState(false);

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
					px="1.5"
					py="0.5"
					rounded="full"
					fontStyle="normal"
					// The full-art face shadows its rules text for the art behind it; on the chip's own fill
					// that inherited shadow muddies the ink below 4.5:1.
					textShadow="none"
					fontWeight="700"
					fontSize="0.85em"
					whiteSpace="nowrap"
					cursor="help"
					bg={`${keyword.color}.bg`}
					color={`${keyword.color}.fg`}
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
