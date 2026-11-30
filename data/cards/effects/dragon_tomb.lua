-- Dragon Tomb / Long mộ (instant spell, EFX-032). Cast: pay 3 HP (the `cost` hook, RUL-018: paid before
-- the link, so a negated cast still paid), then Triệu hồi ĐB one Phe Rồng
-- monster from your graveyard. Castable only while the HP stays above 3, a Phe Rồng monster lies in
-- your graveyard (ctx.grave_cards, EFX-049) and a slot is free, so it is never cast for nothing.
-- The graveyard is public, so the "card" step is a public decision with no skip (the HP is already
-- paid): one option per distinct id. The engine then asks for the slot and the stance (WEB-023).
local DRAGONS = { faction = "dragon" }

function can_cast(ctx)
  return ctx.owner_hp() > 3 and #ctx.own_field() < ctx.max_field() and #ctx.grave_cards(DRAGONS) > 0
end

function cost(ctx)
  ctx.pay_hp(3)
end

function on_cast(ctx)
  ctx.offer{ step = "card" }
end

function choice_options(ctx)
  if #ctx.free_slots(ctx.owner) == 0 then return {} end
  local options = {}
  for _, card in ipairs(ctx.grave_cards(DRAGONS)) do
    options[#options + 1] = { id = card.id, label = card.name, label_en = card.name, card = card.id }
  end
  return options
end

function on_choice(ctx, id)
  ctx.summon_card("grave", id)
end
