-- Ember Imp / Tiểu Hoả Quỷ (monster 2/2, CRD-029). Mỗi lượt: 1 damage to the opponent per monster on their
-- field, tokens included, at most 3. Unlike Battle Mage it may still attack. Listed only while the opponent
-- has a monster, so it is never activated for nothing. Balance with Battle Mage (CRD-025).
local MAX = 3

function can_activate(ctx)
  return #ctx.opp_field() > 0
end

function on_activate(ctx)
  ctx.damage(math.min(#ctx.opp_field(), MAX))
end
