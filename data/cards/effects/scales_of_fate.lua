-- Scales of Fate / Cán Cân Định Mệnh (instant spell, EFX-081): only while the opponent has more
-- monsters than the caster. The opponent picks one of their own monsters per step (a public step
-- they decide: ctx.offer{ decider = "opponent" }, Lua API v67; no skip) and it is Thu hồi về deck
-- (no Bị phá, no Xuống mộ, no Bất tử save; a token just vanishes). Both counts are re-read each
-- step (owner): the steps stop as soon as the opponent has no more monsters than the caster.
-- choice_options and on_choice run for the caster, so own_field() is the caster's.
local MAX_OPTIONS = 16

local function ahead(ctx)
  return #ctx.opp_field() > #ctx.own_field()
end

function can_cast(ctx)
  return ahead(ctx)
end

function on_cast(ctx)
  ctx.offer{ step = "pick", decider = "opponent" }
end

function choice_options(ctx)
  if not ahead(ctx) then return {} end
  local options = {}
  for _, unit in ipairs(ctx.opp_field()) do
    if #options >= MAX_OPTIONS then break end
    options[#options + 1] = { id = "pick:" .. unit.slot, label = unit.name .. " (ô " .. (unit.slot + 1) .. ")", label_en = unit.name .. " (slot " .. (unit.slot + 1) .. ")", card = unit.id }
  end
  return options
end

function on_choice(ctx, id)
  local slot = id:match("^pick:(%d+)$")
  if not slot then return end
  ctx.recall(1 - ctx.owner, tonumber(slot), "deck")
  if ahead(ctx) then
    ctx.offer{ step = "pick", decider = "opponent" }
  end
end
