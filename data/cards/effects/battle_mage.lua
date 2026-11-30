-- Battle Mage.
-- Mỗi lượt: deal 2 damage to the opponent; this monster may not attack this turn.
-- Not available once it has attacked this turn.
-- Giving up the attacks is a cost (RUL-018): `cost` pays it before the link.
function can_activate(ctx)
  return not ctx.attacked
end

function cost(ctx)
  ctx.end_attacks()
end

function on_activate(ctx)
  ctx.damage(2)
end
