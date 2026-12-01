-- Hundred-Knot Bamboo / Cây Tre Trăm Đốt (instant spell, RUL-022, Khắc nhập). Cast: pick the monster
-- that stays (step "top"), then a second monster (step "material:<top slot>", the top's slot rides in
-- the step); the second lies under the first as material and its printed ATK and DEF are added
-- (ctx.merge). Both picks are public field units with no skip. A merged unit can be neither the top
-- nor the material of another merge, and the gate needs two unmerged own units, so the spell is never
-- cast for nothing.
local MAX_OPTIONS = 16

local function unmerged(ctx, except)
  local out = {}
  for _, unit in ipairs(ctx.own_field()) do
    if not unit.merged and unit.slot ~= except then out[#out + 1] = unit end
  end
  return out
end

function can_cast(ctx)
  return #unmerged(ctx, -1) >= 2
end

function on_cast(ctx)
  ctx.offer{ step = "top" }
end

function choice_options(ctx)
  local except = -1
  local topSlot = ctx.step:match("^material:(%d+)$")
  if topSlot then except = tonumber(topSlot) end
  local options = {}
  for _, unit in ipairs(unmerged(ctx, except)) do
    if #options >= MAX_OPTIONS then break end
    options[#options + 1] = { id = "slot:" .. unit.slot, label = unit.name .. " (ô " .. (unit.slot + 1) .. ")", label_en = unit.name .. " (slot " .. (unit.slot + 1) .. ")", card = unit.id }
  end
  return options
end

function on_choice(ctx, id)
  local slot = tonumber(id:match("^slot:(%d+)$"))
  if ctx.step == "top" then
    ctx.offer{ step = "material:" .. slot }
    return
  end
  ctx.merge(tonumber(ctx.step:match("^material:(%d+)$")), slot)
end
