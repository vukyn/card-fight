-- 72 Transformations / 72 Phép Thần Thông (trap, Khi bị tấn công). When one of the owner's Phe Tây Du
-- monsters is attacked, the attack is cancelled. A direct attack, another faction and a token (it has
-- no faction) never open it.
function can_trigger(ctx)
  local target = ctx.event.target
  return target ~= nil and target.faction == "tay_du"
end

function on_trigger(ctx)
  return { cancel = true }
end
