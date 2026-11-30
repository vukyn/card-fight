-- Golden Bamboo / Tre Đằng Ngà (instant spell, Phe Lạc Hồng). Cast: pick one of your Lạc Hồng
-- monsters (a token never counts); it gets +3 ATK this turn, +5 instead if it has no equip
-- (EFX-059). The pick is public and has no skip; the gate needs a target so it is never wasted.
local MAX_OPTIONS = 16
local FACTION = "lac_hong"

local function targets(ctx)
  local out = {}
  for _, unit in ipairs(ctx.own_field()) do
    if unit.faction == FACTION then out[#out + 1] = unit end
  end
  return out
end

function can_cast(ctx)
  return #targets(ctx) > 0
end

function on_cast(ctx)
  ctx.offer{}
end

function choice_options(ctx)
  local options = {}
  for _, unit in ipairs(targets(ctx)) do
    if #options >= MAX_OPTIONS then break end
    options[#options + 1] = { id = "slot:" .. unit.slot, label = unit.name .. " (ô " .. (unit.slot + 1) .. ")", label_en = unit.name .. " (slot " .. (unit.slot + 1) .. ")", card = unit.id }
  end
  return options
end

function on_choice(ctx, id)
  local slot = tonumber(id:match("^slot:(%d+)$"))
  for _, unit in ipairs(ctx.own_field()) do
    if unit.slot == slot then
      ctx.boost(slot, { atk = unit.equipped and 3 or 5, lasts = "turn" })
      return
    end
  end
end
