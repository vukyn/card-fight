-- Wolf Pup, Bị phá: its owner may summon another Wolf Pup from the deck. One private step
-- (summon / skip); on summon the engine asks for the slot, then the stance (WEB-023). The step
-- opens whenever a slot is free, even with no Wolf Pup in the deck (then only Bỏ qua is offered),
-- so whether a decision opens tells the opponent nothing about the deck. The dead pup's own slot
-- is already empty, so it counts as free.
function on_destroyed(ctx)
  if #ctx.free_slots(ctx.owner) > 0 then
    ctx.offer{ step = "summon", private = true }
  end
end

function choice_options(ctx)
  -- Another offer may have filled the last slot since this one was queued. Free slots are
  -- public, so dropping the offer here tells the opponent nothing.
  if #ctx.free_slots(ctx.owner) == 0 then return {} end
  local opts = {}
  if ctx.has_card("deck", "wolf_pup") then
    table.insert(opts, { id = "summon", label = "Triệu hồi Wolf Pup từ deck", label_en = "Summon Wolf Pup from deck" })
  end
  table.insert(opts, { id = "skip", label = "Bỏ qua", label_en = "Skip" })
  return opts
end

function on_choice(ctx, id)
  if id == "summon" then
    ctx.summon_card("deck", "wolf_pup")
  end
end
