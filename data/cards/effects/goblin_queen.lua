-- Goblin Queen, Mỗi lượt: its owner may summon a Goblin-faction monster (not a King or a Queen)
-- from the hand. One private step picks the card (it names hand cards); the engine then asks for
-- the slot, then the stance (WEB-023). The step opens whenever a slot is free, even with no
-- soldier in hand, so whether a decision opens tells the opponent nothing about the hand.
local soldiers = { faction = "goblin", except = { "Goblin King", "Goblin Queen" } }

function on_activate(ctx)
  if #ctx.free_slots(ctx.owner) > 0 then
    ctx.offer{ step = "card", private = true }
  end
end

function choice_options(ctx)
  -- Another offer may have filled the last slot since this one was queued. Free slots are
  -- public, so dropping the offer here tells the opponent nothing.
  if #ctx.free_slots(ctx.owner) == 0 then return {} end
  local opts = {}
  for _, c in ipairs(ctx.hand_cards(soldiers)) do
    table.insert(opts, { id = "card:" .. c.id, label = c.name, label_en = c.name, card = c.id })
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
