-- Hung King XVIII (Vua Hùng Thứ 18, MYT 26, EFX-058). Mỗi lượt: pay 2 HP, take 1 Lễ vật card
-- (tag "offering") from the deck to the hand. Hung King's Offering checks this card's id.
-- The gate reads the deck, so activating never wastes the once-per-turn use; the step is private
-- and lists the distinct Lễ vật cards in the deck (at most 15, the 16-option limit with Bỏ qua).
local TAG = "offering"
local MAX = 15

function can_activate(ctx)
  return ctx.owner_hp() > 2 and #ctx.deck_cards{ tag = TAG } > 0
end

function cost(ctx)
  ctx.pay_hp(2)
end

function on_activate(ctx)
  ctx.offer{ private = true }
end

function choice_options(ctx)
  local out = {}
  for _, c in ipairs(ctx.deck_cards{ tag = TAG }) do
    if #out >= MAX then break end
    out[#out + 1] = { id = "card:" .. c.id, label = c.name, label_en = c.name, card = c.id }
  end
  out[#out + 1] = { id = "skip", label = "Bỏ qua", label_en = "Skip" }
  return out
end

function on_choice(ctx, id)
  local card = id:match("^card:(.+)$")
  if card then ctx.search(card) end
end
