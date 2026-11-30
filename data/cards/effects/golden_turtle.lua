-- Golden Turtle / Thần Kim Quy (monster, Phe Lạc Hồng, EFX-062). Mỗi lượt: +1 Lẫy on the owner's
-- Divine Crossbow. The gate reads the zone by name: the activation needs a Crossbow below its max
-- (5), so it is never spent for nothing.
local CROSSBOW = "Divine Crossbow"
local MAX_BOLT = 5

function can_activate(ctx)
  local bolts = ctx.spell_counter(CROSSBOW, "bolt")
  return bolts >= 1 and bolts < MAX_BOLT
end

function on_activate(ctx)
  ctx.add_spell_counter(CROSSBOW, "bolt")
end
