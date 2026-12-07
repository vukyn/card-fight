# Card market (black market) and the per-printing cap — design notes (`COL-008`)

Moved out of `TODO.md` on 2026-12-08 (todo audit); the open item stays `COL-008`. Nothing is built.

**What the owner asked for.**
- At most 3 copies of each card **per printing** in a collection (first request; not withdrawn by the revision).
- **No sale to the system.** The game never buys a card back for vàng.
- **A black market instead: players trade with each other**, like a real card game. One account lists a printing, another pays vàng for it, and the card and the vàng change hands.
- The first request's "a rarer printing is worth more" now comes from the market: players set the prices.

**Proposals (mine, not decided).**
- **A listing** is (seller, card, printing, price in vàng). Listing takes the copy out of the seller's collection (escrow), so it cannot also sit in a deck or be listed twice. Cancelling puts it back.
- **Buying is one transaction:** check the buyer's balance and the cap, then move the vàng to the seller and the copy to the buyer, all or nothing, as `Buy` does today.
- **A `#market` page** lists open listings with filters like the catalog (card, printing, rarity, faction, price), plus "Rao bán" from a printing you own in `#cards`. A price hint per printing (its pull odds from `bas_booster`: `normal 55, foil 33, fullart 11, manga 1`) can guide sellers without fixing a price.
- Every route sits behind the session gate, with the JSON content-type guard (415) and `maxCreateBody` (413) on its POSTs.

⚠️ **Questions only the owner can answer:**
- **Who trades.** Every account lives in one SQLite file on the owner's machine. A market there is between accounts on that machine (family, a second account), not strangers. Trading with other people means leaving loopback, which the invariants forbid without real auth and TLS first (CLAUDE.md, the `/mcp` bullet). Is a same-machine market what is wanted?
- **The cap.** What happens to a 4th pull while every printing is capped at 3: kept until listed, or does the cap stop only buying?
- **The trade shapes.** Vàng only, or card-for-card swaps too? A fee per sale (a vàng sink)? Does a listing expire?
- **The agent.** Can Claude list or buy? The agent has no collection today (`COL-006`).
- **Existing holdings.** An account that already holds more than 3 of a printing: does it keep the excess?
