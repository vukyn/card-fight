-- Squire. Cuối lượt: +1 counter Thiện when it did not attack this turn. Tiêu diệt: +1 counter
-- Ác. Both stop at 2. Mỗi lượt, with 2 of a kind: sacrifice itself and Special Summon an Elite
-- Swordsman (2 Thiện) or a Dark Knight (2 Ác) from the hand or the deck, in three steps: the
-- target and source (private: it tells what the hand and deck hold), the slot, the stance.
-- The first step always opens (Bỏ qua at least), so opening it tells the opponent nothing.
local TARGETS = {
  { key = "elite", id = "elite_swordsman", name = "Elite Swordsman", counter = "good" },
  { key = "knight", id = "dark_knight", name = "Dark Knight", counter = "evil" },
}
local ZONES = { { id = "hand", label = "từ tay" }, { id = "deck", label = "từ deck" } }

local function target(key)
  for _, t in ipairs(TARGETS) do
    if t.key == key then return t end
  end
end

function on_turn_end(ctx)
  if not ctx.attacked then ctx.add_counter("good") end
end

function on_kill(ctx)
  ctx.add_counter("evil")
end

function can_activate(ctx)
  return ctx.counter("good") >= 2 or ctx.counter("evil") >= 2
end

function on_activate(ctx)
  ctx.offer{ step = "pick", private = true }
end

-- slots lists the owner's free slots plus the Squire's own slot, ascending.
local function slots(ctx)
  local out = {}
  for _, s in ipairs(ctx.free_slots(ctx.owner)) do table.insert(out, s) end
  if ctx.self_slot ~= nil then table.insert(out, ctx.self_slot) end
  table.sort(out)
  return out
end

function choice_options(ctx)
  local opts = {}
  if ctx.step == "pick" then
    if #slots(ctx) == 0 then return {} end
    for _, t in ipairs(TARGETS) do
      if ctx.counter(t.counter) >= 2 then
        for _, z in ipairs(ZONES) do
          if ctx.has_card(z.id, t.id) then
            table.insert(opts, { id = t.key .. ":" .. z.id, label = t.name .. ", " .. z.label })
          end
        end
      end
    end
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
  if ctx.step == "pick" then
    local key, zone = id:match("^(%a+):(%a+)$")
    if key then ctx.offer{ step = "slot:" .. key .. ":" .. zone } end
  elseif ctx.step:match("^slot:") then
    local key, zone = ctx.step:match("^slot:(%a+):(%a+)$")
    local slot = id:match("^slot:(%d+)$")
    ctx.offer{ step = "stance:" .. key .. ":" .. zone .. ":" .. slot }
  elseif ctx.step:match("^stance:") then
    local key, zone, slot = ctx.step:match("^stance:(%a+):(%a+):(%d+)$")
    ctx.sacrifice_self()
    ctx.summon_card(zone, target(key).id, tonumber(slot), id)
  end
end
