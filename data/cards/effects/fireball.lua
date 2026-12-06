-- Fireball / Hoả Cầu (instant spell, EFX-088): deal 3 damage to the opponent. ctx.damage in on_cast is
-- Lua API v60; it goes down the damage path (damage event, ward, hp_zero), capped at 9.
function on_cast(ctx)
  ctx.damage(3)
end
