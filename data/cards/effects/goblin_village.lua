-- Goblin Village (environment spell). Mỗi lượt, choose 1: special-summon a Goblin-faction monster
-- (not a King or a Queen) from the hand; or sacrifice an own Goblin-faction monster to destroy one
-- of the opponent's Phép/Bẫy cards (environment included).
--
-- Step "pick" (public): summon / destroy / skip, each branch listed only while it can run.
-- Summon branch: Goblin Queen's steps. "card" is private (it names hand cards) and opens whenever
-- a slot is free, even with no Goblin in hand (then only skip), so opening it tells the opponent
-- nothing; then the engine asks for the slot and the stance (WEB-023).
-- Destroy branch: "sac" (public) picks the Goblin, "spell:<slot>" (public) picks the opponent's
-- spell. Nothing is paid until the spell is chosen: the answer sacrifices the Goblin, then
-- destroys the spell, so skipping or a dropped step costs nothing.
-- Every step re-reads the field: a list that became empty drops the offer.
local GOBLIN = "goblin"
local soldiers = { faction = GOBLIN, except = { "Goblin King", "Goblin Queen" } }

-- goblins lists the owner's Goblin-faction units; a token has no faction, so it never counts.
local function goblins(ctx)
  local list = {}
  for _, unit in ipairs(ctx.own_field()) do
    if unit.faction == GOBLIN then table.insert(list, unit) end
  end
  return list
end

-- enemy_spells lists the opponent's Phép/Bẫy and environment cards.
local function enemy_spells(ctx)
  local list = {}
  for _, spell in ipairs(ctx.spell_cards()) do
    if spell.player ~= ctx.owner then table.insert(list, spell) end
  end
  return list
end

-- room reports a free own slot without free_slots, which the gate cannot call.
local function room(ctx)
  return #ctx.own_field() < ctx.max_field()
end

local function can_destroy(ctx)
  return #goblins(ctx) > 0 and #enemy_spells(ctx) > 0
end

function can_activate(ctx)
  return room(ctx) or can_destroy(ctx)
end

function on_activate(ctx)
  ctx.offer{ step = "pick" }
end

local function pick_options(ctx)
  local opts = {}
  if room(ctx) then
    table.insert(opts, { id = "summon", label = "Triệu hồi Goblin từ tay", label_en = "Summon Goblin from hand" })
  end
  if can_destroy(ctx) then
    table.insert(opts, { id = "destroy", label = "Hiến tế Goblin, phá Phép/Bẫy", label_en = "Sacrifice Goblin, destroy Spell/Trap" })
  end
  if #opts == 0 then return {} end
  table.insert(opts, { id = "skip", label = "Bỏ qua", label_en = "Skip" })
  return opts
end

local function sacrifice_options(ctx)
  if #enemy_spells(ctx) == 0 then return {} end
  local opts = {}
  for _, unit in ipairs(goblins(ctx)) do
    table.insert(opts, { id = "sac:" .. unit.slot, label = unit.name .. " (ô " .. (unit.slot + 1) .. ")", label_en = unit.name .. " (slot " .. (unit.slot + 1) .. ")", card = unit.id })
  end
  if #opts == 0 then return {} end
  table.insert(opts, { id = "skip", label = "Bỏ qua", label_en = "Skip" })
  return opts
end

local function spell_options(ctx, slot)
  local still = false
  for _, unit in ipairs(goblins(ctx)) do
    if unit.slot == slot then still = true end
  end
  if not still then return {} end
  local opts = {}
  for _, spell in ipairs(enemy_spells(ctx)) do
    -- A face-down trap has no name to show: name the zone (players count them from 1), as Gust does.
    local name = spell.face_down and ("Lá úp (ô " .. (tonumber(spell.zone) + 1) .. ")") or spell.name
    local nameEN = spell.face_down and ("Face-down (slot " .. (tonumber(spell.zone) + 1) .. ")") or spell.name
    -- A face-down trap names no card: its id is hidden, so only a face-up spell sets `card`.
    table.insert(opts, {
      id = "p" .. spell.player .. ":" .. spell.zone,
      label = name .. " (đối thủ)",
      label_en = nameEN .. " (opponent)",
      card = (not spell.face_down) and spell.id or nil,
    })
  end
  if #opts == 0 then return {} end
  table.insert(opts, { id = "skip", label = "Bỏ qua", label_en = "Skip" })
  return opts
end

function choice_options(ctx)
  local step = ctx.step
  if step == "pick" then return pick_options(ctx) end
  if step == "sac" then return sacrifice_options(ctx) end
  local slot = step:match("^spell:(%d+)$")
  if slot then return spell_options(ctx, tonumber(slot)) end

  local opts = {}
  if step == "card" then
    if #ctx.free_slots(ctx.owner) == 0 then return {} end
    for _, c in ipairs(ctx.hand_cards(soldiers)) do
      table.insert(opts, { id = "card:" .. c.id, label = c.name, label_en = c.name, card = c.id })
    end
    table.insert(opts, { id = "skip", label = "Bỏ qua", label_en = "Skip" })
  end
  return opts
end

function on_choice(ctx, id)
  local step = ctx.step
  if step == "pick" then
    if id == "summon" then
      ctx.offer{ step = "card", private = true }
    elseif id == "destroy" then
      ctx.offer{ step = "sac" }
    end
  elseif step == "sac" then
    local slot = id:match("^sac:(%d+)$")
    if slot then ctx.offer{ step = "spell:" .. slot } end
  elseif step:match("^spell:") then
    local slot = tonumber(step:match("^spell:(%d+)$"))
    local player, zone = id:match("^p([01]):(.+)$")
    if player then
      ctx.sacrifice(slot)
      ctx.destroy_spell(tonumber(player), zone)
    end
  elseif step == "card" then
    local card = id:match("^card:(.+)$")
    if card then ctx.summon_card("hand", card) end
  end
end
