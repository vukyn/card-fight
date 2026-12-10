-- Heavenly Soldier (Thiên Binh, MYT 47, CRD-040). Xuống theo quân is card data (follow_summon), run by
-- the engine. Xuống mộ: take Tang Sanzang from the deck to the hand. One private step that always
-- opens, so opening it tells the opponent nothing about the deck: "take" is offered only while the
-- deck holds the card, Bỏ qua always.
local TARGET = "tang_sanzang"

function on_graveyard(ctx)
  ctx.offer{ private = true }
end

function choice_options(ctx)
  local out = {}
  if #ctx.deck_cards{ kind = "monster", name = "Tang Sanzang" } > 0 then
    out[#out + 1] = { id = "card:" .. TARGET, label = "Lấy Đường Tăng", label_en = "Take Tang Sanzang", card = TARGET }
  end
  out[#out + 1] = { id = "skip", label = "Bỏ qua", label_en = "Skip" }
  return out
end

function on_choice(ctx, id)
  if id == "card:" .. TARGET then ctx.search(TARGET) end
end
