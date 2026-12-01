-- Son Tinh / Sơn Tinh (monster, Phe Lạc Hồng, RUL-020). Mỗi lượt: lower the Mực nước by 1; the gate
-- keeps the use for a level above 0. Trên sân: +1 DEF for each level, for this unit only (read
-- live, so battle and the Mực nước rule both use it). Rising Mountain checks the id `son_tinh`.
function can_activate(ctx)
  return ctx.water_level() > 0
end

function on_activate(ctx)
  ctx.lower_water(1)
end

function on_field(ctx)
  return { self_def = ctx.water_level() }
end
