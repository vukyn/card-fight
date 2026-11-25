-- Elite Swordsman.
-- Bị phá: its owner may summon a Squire from the hand, the graveyard or the deck, in three
-- steps: the source (private: it tells which zones hold a Squire), the slot, the stance. The
-- first step opens whenever a slot is free, even with no Squire anywhere, so whether a
-- decision opens tells the opponent nothing.
-- Trên sân: +1 ATK to every other monster of its owner's, nothing to itself.
function on_destroyed(ctx)
  if #ctx.free_slots(ctx.owner) > 0 then
    ctx.offer{ step = "source", private = true }
  end
end

function on_field(ctx)
  return { self = 0, others = 1 }
end

local sources = {
  { id = "hand", label = "Từ tay" },
  { id = "grave", label = "Từ mộ" },
  { id = "deck", label = "Từ deck" },
}

function choice_options(ctx)
  local opts = {}
  if ctx.step == "source" then
    -- Another offer may have filled the last slot since this one was queued. Free slots are
    -- public, so dropping the offer here tells the opponent nothing.
    if #ctx.free_slots(ctx.owner) == 0 then return {} end
    for _, s in ipairs(sources) do
      if ctx.has_card(s.id, "squire") then table.insert(opts, { id = s.id, label = s.label }) end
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
  if ctx.step == "source" then
    if id == "hand" or id == "grave" or id == "deck" then ctx.offer{ step = "slot:" .. id } end
  elseif ctx.step:match("^slot:") then
    local zone = ctx.step:match("^slot:(%a+)$")
    local slot = id:match("^slot:(%d+)$")
    ctx.offer{ step = "stance:" .. zone .. ":" .. slot }
  elseif ctx.step:match("^stance:") then
    local zone, slot = ctx.step:match("^stance:(%a+):(%d+)$")
    ctx.summon_card(zone, "squire", tonumber(slot), id)
  end
end
