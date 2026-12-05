-- Shared Fortune / Lộc Chia Đôi (instant spell, CRD-029). Cast: draw 1, then the opponent draws 1.
-- Since RUL-032 an empty deck loses: the caster draws first, so with both decks empty the caster loses.
-- Castable only while the caster's deck holds a card (never cast to lose).
function can_cast(ctx)
  return ctx.deck_count() >= 1
end

function on_cast(ctx)
  ctx.draw(ctx.owner, 1)
  ctx.draw(1 - ctx.owner, 1)
end
