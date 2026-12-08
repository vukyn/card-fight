-- Knight Chaplain / Tuyên Uý Hiệp Sĩ (BAS 53, Phe Hiệp sĩ, CRD-037). Mỗi lượt: shuffle 1 Knight monster
-- from the own graveyard into the deck (grave_to_deck in on_choice of per_turn). If it was Elite
-- Swordsman, Dark Knight or Knight Commander, the owner may Special Summon 1 Squire from the deck (owner,
-- 2026-12-08: the Chaplain keeps its free Squire). The graveyard pick is public with no skip; the Squire
-- step names a deck card, so it is private and opens whenever a slot is free, even with no Squire in the
-- deck (only Bỏ qua then), so opening it tells the opponent nothing about the deck.
local KNIGHT = { faction = "knight" }
local SQUIRE_FOR = { elite_swordsman = true, dark_knight = true, knight_commander = true }
local MAX_OPTIONS = 16

function can_activate(ctx)
  return #ctx.grave_cards(KNIGHT) > 0
end

function on_activate(ctx)
  ctx.offer{ step = "card" }
end

function choice_options(ctx)
  if ctx.step == "squire" then
    if #ctx.free_slots(ctx.owner) == 0 then return {} end
    local out = {}
    if ctx.has_card("deck", "squire") then
      out[#out + 1] = { id = "card:squire", label = "Squire", label_en = "Squire", card = "squire" }
    end
    out[#out + 1] = { id = "skip", label = "Bỏ qua", label_en = "Skip" }
    return out
  end
  local out = {}
  for _, card in ipairs(ctx.grave_cards(KNIGHT)) do
    if #out == MAX_OPTIONS then break end
    out[#out + 1] = { id = "card:" .. card.id, label = card.name, label_en = card.name, card = card.id }
  end
  return out
end

function on_choice(ctx, id)
  local card = id:match("^card:(.+)$")
  if not card then return end
  if ctx.step == "squire" then
    ctx.summon_card("deck", "squire")
    return
  end
  ctx.grave_to_deck(card)
  if SQUIRE_FOR[card] and #ctx.free_slots(ctx.owner) > 0 then
    ctx.offer{ step = "squire", private = true }
  end
end
