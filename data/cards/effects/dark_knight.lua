-- Dark Knight.
-- Khi tấn công: the attacked monster has -2 ATK and -2 DEF for that battle only.
-- Mỗi lượt: pay 2 HP (only while HP stays above 2) to attack one more time this turn.
-- The HP is a cost (RUL-018): `cost` pays it before the link, so a negated activation still paid.
function on_attack(ctx)
  return { target_atk = -2, target_def = -2 }
end

function can_activate(ctx)
  return ctx.owner_hp() > 2
end

function cost(ctx)
  ctx.pay_hp(2)
end

function on_activate(ctx)
  ctx.grant_extra_attack()
end
