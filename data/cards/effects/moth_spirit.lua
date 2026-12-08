-- Moth Spirit / Hồn Bướm Đêm (from_hand monster, RUL-030, CRD-028): when the opponent uses a Spell,
-- this card goes from the hand to the graveyard (engine cost) and negates that Spell. A monster
-- effect or a trap link does not open the option, nor does the third-summon window (EFX-078).
function can_trigger(ctx)
  return ctx.event.kind == "chain" and ctx.event.link.card.type == "spell"
end

function on_trigger(ctx)
  return { negate = true }
end
