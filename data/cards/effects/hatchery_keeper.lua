-- Hatchery Keeper / Người Giữ Tổ Rồng (EFX-092). Khi được Triệu hồi thường: a Dragon Egg or a Dragon
-- Whelp from the own graveyard to the hand. The graveyard is public, so the pick is a public step with
-- no skip, offered only while one of the two lies there (options = those present).
local TARGETS = { dragon_egg = true, dragon_whelp = true }

local function present(ctx)
  local list = {}
  for _, card in ipairs(ctx.grave_cards{}) do
    if TARGETS[card.id] then list[#list + 1] = card end
  end
  return list
end

function on_summoned(ctx)
  if #present(ctx) > 0 then ctx.offer{ step = "card" } end
end

function choice_options(ctx)
  local out = {}
  for _, card in ipairs(present(ctx)) do
    out[#out + 1] = { id = "card:" .. card.id, label = card.name, label_en = card.name, card = card.id }
  end
  return out
end

function on_choice(ctx, id)
  local card = id:match("^card:(.+)$")
  if card then ctx.grave_to_hand(card) end
end
