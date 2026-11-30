-- Jade Emperor (Ngọc Hoàng, MYT, Phe Tây Du, CRD-016).
-- Khi được Triệu hồi thường: may Triệu hồi ĐB Erlang Shen or Nezha from the hand or the deck. One
-- private step picks the card and where it comes from; the engine then asks for the slot and the
-- stance (WEB-023). The step opens whenever a slot is free, even with neither card anywhere (then
-- only Bỏ qua), so whether a decision opens tells the opponent nothing about the hand or the deck.
-- A card placed this way is a Special Summon, so Erlang Shen's own Khi được Triệu hồi thường
-- (the hound) does not fire.
local TARGETS = {
  { id = "erlang_shen", name = "Erlang Shen" },
  { id = "nezha", name = "Nezha" },
}

function on_summoned(ctx)
  if #ctx.free_slots(ctx.owner) > 0 then
    ctx.offer{ private = true }
  end
end

function choice_options(ctx)
  -- Another offer may have filled the last slot since this one was queued. Free slots are public.
  if #ctx.free_slots(ctx.owner) == 0 then return {} end
  local opts = {}
  for _, target in ipairs(TARGETS) do
    if ctx.has_card("hand", target.id) then
      table.insert(opts, { id = "hand:" .. target.id, label = target.name .. " từ tay", label_en = target.name .. " from hand", card = target.id })
    end
    if ctx.has_card("deck", target.id) then
      table.insert(opts, { id = "deck:" .. target.id, label = target.name .. " từ deck", label_en = target.name .. " from deck", card = target.id })
    end
  end
  table.insert(opts, { id = "skip", label = "Bỏ qua", label_en = "Skip" })
  return opts
end

function on_choice(ctx, id)
  local zone, card = id:match("^(%a+):([%w_]+)$")
  if zone == "hand" or zone == "deck" then
    ctx.summon_card(zone, card)
  end
end
