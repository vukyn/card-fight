-- Goblin Queen, Mỗi lượt: its owner may summon a Goblin-faction monster (not a King or a Queen) from the
-- hand, in three steps: the card (private: it names hand cards), the slot, the stance.
-- The first step opens whenever a slot is free, even with no soldier in hand, so whether a
-- decision opens tells the opponent nothing about the hand.
local soldiers = { faction = "goblin", except = { "Goblin King", "Goblin Queen" } }

function on_activate(ctx)
  if #ctx.free_slots(ctx.owner) > 0 then
    ctx.offer{ step = "card", private = true }
  end
end

function choice_options(ctx)
  local opts = {}
  if ctx.step == "card" then
    -- Another offer may have filled the last slot since this one was queued. Free slots are
    -- public, so dropping the offer here tells the opponent nothing.
    if #ctx.free_slots(ctx.owner) == 0 then return {} end
    for _, c in ipairs(ctx.hand_cards(soldiers)) do
      table.insert(opts, { id = "card:" .. c.id, label = c.name })
    end
    table.insert(opts, { id = "skip", label = "Bỏ qua" })
  elseif ctx.step:match("^slot:") then
    for _, slot in ipairs(ctx.free_slots(ctx.owner)) do
      table.insert(opts, { id = "slot:" .. slot, label = "Ô " .. (slot + 1) })
    end
  elseif ctx.step:match("^stance:") then
    table.insert(opts, { id = "attack", label = "Tấn công" })
    table.insert(opts, { id = "defense", label = "Phòng thủ" })
  end
  return opts
end

function on_choice(ctx, id)
  if ctx.step == "card" then
    local card = id:match("^card:(.+)$")
    if card then ctx.offer{ step = "slot:" .. card } end
  elseif ctx.step:match("^slot:") then
    local card = ctx.step:match("^slot:(.+)$")
    local slot = id:match("^slot:(%d+)$")
    ctx.offer{ step = "stance:" .. card .. ":" .. slot }
  elseif ctx.step:match("^stance:") then
    local card, slot = ctx.step:match("^stance:(.+):(%d+)$")
    ctx.summon_card("hand", card, tonumber(slot), id)
  end
end
