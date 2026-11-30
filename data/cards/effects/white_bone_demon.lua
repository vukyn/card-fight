-- White Bone Demon (Bạch Cốt Tinh, MYT, Phe Tây Du, CRD-016), Bị phá: its owner may summon another
-- White Bone Demon from the deck (Wolf Pup's step). One private step (summon / skip); on summon the
-- engine asks for the slot, then the stance (WEB-023). The step opens whenever a slot is free, even
-- with no copy left in the deck (then only Bỏ qua is offered), so whether a decision opens tells
-- the opponent nothing about the deck. The dead Demon's own slot is already empty, so it counts as free.
function on_destroyed(ctx)
  if #ctx.free_slots(ctx.owner) > 0 then
    ctx.offer{ step = "summon", private = true }
  end
end

function choice_options(ctx)
  -- Another offer may have filled the last slot since this one was queued. Free slots are public.
  if #ctx.free_slots(ctx.owner) == 0 then return {} end
  local opts = {}
  if ctx.has_card("deck", "white_bone_demon") then
    table.insert(opts, { id = "summon", label = "Triệu hồi White Bone Demon từ deck", label_en = "Summon White Bone Demon from deck" })
  end
  table.insert(opts, { id = "skip", label = "Bỏ qua", label_en = "Skip" })
  return opts
end

function on_choice(ctx, id)
  if id == "summon" then
    ctx.summon_card("deck", "white_bone_demon")
  end
end
