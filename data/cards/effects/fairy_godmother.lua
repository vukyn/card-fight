-- Fairy Godmother (Bà Tiên Đỡ Đầu, MYT 79, CRD-017). Mỗi lượt: Special Summon 1 princess (Cinderella,
-- Snow White or Sleeping Beauty) from the hand. One private step lists the princesses in hand (it names
-- hand cards); the engine then asks for the slot and the stance (WEB-023). The step opens whenever a
-- slot is free, even with no princess in hand (then only Bỏ qua), so it tells the opponent nothing.
local PRINCESSES = { "Cinderella", "Snow White", "Sleeping Beauty" }

function on_activate(ctx)
  if #ctx.free_slots(ctx.owner) > 0 then
    ctx.offer{ step = "card", private = true }
  end
end

function choice_options(ctx)
  -- Another offer may have filled the last slot since this one was queued; free slots are public.
  if #ctx.free_slots(ctx.owner) == 0 then return {} end
  local opts, seen = {}, {}
  for _, name in ipairs(PRINCESSES) do
    for _, c in ipairs(ctx.hand_cards{ name = name }) do
      if not seen[c.id] then
        seen[c.id] = true
        table.insert(opts, { id = "card:" .. c.id, label = c.name, label_en = c.name, card = c.id })
      end
    end
  end
  table.insert(opts, { id = "skip", label = "Bỏ qua", label_en = "Skip" })
  return opts
end

function on_choice(ctx, id)
  local card = id:match("^card:(.+)$")
  if card then
    ctx.summon_card("hand", card)
  end
end
