-- Nine-Tusk Elephant (MYT 61, EFX-061; its own water immunity is equip data, CRD-022). Nine-Spur Rooster and
-- Nine-Mane Horse carry this same Khi gắn in their own scripts beside their own effects.
-- Khi gắn: only on Son Tinh or Thuy Tinh, while Mi Nuong is not on the owner's field and a slot is free
-- (public facts only), open one private step that always opens: from the hand and from the deck are
-- offered only while that zone holds Mi Nuong, Bỏ qua always, so opening it tells the opponent
-- nothing about hand or deck. A pick summons her; the engine then asks slot and stance.
local BRIDE = "mi_nuong"
local GROOMS = { son_tinh = true, thuy_tinh = true }

-- own_field() answers only in the choice hooks, so the field facts (all public) are checked in
-- choice_options: an empty list drops the offer, and nothing is shown to either seat.
function on_attached(ctx)
  local unit = ctx.equipped()
  if unit == nil or not GROOMS[unit.id] then return end
  ctx.offer{ private = true }
end

function choice_options(ctx)
  local out = {}
  local field = ctx.own_field()
  if #field >= ctx.max_field() then return out end
  for _, entry in ipairs(field) do
    if entry.id == BRIDE then return out end
  end
  if ctx.has_card("hand", BRIDE) then
    out[#out + 1] = { id = "hand", label = "Từ tay", label_en = "From hand", card = BRIDE }
  end
  if ctx.has_card("deck", BRIDE) then
    out[#out + 1] = { id = "deck", label = "Từ deck", label_en = "From deck", card = BRIDE }
  end
  out[#out + 1] = { id = "skip", label = "Bỏ qua", label_en = "Skip" }
  return out
end

function on_choice(ctx, id)
  if id == "hand" or id == "deck" then
    ctx.summon_card(id, BRIDE)
  end
end
