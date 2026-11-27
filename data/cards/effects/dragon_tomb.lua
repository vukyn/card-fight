-- Dragon Tomb / Long mộ (instant spell, EFX-032). Cast: pay 3 HP, then Triệu hồi ĐB one Phe Rồng
-- monster from your graveyard. Castable only while the HP stays above 3, a Phe Rồng monster lies in
-- your graveyard (ctx.grave_cards, EFX-049) and a slot is free, so it is never cast for nothing.
-- The graveyard and the free slots are public, so both steps are public decisions with no skip
-- (the HP is already paid): step "card" picks the monster (one option per distinct id), step
-- "place:<id>" picks the slot and the stance.
local DRAGONS = { faction = "dragon" }

function can_cast(ctx)
  return ctx.owner_hp() > 3 and #ctx.own_field() < ctx.max_field() and #ctx.grave_cards(DRAGONS) > 0
end

function on_cast(ctx)
  ctx.pay_hp(3)
  ctx.offer{ step = "card" }
end

function choice_options(ctx)
  local free = ctx.free_slots(ctx.owner)
  if #free == 0 then return {} end
  local options = {}
  if ctx.step == "card" then
    for _, card in ipairs(ctx.grave_cards(DRAGONS)) do
      options[#options + 1] = { id = card.id, label = card.name }
    end
    return options
  end
  for _, slot in ipairs(free) do
    options[#options + 1] = { id = "attack:" .. slot, label = "Tấn công, ô " .. (slot + 1) }
    options[#options + 1] = { id = "defense:" .. slot, label = "Phòng thủ, ô " .. (slot + 1) }
  end
  return options
end

function on_choice(ctx, id)
  if ctx.step == "card" then
    ctx.offer{ step = "place:" .. id }
    return
  end
  local card = ctx.step:match("^place:(.+)$")
  local stance, slot = id:match("^(%a+):(%d+)$")
  ctx.summon_card("grave", card, tonumber(slot), stance)
end
