-- Hung Temple / Đền Hùng (environment, Phe Lạc Hồng, EFX-066). The +1 DEF aura is engine data
-- (`environment`). Mỗi lượt: shuffle 1 Phe Lạc Hồng monster from your graveyard into your deck,
-- then heal 2 HP. The graveyard is public, so the pick is a public step with no skip: one option
-- per distinct id. The gate needs such a monster, so it never activates only to heal.
local LAC_HONG = { faction = "lac_hong" }
local MAX_OPTIONS = 16

function can_activate(ctx)
  return #ctx.grave_cards(LAC_HONG) > 0
end

function on_activate(ctx)
  ctx.offer{ step = "card" }
end

function choice_options(ctx)
  local options = {}
  for _, card in ipairs(ctx.grave_cards(LAC_HONG)) do
    if #options == MAX_OPTIONS then break end
    options[#options + 1] = { id = card.id, label = card.name, label_en = card.name, card = card.id }
  end
  return options
end

function on_choice(ctx, id)
  ctx.grave_to_deck(id)
  ctx.heal(2)
end
