-- Peach of Immortality (Bàn Đào, MYT instant spell, Phe Tây Du, CRD-016). Cast: heal 4 HP; with Sun Wukong
-- on its owner's field, also draw 2. The gate keeps the spell from being cast for nothing: below full
-- HP, or with Sun Wukong out (then it draws even at full HP, and the heal gains nothing and emits no
-- event). Reads the field in can_cast and on_cast (Lua API v16, v34).
local WUKONG = "sun_wukong"

local function hasWukong(ctx)
  for _, u in ipairs(ctx.own_field()) do
    if u.id == WUKONG then return true end
  end
  return false
end

function can_cast(ctx)
  return ctx.owner_hp() < ctx.max_hp() or hasWukong(ctx)
end

function on_cast(ctx)
  ctx.heal(4)
  if hasWukong(ctx) then
    ctx.draw(ctx.owner, 2)
  end
end
