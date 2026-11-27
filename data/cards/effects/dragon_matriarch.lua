-- Dragon Matriarch, Mỗi lượt: Triệu hồi ĐB 1 Dragon Egg from the hand or the deck, in defense, in
-- one private step (source and slot together). The gate is "a slot is free": free_slots is not
-- available in a gate, so it compares the own field count (the Matriarch itself included) with
-- max_field. The step opens whenever a slot is free, even with no Egg anywhere (then only Bỏ qua),
-- so whether a decision opens tells the opponent nothing about the hand or the deck.
function can_activate(ctx)
  return #ctx.own_field() < ctx.max_field()
end

function on_activate(ctx)
  if #ctx.free_slots(ctx.owner) > 0 then
    ctx.offer{ private = true }
  end
end

function choice_options(ctx)
  -- Another offer may have filled the last slot since this one was queued. Free slots are public.
  local free = ctx.free_slots(ctx.owner)
  if #free == 0 then return {} end
  local opts = {}
  for _, slot in ipairs(free) do
    if ctx.has_card("hand", "dragon_egg") then
      table.insert(opts, { id = "hand:" .. slot, label = "Từ tay, ô " .. (slot + 1) })
    end
    if ctx.has_card("deck", "dragon_egg") then
      table.insert(opts, { id = "deck:" .. slot, label = "Từ deck, ô " .. (slot + 1) })
    end
  end
  table.insert(opts, { id = "skip", label = "Bỏ qua" })
  return opts
end

function on_choice(ctx, id)
  local zone, slot = id:match("^(%a+):(%d+)$")
  if zone == nil then return end
  ctx.summon_card(zone, "dragon_egg", tonumber(slot), "defense")
end
