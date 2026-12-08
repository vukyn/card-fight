-- Nine-Spur Rooster (MYT 30, CRD-022): the wedding gift's shared Khi gắn (see nine_gifts.lua: on Son Tinh or
-- Thuy Tinh, a private step that may Special Summon Mi Nuong from hand or deck), plus its own Tiêu diệt: when
-- the monster it is attached to destroys a monster in battle and survives, its owner draws 1. Its equip data
-- makes that monster immune to effect destroys.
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

function on_kill(ctx)
  ctx.draw(ctx.owner, 1)
end
