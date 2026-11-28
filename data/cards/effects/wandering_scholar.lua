-- Wandering Scholar (EFX-055 card 10). Mỗi lượt: sacrifice itself, then its owner draws 2.
-- No decision: the activation is the player's choice already (owner decision 2026-11-29).
-- A sacrifice is not a destroy: no Bị phá, and Bất tử never stops it.
function on_activate(ctx)
  ctx.sacrifice_self()
  ctx.draw(ctx.owner, 2)
end
