-- Knighting Ceremony (instant spell). Cast: pick one of your Squires and a path, it gains 1 Thiện
-- or 1 Ác counter. Castable only beside an own Squire. The pick is public and has no skip.
local SQUIRE = "squire"

function can_cast(ctx)
  for _, unit in ipairs(ctx.own_field()) do
    if unit.id == SQUIRE then return true end
  end
  return false
end

function on_cast(ctx)
  ctx.offer{}
end

function choice_options(ctx)
  local options = {}
  for _, unit in ipairs(ctx.own_field()) do
    if unit.id == SQUIRE then
      local where = unit.name .. " (ô " .. (unit.slot + 1) .. ")"
      local whereEN = unit.name .. " (slot " .. (unit.slot + 1) .. ")"
      options[#options + 1] = { id = "good:" .. unit.slot, label = "Thiện: " .. where, label_en = "Good: " .. whereEN, card = unit.id }
      options[#options + 1] = { id = "evil:" .. unit.slot, label = "Ác: " .. where, label_en = "Evil: " .. whereEN, card = unit.id }
    end
  end
  return options
end

function on_choice(ctx, id)
  local kind, slot = id:match("^(%a+):(%d+)$")
  ctx.add_counter(kind, tonumber(slot))
end
