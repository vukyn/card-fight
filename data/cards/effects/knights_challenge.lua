-- Knight's Challenge / Lời Thách Đấu (trap, Khi bị tấn công, EFX-035). When the opponent attacks
-- (a monster of yours or your HP directly), choose another Phe Hiệp sĩ monster of yours to become
-- the new target of that attack. Owner decisions 2026-11-27: direct attacks open it too; the new
-- target must be a different monster than the one attacked. The gate opens only while such a
-- knight exists, so the trap is never fired for nothing. A token never counts (it has no
-- faction). on_trigger hands the candidate slots to the engine, which moves the attack at once
-- for one candidate or asks the owner (a public decision) for several.
local function knights(ctx)
  local target = ctx.event.target
  local slots = {}
  for _, unit in ipairs(ctx.own_field()) do
    if unit.faction == "knight" and (target == nil or unit.slot ~= target.slot) then
      slots[#slots + 1] = unit.slot
    end
  end
  return slots
end

function can_trigger(ctx)
  return #knights(ctx) > 0
end

function on_trigger(ctx)
  return { redirect = knights(ctx) }
end
