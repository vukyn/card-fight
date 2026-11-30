-- Baby Goblin, Khi được Triệu hồi thường: its owner may summon another Baby Goblin from the hand
-- or the deck. One private step picks the source (it tells whether the hand and the deck hold
-- one); the engine then asks for the slot, then the stance (WEB-023). The step opens whenever a
-- slot is free, even with no Baby Goblin anywhere, so whether a decision opens tells the opponent
-- nothing.
function on_summoned(ctx)
  if #ctx.free_slots(ctx.owner) > 0 then
    ctx.offer{ step = "source", private = true }
  end
end

function choice_options(ctx)
  -- Another offer may have filled the last slot since this one was queued. Free slots are
  -- public, so dropping the offer here tells the opponent nothing.
  if #ctx.free_slots(ctx.owner) == 0 then return {} end
  local opts = {}
  if ctx.has_card("hand", "baby_goblin") then table.insert(opts, { id = "hand", label = "Từ tay", label_en = "From hand" }) end
  if ctx.has_card("deck", "baby_goblin") then table.insert(opts, { id = "deck", label = "Từ deck", label_en = "From deck" }) end
  table.insert(opts, { id = "skip", label = "Bỏ qua", label_en = "Skip" })
  return opts
end

function on_choice(ctx, id)
  if id == "hand" or id == "deck" then
    ctx.summon_card(id, "baby_goblin")
  end
end
