-- Kinh Duong Vuong (Kinh Dương Vương, MYT 24, EFX-058). Bị phá: take Lạc Long Quân from the deck to the hand.
-- One private step that always opens, so opening it tells the opponent nothing about the deck: the
-- player chooses (owner rule), "take" is offered only while the deck holds the card, Bỏ qua always.
local TARGET = "lac_long_quan"

function on_destroyed(ctx)
  ctx.offer{ private = true }
end

function choice_options(ctx)
  local out = {}
  if ctx.has_card("deck", TARGET) then
    out[#out + 1] = { id = "card:" .. TARGET, label = "Lấy Lạc Long Quân", label_en = "Take Lac Long Quan", card = TARGET }
  end
  out[#out + 1] = { id = "skip", label = "Bỏ qua", label_en = "Skip" }
  return out
end

function on_choice(ctx, id)
  if id == "card:" .. TARGET then ctx.search(TARGET) end
end
