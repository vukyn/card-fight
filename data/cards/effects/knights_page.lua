-- Knight's Page, Bị phá: its owner may summon a Squire from the deck, in one private step
-- (slot and stance together). The step opens whenever a slot is free, even with no Squire in the
-- deck (then only Bỏ qua is offered), so whether a decision opens tells the opponent nothing.
function on_destroyed(ctx)
  if #ctx.free_slots(ctx.owner) > 0 then
    ctx.offer{ step = "summon", private = true }
  end
end

function choice_options(ctx)
  local free = ctx.free_slots(ctx.owner)
  if #free == 0 then return {} end
  local opts = {}
  if ctx.has_card("deck", "squire") then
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
  ctx.summon_card("deck", "squire", tonumber(slot), stance)
end
