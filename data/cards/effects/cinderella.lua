-- Cinderella (Lọ Lem, MYT 83, CRD-017). Khi được Triệu hồi thường: Special Summon Prince Charming from
-- the hand or the deck. One private step picks the source (it tells where the Prince is); the engine
-- then asks for the slot and the stance (WEB-023). The step opens whenever a slot is free, even with
-- no Prince held (then only Bỏ qua), so it tells the opponent nothing.
local PRINCE = "prince_charming"

function on_summoned(ctx)
  if #ctx.free_slots(ctx.owner) > 0 then
    ctx.offer{ step = "source", private = true }
  end
end

function choice_options(ctx)
  if #ctx.free_slots(ctx.owner) == 0 then return {} end
  local opts = {}
  if ctx.has_card("hand", PRINCE) then table.insert(opts, { id = "hand", label = "Từ tay", label_en = "From hand" }) end
  if ctx.has_card("deck", PRINCE) then table.insert(opts, { id = "deck", label = "Từ deck", label_en = "From deck" }) end
  table.insert(opts, { id = "skip", label = "Bỏ qua", label_en = "Skip" })
  return opts
end

function on_choice(ctx, id)
  if id == "hand" or id == "deck" then
    ctx.summon_card(id, PRINCE)
  end
end
