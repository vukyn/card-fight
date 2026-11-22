function on_destroyed(ctx)
  ctx.offer()
end

function choice_options(ctx)
  local opts = {}
  for _, slot in ipairs(ctx.free_slots(ctx.owner)) do
    table.insert(opts, { id = "attack:" .. slot,  label = "Tấn công, ô " .. (slot + 1) })
    table.insert(opts, { id = "defense:" .. slot, label = "Phòng thủ, ô " .. (slot + 1) })
  end
  if #opts > 0 then table.insert(opts, { id = "skip", label = "Bỏ qua" }) end
  return opts
end

function on_choice(ctx, id)
  if id == "skip" then return end
  local stance, slot = id:match("^(%a+):(%d+)$")
  ctx.summon_token(ctx.owner, tonumber(slot), stance,
    { id = "slime_token", name = "Slime con", atk = 1, def = 1 })
end
