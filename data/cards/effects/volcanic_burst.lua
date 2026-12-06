-- Volcanic Burst / Núi Lửa Phun (instant spell, EFX-088): a stronger Fireball at a price. Pay 2 HP (the
-- `cost` hook, RUL-018: paid before the link, so a negated cast still paid), then deal 5 damage to the
-- opponent (ctx.damage in on_cast, Lua API v60). Castable only while HP is above 2, so it never kills
-- its caster.
function can_cast(ctx)
  return ctx.owner_hp() > 2
end

function cost(ctx)
  ctx.pay_hp(2)
end

function on_cast(ctx)
  ctx.damage(5)
end
