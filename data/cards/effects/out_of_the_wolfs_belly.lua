-- Out of the Wolf's Belly / Thoát Khỏi Bụng Sói (MYT 92, Phe Cổ Tích, CRD-037). Kích hoạt: Special Summon
-- Little Red Riding Hood or Grandmother from the own graveyard; with the owner's The Huntsman on the field,
-- both. Castable only with a free slot and one of them in the graveyard. The graveyard is public: with
-- both there and no Huntsman, a public step with no skip; with one there, it comes back directly. The
-- engine asks for slot and stance (WEB-023); a second summon with no slot left is dropped by placement.
local PAIR = { "Little Red Riding Hood", "Grandmother" }

local function in_grave(ctx)
  local out = {}
  for _, name in ipairs(PAIR) do
    for _, card in ipairs(ctx.grave_cards{ name = name }) do
      if not card.no_special_summon then
        out[#out + 1] = card
        break
      end
    end
  end
  return out
end

local function huntsman_out(ctx)
  for _, unit in ipairs(ctx.own_field()) do
    if unit.id == "huntsman" then return true end
  end
  return false
end

function can_cast(ctx)
  return #ctx.own_field() < ctx.max_field() and #in_grave(ctx) > 0
end

function on_cast(ctx)
  local found = in_grave(ctx)
  if huntsman_out(ctx) or #found == 1 then
    for _, card in ipairs(found) do
      ctx.summon_card("grave", card.id)
    end
    return
  end
  ctx.offer{ step = "card" }
end

function choice_options(ctx)
  local out = {}
  for _, card in ipairs(in_grave(ctx)) do
    out[#out + 1] = { id = "card:" .. card.id, label = card.name, label_en = card.name, card = card.id }
  end
  return out
end

function on_choice(ctx, id)
  local card = id:match("^card:(.+)$")
  if card then ctx.summon_card("grave", card) end
end
