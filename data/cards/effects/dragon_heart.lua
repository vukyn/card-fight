-- Dragon Heart (instant spell). Cast: pick one of your Dragon Whelps, it gains 1 Trưởng thành.
-- Castable only beside an own Dragon Whelp. The pick is public (field units) and has no skip; a
-- Whelp already at the cap still accepts it, and the spell is spent for no change.
local WHELP = "dragon_whelp"

function can_cast(ctx)
  for _, unit in ipairs(ctx.own_field()) do
    if unit.id == WHELP then return true end
  end
  return false
end

function on_cast(ctx)
  ctx.offer{}
end

function choice_options(ctx)
  local options = {}
  for _, unit in ipairs(ctx.own_field()) do
    if unit.id == WHELP then
      options[#options + 1] = { id = "slot:" .. unit.slot, label = unit.name .. " (ô " .. (unit.slot + 1) .. ")", label_en = unit.name .. " (slot " .. (unit.slot + 1) .. ")", card = unit.id }
    end
  end
  return options
end

function on_choice(ctx, id)
  local slot = id:match("^slot:(%d+)$")
  ctx.add_counter("growth", tonumber(slot))
end
