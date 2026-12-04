-- Wood House Pig (Heo Nhà Gỗ, MYT 77, CRD-011). Bị phá: Special Summon Brick House Pig from the deck. One private step that always
-- opens, so opening it tells the opponent nothing about the deck: the pick is offered only while the
-- deck holds the card, Bỏ qua always. A pick summons it; the engine then asks the slot and the stance (WEB-023).
local NEXT = "brick_house_pig"

function on_destroyed(ctx)
  ctx.offer{ private = true }
end

function choice_options(ctx)
  local out = {}
  if #ctx.free_slots(ctx.owner) == 0 then return out end
  if ctx.has_card("deck", NEXT) then
    out[#out + 1] = { id = "card:" .. NEXT, label = "Lấy Heo Nhà Gạch", label_en = "Take Brick House Pig", card = NEXT }
  end
  out[#out + 1] = { id = "skip", label = "Bỏ qua", label_en = "Skip" }
  return out
end

function on_choice(ctx, id)
  if id == "card:" .. NEXT then ctx.summon_card("deck", NEXT) end
end
