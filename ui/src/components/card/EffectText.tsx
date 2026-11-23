import { useEffect, useState } from "react";
import { chakra, Portal, Tooltip } from "@chakra-ui/react";
import type { Keyword } from "@/types";

export interface EffectTextProps {
	trigger?: string;
	text: string;
	keywords?: Keyword[];
}

/**
 * A card's effect: a coloured keyword chip (hover shows what the keyword means), then the body.
 * Without a matching keyword only the body is drawn. The tooltip is hover-only: the chip is not
 * focusable, any keydown closes it (without being handled, so duel keys still work), and it never
 * takes focus.
 */
export function EffectText({ trigger, text, keywords }: EffectTextProps) {
	const keyword = trigger ? keywords?.find((candidate) => candidate.id === trigger) : undefined;
	const [open, setOpen] = useState(false);

	useEffect(() => {
		if (!open) return;
		const close = () => setOpen(false);
		window.addEventListener("keydown", close, { capture: true, passive: true });
		return () => window.removeEventListener("keydown", close, { capture: true });
	}, [open]);

	return (
		<chakra.span data-effect>
			{keyword && (
				<>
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
								fontWeight="700"
								fontSize="0.85em"
								whiteSpace="nowrap"
								cursor="help"
								bg={`${keyword.color}.bg`}
								color={`${keyword.color}.fg`}
							>
								{keyword.label}
							</chakra.span>
						</Tooltip.Trigger>
						<Portal>
							<Tooltip.Positioner>
								<Tooltip.Content maxW="64" bg="panel.bg" color="panel.fg" fontStyle="normal" fontFamily="body">
									{keyword.explain}
								</Tooltip.Content>
							</Tooltip.Positioner>
						</Portal>
					</Tooltip.Root>{" "}
				</>
			)}
			<chakra.span>{text}</chakra.span>
		</chakra.span>
	);
}
