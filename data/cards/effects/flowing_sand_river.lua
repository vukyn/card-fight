-- Flowing Sand River / Lưu Sa Hà (trap, Khi bị tấn công). When the opponent attacks (a monster of
-- yours or your HP directly), move the attack to one of your Sha Wujing, other than the monster
-- attacked. Like Knight's Challenge the gate opens only while such a unit exists, so the trap is
-- never fired for nothing; on_trigger hands the candidate slots to the engine, which moves the
-- attack at once for one candidate or asks the owner (a public decision) for several.
local function shas(ctx)
  local target = ctx.event.target
  local slots = {}
  for _, unit in ipairs(ctx.own_field()) do
    if unit.id == "sha_wujing" and (target == nil or unit.slot ~= target.slot) then
      slots[#slots + 1] = unit.slot
    end
  end
  return slots
end

function can_trigger(ctx)
  return #shas(ctx) > 0
end

function on_trigger(ctx)
  return { redirect = shas(ctx) }
end
