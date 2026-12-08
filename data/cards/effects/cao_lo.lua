-- Cao Lo (Cao Lỗ, MYT 25, EFX-058). Khi được Triệu hồi thường: take Nỏ Thần from the deck to the hand.
-- One private step that always opens, so opening it tells the opponent nothing about the deck: the
-- player chooses (owner rule), "take" is offered only while the deck holds the card, Bỏ qua always.
local TARGET = "divine_crossbow"

function on_summoned(ctx)
  ctx.offer{ private = true }
end

function choice_options(ctx)
  local out = {}
  -- has_card skips spells and traps, so the deck is read by name.
  if #ctx.deck_cards{ name = "Divine Crossbow" } > 0 then
    out[#out + 1] = { id = "card:" .. TARGET, label = "Lấy Nỏ Thần", label_en = "Take Divine Crossbow", card = TARGET }
  end
  out[#out + 1] = { id = "skip", label = "Bỏ qua", label_en = "Skip" }
  return out
end

function on_choice(ctx, id)
  if id == "card:" .. TARGET then ctx.search(TARGET) end
end
