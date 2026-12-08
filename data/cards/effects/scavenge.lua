-- Scavenge / Hôi Của (EFX-092). Kích hoạt: up to two Goblin monsters from the own graveyard to the
-- hand. Castable only with a Goblin monster there. Two public steps: the first without skip, the
-- second (opened only while a Goblin remains) with skip. A taken card has left the graveyard, so
-- the second list never offers it again.
local GOBLIN = { faction = "goblin" }
local MAX_OPTIONS = 15

function can_cast(ctx)
  return #ctx.grave_cards(GOBLIN) > 0
end

function on_cast(ctx)
  ctx.offer{ step = "first" }
end

function choice_options(ctx)
  local out = {}
  for _, card in ipairs(ctx.grave_cards(GOBLIN)) do
    if #out == MAX_OPTIONS then break end
    out[#out + 1] = { id = "card:" .. card.id, label = card.name, label_en = card.name, card = card.id }
  end
  if ctx.step == "second" then
    out[#out + 1] = { id = "skip", label = "Bỏ qua", label_en = "Skip" }
  end
  return out
end

function on_choice(ctx, id)
  local card = id:match("^card:(.+)$")
  if not card then return end
  ctx.grave_to_hand(card)
  if ctx.step == "first" and #ctx.grave_cards(GOBLIN) > 0 then
    ctx.offer{ step = "second" }
  end
end
