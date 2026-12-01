-- Golden & Silver Horn Kings (Kim Giác Ngân Giác, MYT 56, EFX-058). Khi được Triệu hồi thường: take Bình Hồ Lô from the deck to the hand.
-- One private step that always opens, so opening it tells the opponent nothing about the deck: the
-- player chooses (owner rule), "take" is offered only while the deck holds the card, Bỏ qua always.
local TARGET = "purple_gold_gourd"

function on_summoned(ctx)
  ctx.offer{ private = true }
end

function choice_options(ctx)
  local out = {}
  -- has_card skips spells and traps, so the deck is read by name.
  if #ctx.deck_cards{ name = "Purple-Gold Gourd" } > 0 then
    out[#out + 1] = { id = "card:" .. TARGET, label = "Lấy Bình Hồ Lô", label_en = "Take Purple-Gold Gourd", card = TARGET }
  end
  out[#out + 1] = { id = "skip", label = "Bỏ qua", label_en = "Skip" }
  return out
end

function on_choice(ctx, id)
  if id == "card:" .. TARGET then ctx.search(TARGET) end
end
