-- Hush Crow / Quạ Câm (from_hand monster, RUL-030, EFX-082): no gate, any opponent effect. Until the end
-- of the turn the opponent adds no card from the deck to the hand by an effect (draw, search,
-- take_revealed); the Draw phase is not an effect and still draws.
function on_trigger(ctx)
  return { deck_lock = true }
end
