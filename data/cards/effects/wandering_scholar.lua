-- Wandering Scholar (EFX-055 card 10). Mỗi lượt: sacrifice itself, then its owner draws 2.
-- No decision: the activation is the player's choice already (owner decision 2026-11-29).
-- A sacrifice is not a destroy: no Bị phá, and Bất tử never stops it.
-- The sacrifice is a cost (RUL-018): `cost` pays it before the link, so a negated activation
-- still lost the Scholar and the draw never happens.
function cost(ctx)
  ctx.sacrifice_self()
end

function on_activate(ctx)
  ctx.draw(ctx.owner, 2)
end
