-- Divine Crossbow / Nỏ Thần (continuous spell, Phe Lạc Hồng, EFX-062). Đầu lượt: +1 Lẫy (up to 5,
-- the kind's own max). Mỗi lượt: deal damage equal to the Lẫy plus 2 for each own An Duong Vuong or
-- My Chau, then Lẫy back to 1. The bonus lives here: those two cards only print it. The unit list
-- is readable in a choice hook only, so the activation opens one public step with a single option;
-- the gate (Lẫy >= 1) means a spent activation is never wasted.
local BONUS_NAMES = { ["An Duong Vuong"] = true, ["My Chau"] = true }
local BONUS_EACH = 2

function on_turn_start(ctx)
  ctx.add_counter("bolt")
end

function can_activate(ctx)
  return ctx.counter("bolt") >= 1
end

function on_activate(ctx)
  ctx.offer{}
end

function choice_options(ctx)
  return { { id = "fire", label = "Bắn", label_en = "Fire" } }
end

function on_choice(ctx, id)
  local damage = ctx.counter("bolt")
  for _, unit in ipairs(ctx.own_field()) do
    if BONUS_NAMES[unit.name] then
      damage = damage + BONUS_EACH
    end
  end
  if damage >= 1 then
    ctx.damage(damage)
  end
  ctx.set_counter("bolt", 1)
end
