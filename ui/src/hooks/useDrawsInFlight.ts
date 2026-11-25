import { useEffect, useMemo, useState } from "react";
import { EFFECT_MS } from "@/consts";
import { drawDelays, type BoardEffect, type EffectOwner } from "@/utils";

/**
 * How many of `owner`'s draws in this step have not landed yet: each lands `EFFECT_MS` after its
 * flight starts (`drawDelays`). The opponent's hand counter subtracts it, so it ticks up as each
 * card arrives instead of jumping before the flights. Always 0 under reduced motion. Display only.
 */
export function useDrawsInFlight(effects: BoardEffect[] | undefined, owner: EffectOwner, reduced: boolean): number {
	const delays = useMemo(() => (reduced || !effects ? [] : drawDelays(effects, owner)), [effects, owner, reduced]);
	// Landings counted for one `delays` array; a new step starts again from 0.
	const [landed, setLanded] = useState<{ delays: number[]; count: number }>({ delays: [], count: 0 });

	useEffect(() => {
		const timers = delays.map((delay) =>
			setTimeout(() => setLanded((previous) => ({ delays, count: (previous.delays === delays ? previous.count : 0) + 1 })), delay + EFFECT_MS),
		);
		return () => timers.forEach(clearTimeout);
	}, [delays]);

	return delays.length - (landed.delays === delays ? landed.count : 0);
}
