-- Frog Prince (Hoàng Tử Ếch, MYT 87, CRD-017). Mỗi lượt: sacrifice it and Special Summon Prince
-- Charming from the hand or the deck. One private step picks the source (it tells where the Prince is);
-- the Frog is then sacrificed and the engine asks for the slot (its own freed slot included) and the
-- stance (WEB-023). The step always opens (Bỏ qua at least), so opening it tells the opponent nothing.
local PRINCE = "prince_charming"

function on_activate(ctx)
  ctx.offer{ step = "source", private = true }
end

function choice_options(ctx)
  local opts = {}
  if ctx.has_card("hand", PRINCE) then table.insert(opts, { id = "hand", label = "Từ tay", label_en = "From hand" }) end
  if ctx.has_card("deck", PRINCE) then table.insert(opts, { id = "deck", label = "Từ deck", label_en = "From deck" }) end
  table.insert(opts, { id = "skip", label = "Bỏ qua", label_en = "Skip" })
  return opts
end

function on_choice(ctx, id)
  if id ~= "hand" and id ~= "deck" then return end
  ctx.sacrifice_self()
  ctx.summon_card(id, PRINCE)
end
