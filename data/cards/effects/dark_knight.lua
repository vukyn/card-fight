-- Dark Knight (7/4 since CRD-021).
-- Khi tấn công: the attacked monster has -1 ATK and -1 DEF for that battle only.
-- Mỗi lượt: pay 3 HP (only while HP stays above 3) to attack one more time this turn.
-- The HP is a cost (RUL-018): `cost` pays it before the link, so a negated activation still paid.
function on_attack(ctx)
  return { target_atk = -1, target_def = -1 }
end

function can_activate(ctx)
  return ctx.owner_hp() > 3
end

function cost(ctx)
  ctx.pay_hp(3)
end

function on_activate(ctx)
  ctx.grant_extra_attack()
end
