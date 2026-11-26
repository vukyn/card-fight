import { useEffect, useRef, useState } from "react";
import { Box, Button, Flex, Heading, HStack, Kbd, Stack, Text } from "@chakra-ui/react";
import { openPack } from "@/apis";
import { CardDetail } from "@/components/panel";
import { usePackKeys, useReducedMotion, type PackKey } from "@/hooks";
import type { Card, CardInfo, Faction, Keyword, PackInfo, PackOpenResult, PackPull } from "@/types";
import { cardArt, enterFlip, INITIAL_OPENING, openingReducer, OVERVIEW_COLUMNS, parsePulls, type OpeningEvent, type OpeningState } from "@/utils";
import { MOTION_MS, REDUCED_TEAR_MS, revealMs } from "./motion";
import { RevealCard } from "./RevealCard";
import { TornPack } from "./TornPack";

export interface PackOpeningProps {
	pack: PackInfo;
	/** The card catalogue: names, stats and the art of each printing. */
	catalog: Record<string, CardInfo>;
	/** Effect keywords for the detail panel. */
	keywords?: Keyword[];
	/** Faction catalogue for the detail panel's `Phe` line. */
	factions?: Faction[];
	/** Back to the shop (`Về shop`, or Esc from ready, overview and error). */
	onBack(): void;
	/** Opens the pack on the server; defaults to `openPack`. Stories pass a fake. */
	open?: (id: string) => Promise<PackOpenResult | PackPull[]>;
	/** Called with the balance left when an open succeeds (a fake that answers a bare list never calls it). */
	onOpened?: (balance: number) => void;
	/** Starts the flow at this state; stories freeze a step with it. */
	initialState?: OpeningState;
	/**
	 * False when the wallet cannot pay another pack (COL-007): "Mở tiếp" is disabled with a note and
	 * Enter in the overview does nothing. Defaults to true; the server stays the authority (402).
	 */
	canOpenAgain?: boolean;
}

/** An open that has not answered by then fails, so the tear always ends. */
const OPEN_TIMEOUT_MS = 10_000;

const wait = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms));

const message = (error: unknown) => (error instanceof Error ? error.message : String(error));

/** A pulled card as a table card: catalogue name and stats, the pulled printing. */
function pullCard(catalog: Record<string, CardInfo>, pull: PackPull): Card {
	const info = catalog[pull.id];
	const card: Card = { id: pull.id, name: info?.name ?? pull.id, atk: info?.atk ?? 0, def: info?.def ?? 0, printing: pull.printing };
	if (info?.effects?.length) card.effects = info.effects;
	if (info?.cost) card.cost = info.cost;
	if (info?.self_destruct) card.self_destruct = info.self_destruct;
	if (info?.type === "spell") {
		card.type = "spell";
		if (info.spell) card.spell = info.spell;
	}
	if (info?.type === "trap") card.type = "trap";
	if (info?.taunt) card.taunt = true;
	if (info?.undying) card.undying = info.undying;
	if (info?.recall) card.recall = true;
	return card;
}

const HINTS: Partial<Record<OpeningState["step"], [string, string][]>> = {
	ready: [
		["Enter", "xé gói"],
		["Esc", "về shop"],
	],
	dealing: [["Enter", "bỏ qua"]],
	revealing: [
		["←/→", "chọn lá"],
		["Enter", "lật lá đang chọn"],
		["Space", "lật lá tiếp"],
		["A", "lật hết"],
	],
	overview: [
		["←/→/↑/↓", "chọn lá"],
		["Enter", "mở tiếp"],
		["Esc", "về shop"],
	],
	error: [["Esc", "về shop"]],
};

/**
 * One pack opening: zoom, tear (Enter, click or a drag), deal face down, flip one by one or all at
 * once, then the overview grid, whose detail panel always shows the highlighted card. The server rolls; this only shows the pulls,
 * in the order they came. `open` fires once on entering the tear, and once more per retry.
 */
