-- 50 Lên Non, 50 Xuống Biển (instant spell, Phe Lạc Hồng). Cast: walk the caster's own units in
-- slot order (tokens included), one public step each, no skip: "up" switches the unit to Defense
-- and gives +3 DEF until the end of the opponent's turn, "sea" gives +2 ATK this turn (EFX-059).
-- Each answer applies at once, then the next occupied slot is asked; the step id carries the slot.
local MAX_LABEL = 60

local function unitAt(ctx, slot)
  for _, unit in ipairs(ctx.own_field()) do
    if unit.slot == slot then return unit end
  end
  return nil
end

-- firstFrom is the lowest occupied slot >= from, or nil.
local function firstFrom(ctx, from)
  local best = nil
  for _, unit in ipairs(ctx.own_field()) do
    if unit.slot >= from and (best == nil or unit.slot < best) then best = unit.slot end
  end
  return best
end

-- fit cuts name to at most room characters (not bytes: names are UTF-8).
local function fit(name, room)
  local chars, i = 0, 1
  while i <= #name do
    local byte = name:byte(i)
    if byte < 0x80 or byte >= 0xC0 then
      chars = chars + 1
      if chars > room then return name:sub(1, i - 1) end
    end
    i = i + 1
  end
  return name
end

local function charCount(text)
  local _, n = text:gsub("[^\128-\191]", "")
  return n
end

local function label(unit, suffix)
  local tail = " (ô " .. (unit.slot + 1) .. "): " .. suffix
  return fit(unit.name, MAX_LABEL - charCount(tail)) .. tail
end

-- labelEN is label's English twin for the agent seat: the same fit, the English wording.
local function labelEN(unit, suffix)
  local tail = " (slot " .. (unit.slot + 1) .. "): " .. suffix
  return fit(unit.name, MAX_LABEL - charCount(tail)) .. tail
end

local function slotOf(step)
  return tonumber(step:match("^u:(%d+)$"))
end

function can_cast(ctx)
  return #ctx.own_field() > 0
end

function on_cast(ctx)
  local first = firstFrom(ctx, 0)
  if first then ctx.offer{ step = "u:" .. first } end
end

-- stepUnit is the unit this step asks: the one in the step's slot, or, when that slot emptied
-- meanwhile, the next occupied slot after it (nil when none is left).
local function stepUnit(ctx)
  local slot = firstFrom(ctx, slotOf(ctx.step))
  return slot and unitAt(ctx, slot)
end

function choice_options(ctx)
  local unit = stepUnit(ctx)
  if not unit then return {} end
  return {
    { id = "up", label = label(unit, "Lên non"), label_en = labelEN(unit, "Up the mountain"), card = unit.id },
    { id = "sea", label = label(unit, "Xuống biển"), label_en = labelEN(unit, "Down to the sea"), card = unit.id },
  }
end

function on_choice(ctx, id)
  local unit = stepUnit(ctx)
  if not unit then return end
  local slot = unit.slot
  if id == "up" then
    ctx.set_stance(slot, "defense")
    ctx.boost(slot, { def = 3, lasts = "opp_turn" })
  else
    ctx.boost(slot, { atk = 2, lasts = "turn" })
  end
  local nextSlot = firstFrom(ctx, slot + 1)
  if nextSlot then ctx.offer{ step = "u:" .. nextSlot } end
end
