-- Borrowed Luck / Vận May Vay Mượn (instant spell, EFX-075, CRD-028): draw 1, then the opponent heals 2.
-- The heal goes through ctx.heal_opponent (Lua API v61): capped at the starting HP, the opponent's own
-- heal_bonus (Ancient Forest) adds to it and their Khi hồi máu monsters trigger. Castable only while the
-- caster's deck holds a card (never cast to lose, RUL-032).
function can_cast(ctx)
  return ctx.deck_count() >= 1
end

function on_cast(ctx)
  ctx.draw(ctx.owner, 1)
  ctx.heal_opponent(2)
end
