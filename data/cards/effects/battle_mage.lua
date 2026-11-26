-- Battle Mage.
-- Mỗi lượt: deal 2 damage to the opponent; this monster may not attack this turn.
-- Not available once it has attacked this turn.
function can_activate(ctx)
  return not ctx.attacked
end

function on_activate(ctx)
  ctx.damage(2)
  ctx.end_attacks()
end
