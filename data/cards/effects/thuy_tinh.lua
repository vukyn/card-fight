-- Thuy Tinh / Thủy Tinh (monster, Phe Lạc Hồng, RUL-020). Đầu lượt: raise the Mực nước by 1. The
-- immunity to the water's Thu hồi is card data (`water_immune`), not a script.
function on_turn_start(ctx)
  ctx.raise_water(1)
end
