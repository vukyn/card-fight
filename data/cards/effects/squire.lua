-- Squire. Cuối lượt: +1 counter Thiện when it did not attack this turn. Tiêu diệt: +1 counter
-- Ác. Both stop at 2. Mỗi lượt, with 2 of a kind: sacrifice itself and Special Summon an Elite
-- Swordsman (2 Thiện) or a Dark Knight (2 Ác) from the hand or the deck. One private step picks
-- the target and source (it tells what the hand and deck hold); the Squire is then sacrificed and
-- the engine asks for the slot (its own freed slot included), then the stance (WEB-023). The step
-- always opens (Bỏ qua at least), so opening it tells the opponent nothing.
local TARGETS = {
  { key = "elite", id = "elite_swordsman", name = "Elite Swordsman", counter = "good" },
  { key = "knight", id = "dark_knight", name = "Dark Knight", counter = "evil" },
}
local ZONES = { { id = "hand", label = "từ tay", label_en = "from hand" }, { id = "deck", label = "từ deck", label_en = "from deck" } }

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

function choice_options(ctx)
  local opts = {}
  for _, t in ipairs(TARGETS) do
    if ctx.counter(t.counter) >= 2 then
      for _, z in ipairs(ZONES) do
        if ctx.has_card(z.id, t.id) then
          table.insert(opts, { id = t.key .. ":" .. z.id, label = t.name .. ", " .. z.label, label_en = t.name .. ", " .. z.label_en, card = t.id })
        end
      end
    end
  end
  table.insert(opts, { id = "skip", label = "Bỏ qua", label_en = "Skip" })
  return opts
end

function on_choice(ctx, id)
  local key, zone = id:match("^(%a+):(%a+)$")
  if key == nil then return end
  ctx.sacrifice_self()
  ctx.summon_card(zone, target(key).id)
end
