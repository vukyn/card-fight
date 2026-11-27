-- Baby Goblin, Khi được Triệu hồi thường: its owner may summon another Baby Goblin from the
-- hand or the deck, in three steps: the source (private: it tells whether the hand and the
-- deck hold one),
-- the slot, the stance. The first step opens whenever a slot is free, even with no Baby Goblin
-- anywhere, so whether a decision opens tells the opponent nothing.
function on_summoned(ctx)
  if #ctx.free_slots(ctx.owner) > 0 then
    ctx.offer{ step = "source", private = true }
  end
end

function choice_options(ctx)
  local opts = {}
  if ctx.step == "source" then
    -- Another offer may have filled the last slot since this one was queued. Free slots are
    -- public, so dropping the offer here tells the opponent nothing.
    if #ctx.free_slots(ctx.owner) == 0 then return {} end
    if ctx.has_card("hand", "baby_goblin") then table.insert(opts, { id = "hand", label = "Từ tay" }) end
    if ctx.has_card("deck", "baby_goblin") then table.insert(opts, { id = "deck", label = "Từ deck" }) end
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
  if ctx.step == "source" then
    if id == "hand" or id == "deck" then ctx.offer{ step = "slot:" .. id } end
  elseif ctx.step:match("^slot:") then
    local zone = ctx.step:match("^slot:(%a+)$")
    local slot = id:match("^slot:(%d+)$")
    ctx.offer{ step = "stance:" .. zone .. ":" .. slot }
  elseif ctx.step:match("^stance:") then
    local zone, slot = ctx.step:match("^stance:(%a+):(%d+)$")
    ctx.summon_card(zone, "baby_goblin", tonumber(slot), id)
  end
end
