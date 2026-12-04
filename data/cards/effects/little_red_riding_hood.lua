-- Little Red Riding Hood (Cô Bé Quàng Khăn Đỏ, MYT 73, CRD-011). Bị phá: Special Summon the Huntsman
-- from the hand or the deck. One private step that always opens, so opening it tells the opponent
-- nothing about hand or deck: from the hand and from the deck are offered only while that zone holds
-- the Huntsman, Bỏ qua always. A pick summons him; the engine then asks the slot and the stance (WEB-023).
local HUNTSMAN = "huntsman"

function on_destroyed(ctx)
  ctx.offer{ private = true }
end

function choice_options(ctx)
  local out = {}
  if #ctx.free_slots(ctx.owner) == 0 then return out end
  if ctx.has_card("hand", HUNTSMAN) then
    out[#out + 1] = { id = "hand", label = "Từ tay", label_en = "From hand", card = HUNTSMAN }
  end
  if ctx.has_card("deck", HUNTSMAN) then
    out[#out + 1] = { id = "deck", label = "Từ deck", label_en = "From deck", card = HUNTSMAN }
  end
  out[#out + 1] = { id = "skip", label = "Bỏ qua", label_en = "Skip" }
  return out
end

function on_choice(ctx, id)
  if id == "hand" or id == "deck" then
    ctx.summon_card(id, HUNTSMAN)
  end
end
