-- Wolf Pup, Bị phá: its owner may summon another Wolf Pup from the deck, in one private step
-- (slot and stance together). The step opens whenever a slot is free, even with no Wolf Pup
-- in the deck (then only Bỏ qua is offered), so whether a decision opens tells the opponent
-- nothing about the deck. The dead pup's own slot is already empty, so it counts as free.
function on_destroyed(ctx)
  if #ctx.free_slots(ctx.owner) > 0 then
    ctx.offer{ step = "summon", private = true }
  end
end

function choice_options(ctx)
  -- Another offer may have filled the last slot since this one was queued. Free slots are
  -- public, so dropping the offer here tells the opponent nothing.
  local free = ctx.free_slots(ctx.owner)
  if #free == 0 then return {} end
  local opts = {}
  if ctx.has_card("deck", "wolf_pup") then
    for _, slot in ipairs(free) do
      table.insert(opts, { id = "attack:" .. slot,  label = "Tấn công, ô " .. (slot + 1) })
      table.insert(opts, { id = "defense:" .. slot, label = "Phòng thủ, ô " .. (slot + 1) })
    end
  end
  table.insert(opts, { id = "skip", label = "Bỏ qua" })
  return opts
end

function on_choice(ctx, id)
  if id == "skip" then return end
  local stance, slot = id:match("^(%a+):(%d+)$")
  ctx.summon_card("deck", "wolf_pup", tonumber(slot), stance)
end
