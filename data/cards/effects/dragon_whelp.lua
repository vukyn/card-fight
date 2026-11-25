-- Dragon Whelp. Tiêu diệt: +1 counter Trưởng thành (at most 2). Mỗi lượt, with 2 of them:
-- sacrifice itself and Special Summon a Legendary Dragon from the hand or the deck, in three
-- steps: the source (private: it tells what the hand and deck hold), the slot, the stance.
-- The first step always opens (Bỏ qua at least), so opening it tells the opponent nothing.
local DRAGON = "legendary_dragon"

function on_kill(ctx)
  ctx.add_counter("growth")
end

function can_activate(ctx)
  return ctx.counter("growth") >= 2
end

function on_activate(ctx)
  ctx.offer{ step = "source", private = true }
end

-- slots lists the owner's free slots plus the Whelp's own slot, ascending.
local function slots(ctx)
  local out = {}
  for _, s in ipairs(ctx.free_slots(ctx.owner)) do table.insert(out, s) end
  if ctx.self_slot ~= nil then table.insert(out, ctx.self_slot) end
  table.sort(out)
  return out
end

function choice_options(ctx)
  local opts = {}
  if ctx.step == "source" then
    if #slots(ctx) == 0 then return {} end
    if ctx.has_card("hand", DRAGON) then table.insert(opts, { id = "hand", label = "Từ tay" }) end
    if ctx.has_card("deck", DRAGON) then table.insert(opts, { id = "deck", label = "Từ deck" }) end
    table.insert(opts, { id = "skip", label = "Bỏ qua" })
  elseif ctx.step:match("^slot:") then
    for _, s in ipairs(slots(ctx)) do
      table.insert(opts, { id = "slot:" .. s, label = "Ô " .. (s + 1) })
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
    ctx.sacrifice_self()
    ctx.summon_card(zone, DRAGON, tonumber(slot), id)
  end
end
