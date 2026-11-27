-- Ancient Oath (trap, Khi bị tấn công): a declared attack on one of the owner's Dragon monsters
-- weakens the attacker for that battle only. A direct attack or another faction never opens it.
function can_trigger(ctx)
  local target = ctx.event.target
  return target ~= nil and target.faction == "dragon"
end

function on_trigger(ctx)
  return { attacker_atk = -3 }
end
