-- Alchemy Furnace / Lò Luyện Đan (continuous spell, Phe Tây Du, EFX-062). Cuối lượt: +1 Kim Đan
-- (up to 3). Mỗi lượt: spend 1 Kim Đan, then heal 3 HP or give one own monster +2 ATK this turn.
-- The Kim Đan is spent in cost(), so a negated activation still loses it (owner decision
-- 2026-11-30); the gate needs one, so use_counter never fails there.
local HEAL = 3
local BOOST = 2
local MAX_OPTIONS = 16

function on_turn_end(ctx)
  ctx.add_counter("elixir")
end

function can_activate(ctx)
  return ctx.counter("elixir") >= 1
end

function cost(ctx)
  return ctx.use_counter("elixir")
end

function on_activate(ctx)
  ctx.offer{ step = "mode" }
end

function choice_options(ctx)
  local options = {}
  if ctx.step == "mode" then
    options[1] = { id = "heal", label = "Hồi 3 HP", label_en = "Heal 3 HP" }
    if #ctx.own_field() > 0 then
      options[2] = { id = "atk", label = "+2 ATK cho 1 quái", label_en = "+2 ATK to 1 monster" }
    end
  else
    for _, unit in ipairs(ctx.own_field()) do
      if #options >= MAX_OPTIONS then break end
      options[#options + 1] = { id = "slot:" .. unit.slot, label = unit.name .. " (ô " .. (unit.slot + 1) .. ")", label_en = unit.name .. " (slot " .. (unit.slot + 1) .. ")", card = unit.id }
    end
  end
  return options
end

function on_choice(ctx, id)
  if id == "heal" then
    ctx.heal(HEAL)
  elseif id == "atk" then
    ctx.offer{ step = "pick" }
  else
    local slot = id:match("^slot:(%d+)$")
    ctx.boost(tonumber(slot), { atk = BOOST, lasts = "turn" })
  end
end
