-- Rising Mountain / Núi Dâng (trap, Khi bị tấn công, EFX-059). When a monster of yours is attacked:
-- it gets +3 DEF for that battle; if it is Sơn Tinh, the attack is cancelled instead. A direct
-- attack has no target, so the gate keeps its window shut.
local SON_TINH = "son_tinh"

function can_trigger(ctx)
  return ctx.event.target ~= nil
end

function on_trigger(ctx)
  if ctx.event.target.id == SON_TINH then
    return { cancel = true }
  end
  return { target_def = 3 }
end
