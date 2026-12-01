-- Tsunami / Sóng Thần (instant spell, Phe Lạc Hồng, RUL-020). Raise the Mực nước by 2; the engine
-- rule then recalls every monster whose DEF is below the new level. Not castable at the top level.
local MAX_WATER = 5

function can_cast(ctx)
  return ctx.water_level() < MAX_WATER
end

function on_cast(ctx)
  ctx.raise_water(2)
end