export function PackOpening({ pack, catalog, keywords, factions, onBack, open = openPack, onOpened, initialState = INITIAL_OPENING, canOpenAgain = true }: PackOpeningProps) {
	const { reducedMotion } = useReducedMotion();
	// Read by `send`, which key handlers may hold from an earlier render.
	const canOpenAgainRef = useRef(canOpenAgain);
	useEffect(() => {
		canOpenAgainRef.current = canOpenAgain;
	}, [canOpenAgain]);
	const [state, setState] = useState(initialState);
	// The source of truth for event handlers: a second key press in the same frame must see the
	// first one's state, or a held Enter would tear (and POST) twice.
	const stateRef = useRef(initialState);
	const request = useRef(0);
	const [round, setRound] = useState(0);
	const [flipDelays, setFlipDelays] = useState<Record<number, number>>({});
	const retryRef = useRef<HTMLButtonElement>(null);
	// When the overview began and when the last flipped card ends its reveal (performance.now()).
	// The overview is "ready" once both the grid has settled and every reveal has played: only then
	// does the detail show (a legendary still shaking must not be spoiled by it) and Enter open the
	// next pack (so Enter mashed through the last flips never skips the overview).
	const overviewSince = useRef(initialState.step === "overview" ? -Infinity : 0);
	const revealEnd = useRef(0);
	const [overviewReady, setOverviewReady] = useState(initialState.step === "overview");

	// A failed open puts the focus on `Thử lại`, so Enter retries at once.
	useEffect(() => {
		if (state.step === "error") retryRef.current?.focus();
	}, [state.step]);

	const startOpen = () => {
		const token = ++request.current;
		const minimum = wait(reducedMotion ? REDUCED_TEAR_MS : MOTION_MS.tear);
		// The answer is checked and bounded in time: a malformed or hung open becomes a retryable error,
		// never a throw in the reducer or a tear that never ends.
		const call = Promise.race([
			(async () => {
				const answer = await open(pack.id);
				if (Array.isArray(answer)) return parsePulls(answer);
				const pulls = parsePulls(answer?.cards);
				if (typeof answer.balance === "number") onOpened?.(answer.balance);
				return pulls;
			})(),
			wait(OPEN_TIMEOUT_MS).then(() => Promise.reject(new Error("Máy chủ không trả lời, hãy thử lại"))),
		]);
		// allSettled: a fast failure still waits for the tear, like a fast success.
		Promise.allSettled([call, minimum]).then(([result]) => {
			if (token !== request.current) return;
			if (result.status === "fulfilled") send({ type: "opened", pulls: result.value });
			else send({ type: "failed", error: message(result.reason) });
		});
	};

	function send(event: OpeningEvent): OpeningState {
		const before = stateRef.current;
		if (event.type === "next" && !canOpenAgainRef.current) return before;
		const next = openingReducer(before, event);
		if (next === before) return before;
		stateRef.current = next;
		setState(next);
		if (event.type === "flipAll") {
			// `Lật hết` turns the face-down cards quickly, one after another, in their order.
			const delays: Record<number, number> = {};
			let order = 0;
			before.flipped.forEach((face, index) => {
				if (!face) delays[index] = order++ * MOTION_MS.flipAllStagger;
			});
			setFlipDelays(delays);
			const now = performance.now();
			for (const [index, delay] of Object.entries(delays)) {
				revealEnd.current = Math.max(revealEnd.current, now + delay + revealMs(before.pulls[Number(index)], reducedMotion));
			}
		}
		if (event.type === "flip") revealEnd.current = Math.max(revealEnd.current, performance.now() + revealMs(next.pulls[next.cursor], reducedMotion));
		if (event.type === "next") {
			setRound((count) => count + 1);
			setFlipDelays({});
			setOverviewReady(false);
		}
		if (next.step === "overview" && before.step !== "overview") overviewSince.current = performance.now();
		if (next.step === "tearing") startOpen();
		return next;
	}

	// A flow that starts mid-tear (a story frozen there) fires its one open on mount.
	const started = useRef(false);
	useEffect(() => {
		if (started.current) return;
		started.current = true;
		if (stateRef.current.step === "tearing") startOpen();
		// eslint-disable-next-line react-hooks/exhaustive-deps -- mount only, once
	}, []);

	// Forget a pending answer when the page goes away.
	useEffect(
		() => () => {
			request.current++;
		},
		[],
	);

	// The deal waits for every card to land, then the reveal starts.
	const count = state.pulls.length;
	useEffect(() => {
		if (state.step !== "dealing") return;
		const ms = reducedMotion ? MOTION_MS.fade : MOTION_MS.deal + (count - 1) * MOTION_MS.dealStagger;
		const timer = setTimeout(() => send({ type: "dealt" }), ms + 50);
		return () => clearTimeout(timer);
		// eslint-disable-next-line react-hooks/exhaustive-deps -- `send` reads the ref
	}, [state.step, count, reducedMotion]);

	// The overview turns ready when the grid has settled and the last reveal has played.
	useEffect(() => {
		if (state.step !== "overview" || overviewReady) return;
		const settle = reducedMotion ? MOTION_MS.fade : MOTION_MS.settle + (count - 1) * MOTION_MS.settleStagger;
		// +50 ms: the animations start at the next commit, a little after the flip was sent.
		const at = Math.max(overviewSince.current + settle, revealEnd.current) + 50;
		const timer = setTimeout(() => setOverviewReady(true), Math.max(0, at - performance.now()));
		return () => clearTimeout(timer);
	}, [state.step, overviewReady, count, reducedMotion]);

	const onKey = (key: PackKey) => {
		const step = stateRef.current.step;
		if (step === "ready") {
			if (key === "enter") send({ type: "tear" });
			if (key === "back") onBack();
		} else if (step === "dealing") {
			if (key === "enter" || key === "space") send({ type: "dealt" });
			if (key === "flipAll") {
				send({ type: "dealt" });
				send({ type: "flipAll" });
			}
		} else if (step === "revealing") {
			if (key === "enter") send(enterFlip(stateRef.current));
			if (key === "space") send({ type: "flip" });
			if (key === "left" || key === "right") send({ type: "move", delta: key === "left" ? -1 : 1 });
			if (key === "flipAll") send({ type: "flipAll" });
		} else if (step === "overview") {
			if (key === "enter" && overviewReady) send({ type: "next" });
			if (key === "left" || key === "right") send({ type: "move", delta: key === "left" ? -1 : 1 });
			if (key === "up" || key === "down") send({ type: "moveRow", delta: key === "up" ? -1 : 1 });
			if (key === "back") onBack();
		} else if (step === "error") {
			if (key === "back") onBack();
		}
	};
	usePackKeys(onKey, true);

	const onCardClick = (index: number) => {
		const current = stateRef.current;
		if (current.step === "revealing") send({ type: "flip", index });
		else if (current.step === "overview") {
			// The cursor (and so the detail) follows the click; the arrows carry on from there.
			while (stateRef.current.cursor !== index) send({ type: "move", delta: stateRef.current.cursor < index ? 1 : -1 });
		}
	};

	const { step, pulls, flipped, cursor } = state;
	const showsCards = step === "dealing" || step === "revealing" || step === "overview";
	const detailPull = step === "overview" ? pulls[cursor] : undefined;
	const detailCard = detailPull && pullCard(catalog, detailPull);

	return (
		<Flex as="main" aria-label="Mở gói" data-step={step} minH="100dvh" direction="column" align="center" gap="6" px="4" py="8" color="panel.fg" overflow="hidden">
			<Heading as="h1" size="xl" fontWeight="800">
				{pack.name}
			</Heading>

			{(step === "ready" || step === "tearing") && (
				<Flex flex="1" align="center" justify="center" minH="80">
					<TornPack
						key={round}
						pack={pack}
						state={step === "ready" ? "whole" : "torn"}
						entrance={round === 0 ? "zoom" : "flyIn"}
						reducedMotion={reducedMotion}
						onTear={() => send({ type: "tear" })}
					/>
				</Flex>
			)}
			{step === "tearing" && (
				<Text role="status" color="panel.muted">
					Đang xé gói…
				</Text>
			)}

			{step === "error" && (
				<Box role="alert" px="4" py="3" rounded="md" borderWidth="1px" borderColor="stat.atk" bg="blackAlpha.400" maxW="md">
					<Text fontSize="sm" color="stat.atk" fontWeight="600">
						Không mở được gói
					</Text>
					<Text fontSize="sm">{state.error}</Text>
				</Box>
			)}

			{showsCards && (
				<Flex gap="8" align="start" justify="center" wrap="wrap" w="full">
					<Box
						role="group"
						aria-label="Các lá trong gói"
						data-layout={step === "overview" ? "grid" : "row"}
						display={step === "overview" ? "grid" : "flex"}
						gridTemplateColumns={`repeat(${Math.min(count, OVERVIEW_COLUMNS)}, auto)`}
						justifyContent="center"
						gap={step === "overview" ? "4" : "5"}
						flexWrap="wrap"
						pt="6"
					>
						{pulls.map((pull, index) => (
							<RevealCard
								key={`${round}-${index}`}
								pull={pull}
								card={pullCard(catalog, pull)}
								art={cardArt(catalog, pullCard(catalog, pull))}
								index={index}
								total={count}
								flipped={flipped[index]}
								phase={step === "overview" ? "overview" : step === "dealing" ? "dealing" : "revealing"}
								cursor={step !== "dealing" && cursor === index}
								flipDelay={flipDelays[index] ?? 0}
								reducedMotion={reducedMotion}
								onClick={() => onCardClick(index)}
							/>
						))}
					</Box>
					{step === "overview" && (
						<Box
							w="64"
							p="4"
							rounded="xl"
							bg="panel.bg"
							borderWidth="1px"
							borderColor="table.zoneLine"
							data-part="detail"
							data-ready={overviewReady || undefined}
							// Hidden, not removed, until the reveal ends: the layout does not jump when it appears.
							visibility={overviewReady ? "visible" : "hidden"}
						>
							<CardDetail card={detailCard} art={detailCard && cardArt(catalog, detailCard)} keywords={keywords} factions={factions} />
						</Box>
					)}
				</Flex>
			)}

			<HStack data-native-keys gap="3" wrap="wrap" justify="center">
				{step === "revealing" && (
					<Button variant="outline" onClick={() => send({ type: "flipAll" })}>
						Lật hết
					</Button>
				)}
				{step === "overview" && (
					<>
						<Button bg="cursor.ring" color="cursor.ink" fontWeight="700" _hover={{ bg: "cursor.ring" }} disabled={!canOpenAgain} onClick={() => send({ type: "next" })}>
							Mở tiếp
						</Button>
						{!canOpenAgain && (
							<Text fontSize="sm" color="panel.muted">
								Không đủ vàng để mở tiếp
							</Text>
						)}
					</>
				)}
				{step === "error" && (
					<Button ref={retryRef} onClick={() => send({ type: "retry" })}>
						Thử lại
					</Button>
				)}
				{(step === "ready" || step === "overview" || step === "error") && (
					<Button variant="outline" onClick={onBack}>
						Về shop
					</Button>
				)}
			</HStack>

			<Stack gap="1" align="center">
				<Text fontSize="xs" color="panel.muted">
					{(HINTS[step] ?? []).map(([key, what], index) => (
						<span key={key}>
							{index > 0 && " · "}
							<Kbd size="sm">{key}</Kbd> {what}
						</span>
					))}
				</Text>
				{step === "ready" && (
					<Text fontSize="xs" color="panel.muted">
						Hoặc kéo ngang qua gói để xé
					</Text>
				)}
			</Stack>
		</Flex>
	);
}
