-- Oath of Two Blades / Lời Thề Song Kiếm (instant spell, EFX-093). Only while HP is above 5: pay 5 HP
-- and lose the Battle phase (the `cost` hook, RUL-018: paid before the link, so a negated cast still
-- paid), send 1 Elite Swordsman and 1 Dark Knight from the hand or the field to the graveyard, then
-- Special Summon 1 Knight Commander from the hand or the deck. Knight Commander is "Chỉ Triệu hồi
-- thường" but carries special_by_tag: oath, so this card's summon_card may bring it out.
--
-- Hidden information. A material step opens only when the field (public) holds that material, and
-- lists its field slots plus "hand" when the hand holds one too; with no copy on the field the hand copy
-- goes without a step, so whether a step opens never depends on the hand. The Commander step always
-- opens (hand and deck are both hidden), with one option when only one zone holds it. Every step is
-- private. A material taken from the hand without a step is discarded in the next step's answer, so
-- the order stays: materials to the graveyard, then the Commander.
--
-- Steps carry what is still owed from the hand: "dk:e" (Elite Swordsman), "kc:d" (Dark Knight),
-- "kc:ed" (both).
local COST = 5
local ELITE = "elite_swordsman"
local DARK = "dark_knight"
local COMMANDER = "knight_commander"
local NAMES = { [ELITE] = "Elite Swordsman", [DARK] = "Dark Knight" }

local function field_slots(ctx, id)
  local out = {}
  for _, unit in ipairs(ctx.own_field()) do
    if unit.id == id then out[#out + 1] = unit.slot end
  end
  return out
end

local function field_full(ctx)
  return #ctx.own_field() >= ctx.max_field()
end

function can_cast(ctx)
  if ctx.owner_hp() <= COST then return false end
  local elite_field, dark_field = #field_slots(ctx, ELITE) > 0, #field_slots(ctx, DARK) > 0
  if not (elite_field or ctx.has_card("hand", ELITE)) then return false end
  if not (dark_field or ctx.has_card("hand", DARK)) then return false end
  if not (ctx.has_card("hand", COMMANDER) or ctx.has_card("deck", COMMANDER)) then return false end
  -- A field material frees its slot for the Commander.
  return not field_full(ctx) or elite_field or dark_field
end

function cost(ctx)
  ctx.pay_hp(COST)
  ctx.skip_battle()
end

function on_cast(ctx)
  if #field_slots(ctx, ELITE) > 0 then
    ctx.offer{ step = "es", private = true }
  elseif #field_slots(ctx, DARK) > 0 then
    ctx.offer{ step = "dk:e", private = true }
  else
    ctx.offer{ step = "kc:ed", private = true }
  end
end

local function material_options(ctx, id, hand_ok)
  local options = {}
  for _, slot in ipairs(field_slots(ctx, id)) do
    options[#options + 1] = {
      id = "slot:" .. slot,
      label = NAMES[id] .. " trên sân (ô " .. (slot + 1) .. ")",
      label_en = NAMES[id] .. " on your field (slot " .. (slot + 1) .. ")",
      card = id,
    }
  end
  if hand_ok and ctx.has_card("hand", id) then
    options[#options + 1] = { id = "hand", label = NAMES[id] .. " trên tay", label_en = NAMES[id] .. " from your hand", card = id }
  end
  return options
end

function choice_options(ctx)
  local options
  if ctx.step == "es" then
    -- With a full field, the hand copy is offered only while a Dark Knight on the field can free a slot.
    options = material_options(ctx, ELITE, not field_full(ctx) or #field_slots(ctx, DARK) > 0)
  elseif ctx.step == "dk" or ctx.step == "dk:e" then
    options = material_options(ctx, DARK, not field_full(ctx))
  else
    options = {}
    if #ctx.free_slots(ctx.owner) > 0 then
      if ctx.has_card("hand", COMMANDER) then
        options[#options + 1] = { id = "hand", label = "Từ tay", label_en = "From hand", card = COMMANDER }
      end
      if ctx.has_card("deck", COMMANDER) then
        options[#options + 1] = { id = "deck", label = "Từ deck", label_en = "From deck", card = COMMANDER }
      end
    end
  end
  if #options == 0 then
    options[1] = { id = "skip", label = "Bỏ qua", label_en = "Skip" }
  end
  return options
end

-- send takes one material by the answer: a field slot is sacrificed, "hand" discards the hand copy.
local function send(ctx, id, answer)
  if answer == "hand" then
    if ctx.has_card("hand", id) then ctx.discard(id) end
  elseif answer ~= "skip" then
    ctx.sacrifice(tonumber(string.sub(answer, 6)))
  end
end

function on_choice(ctx, id)
  local step = ctx.step
  if step == "es" then
    send(ctx, ELITE, id)
    if #field_slots(ctx, DARK) > 0 then
      ctx.offer{ step = "dk", private = true }
    else
      ctx.offer{ step = "kc:d", private = true }
    end
  elseif step == "dk" or step == "dk:e" then
    if step == "dk:e" then send(ctx, ELITE, "hand") end
    send(ctx, DARK, id)
    ctx.offer{ step = "kc", private = true }
  else
    if step == "kc:ed" then send(ctx, ELITE, "hand") end
    if step == "kc:ed" or step == "kc:d" then send(ctx, DARK, "hand") end
    if id == "hand" or id == "deck" then
      ctx.summon_card(id, COMMANDER)
    end
  end
end
