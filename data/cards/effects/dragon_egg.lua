-- Dragon Egg, Bị phá: its owner may summon a Dragon Whelp from the hand or the deck, in
-- three steps: the source (private: it tells whether the hand and the deck hold a Whelp),
-- the slot, the stance. The first step opens whenever a slot is free, even with no Whelp
-- anywhere, so whether a decision opens tells the opponent nothing.
function on_destroyed(ctx)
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
    if ctx.has_card("hand", "dragon_whelp") then table.insert(opts, { id = "hand", label = "Từ tay" }) end
    if ctx.has_card("deck", "dragon_whelp") then table.insert(opts, { id = "deck", label = "Từ deck" }) end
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
    ctx.summon_card(zone, "dragon_whelp", tonumber(slot), id)
  end
end
