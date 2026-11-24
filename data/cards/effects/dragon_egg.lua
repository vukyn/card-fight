-- Dragon Egg, Bị phá: its owner may summon a Dragon Whelp from the hand or the deck, in
-- any free slot, in either stance, or skip.
function on_destroyed(ctx)
  ctx.offer()
end

function choice_options(ctx)
  local opts = {}
  local slots = ctx.free_slots(ctx.owner)
  for _, zone in ipairs({ "hand", "deck" }) do
    if ctx.has_card(zone, "dragon_whelp") then
      local from = zone == "hand" and "Từ tay" or "Từ deck"
      for _, slot in ipairs(slots) do
        table.insert(opts, { id = zone .. ":attack:" .. slot,  label = from .. ", Tấn công, ô " .. (slot + 1) })
        table.insert(opts, { id = zone .. ":defense:" .. slot, label = from .. ", Phòng thủ, ô " .. (slot + 1) })
      end
    end
  end
  if #opts > 0 then table.insert(opts, { id = "skip", label = "Bỏ qua" }) end
  return opts
end

function on_choice(ctx, id)
  if id == "skip" then return end
  local zone, stance, slot = id:match("^(%a+):(%a+):(%d+)$")
  ctx.summon_card(zone, "dragon_whelp", tonumber(slot), stance)
end
