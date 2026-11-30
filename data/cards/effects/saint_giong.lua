-- Saint Giong / Thánh Gióng (Đầu lượt): at its owner's turn start it gains +2 ATK and +2 DEF,
-- each stat up to +8 in total (EFX-059). Permanent; lost when it leaves the field. The summon turn
-- gives nothing because the trigger is only the owner's turn start.
local STEP, CAP = 2, 8

function on_turn_start(ctx)
  local gained = ctx.bonus()
  local atk = math.min(STEP, CAP - gained.atk)
  local def = math.min(STEP, CAP - gained.def)
  if atk > 0 then ctx.add_atk(atk) end
  if def > 0 then ctx.add_def(def) end
end
