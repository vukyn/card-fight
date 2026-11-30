-- 72 Transformations / 72 Phép Thần Thông (trap, Khi bị tấn công). When one of the owner's Phe Tây Du
-- monsters is attacked, the attack is cancelled; when that monster is Sun Wukong the owner also places
-- a Monkey Clone token (a full field only drops the token, the cancel stands). A direct attack, another
-- faction and a token (it has no faction) never open it.
function can_trigger(ctx)
  local target = ctx.event.target
  return target ~= nil and target.faction == "tay_du"
end

function on_trigger(ctx)
  if ctx.event.target.id == "sun_wukong" then
    return { cancel = true, token = "monkey_clone_token" }
  end
  return { cancel = true }
end
