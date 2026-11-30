-- Guanyin (Quan Âm Bồ Tát, MYT, Phe Tây Du, CRD-016). Mỗi lượt: Triệu hồi ĐB 1 Phe Tây Du monster
-- from the own graveyard (Dragon Tomb's pick, as a Mỗi lượt). Activatable only while a slot is
-- free (the Guanyin itself counts: free_slots is not available in a gate) and the graveyard holds
-- such a monster, so the once-per-turn use is never wasted. The graveyard is public, so the "card"
-- step is a public decision with no skip: one option per distinct id. The engine then asks for
-- the slot and the stance (WEB-023). A card that refuses a Special Summon is not offered.
local TAY_DU = { faction = "tay_du" }

local function revivable(ctx)
  local list = {}
  for _, card in ipairs(ctx.grave_cards(TAY_DU)) do
    if not card.no_special_summon then table.insert(list, card) end
  end
  return list
end

function can_activate(ctx)
  return #ctx.own_field() < ctx.max_field() and #revivable(ctx) > 0
end

function on_activate(ctx)
  ctx.offer{ step = "card" }
end

function choice_options(ctx)
  if #ctx.free_slots(ctx.owner) == 0 then return {} end
  local options = {}
  for _, card in ipairs(revivable(ctx)) do
    options[#options + 1] = { id = card.id, label = card.name, label_en = card.name, card = card.id }
    -- engine.ValidateOptions allows at most 16 options: cap the (sorted) list.
    if #options == 16 then break end
  end
  return options
end

function on_choice(ctx, id)
  ctx.summon_card("grave", id)
end
