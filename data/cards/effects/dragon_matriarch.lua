-- Dragon Matriarch, Mỗi lượt: Triệu hồi ĐB 1 Dragon Egg from the hand or the deck, in defense.
-- One private step picks the source; the engine then asks for the slot (WEB-023). The gate is
-- "a slot is free": free_slots is not available in a gate, so it compares the own field count
-- (the Matriarch itself included) with max_field. The step opens whenever a slot is free, even
-- with no Egg anywhere (then only Bỏ qua), so whether a decision opens tells the opponent nothing
-- about the hand or the deck.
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
  if #ctx.free_slots(ctx.owner) == 0 then return {} end
  local opts = {}
  if ctx.has_card("hand", "dragon_egg") then
    table.insert(opts, { id = "hand", label = "Từ tay", label_en = "From hand" })
  end
  if ctx.has_card("deck", "dragon_egg") then
    table.insert(opts, { id = "deck", label = "Từ deck", label_en = "From deck" })
  end
  table.insert(opts, { id = "skip", label = "Bỏ qua", label_en = "Skip" })
  return opts
end

function on_choice(ctx, id)
  if id == "hand" or id == "deck" then
    ctx.summon_card(id, "dragon_egg", { stance = "defense" })
  end
end
