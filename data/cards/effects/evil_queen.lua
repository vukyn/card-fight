-- Evil Queen (Hoàng Hậu Độc Ác, MYT 80, CRD-017). Mỗi lượt: pay 2 HP, the opponent loses 3 HP.
-- The HP is a cost (RUL-018): `cost` pays it before the link, so a negated activation keeps it paid.
function can_activate(ctx)
  return ctx.owner_hp() > 2
end

function cost(ctx)
  ctx.pay_hp(2)
end

function on_activate(ctx)
  ctx.damage(3)
end
