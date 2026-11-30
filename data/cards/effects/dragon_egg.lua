-- Dragon Egg, Bị phá: its owner may summon a Dragon Whelp from the hand or the deck. One private
-- step picks the source (it tells whether the hand and the deck hold a Whelp); the engine then
-- asks for the slot, then the stance (WEB-023). The step opens whenever a slot is free, even with
-- no Whelp anywhere, so whether a decision opens tells the opponent nothing.
function on_destroyed(ctx)
  if #ctx.free_slots(ctx.owner) > 0 then
    ctx.offer{ step = "source", private = true }
  end
end

function choice_options(ctx)
  -- Another offer may have filled the last slot since this one was queued. Free slots are
  -- public, so dropping the offer here tells the opponent nothing.
  if #ctx.free_slots(ctx.owner) == 0 then return {} end
  local opts = {}
  if ctx.has_card("hand", "dragon_whelp") then table.insert(opts, { id = "hand", label = "Từ tay", label_en = "From hand" }) end
  if ctx.has_card("deck", "dragon_whelp") then table.insert(opts, { id = "deck", label = "Từ deck", label_en = "From deck" }) end
  table.insert(opts, { id = "skip", label = "Bỏ qua", label_en = "Skip" })
  return opts
end

function on_choice(ctx, id)
  if id == "hand" or id == "deck" then
    ctx.summon_card(id, "dragon_whelp")
  end
end
