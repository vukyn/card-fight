-- Hush Crow / Quạ Câm (from_hand monster, RUL-030, EFX-082): any opponent effect in the chain window
-- (the gate only keeps it out of the third-summon window, EFX-078). Until the end of the turn the
-- opponent adds no card from the deck to the hand by an effect (draw, search, take_revealed); the
-- Draw phase is not an effect and still draws.
function can_trigger(ctx)
  return ctx.event.kind == "chain"
end

function on_trigger(ctx)
  return { deck_lock = true }
end
