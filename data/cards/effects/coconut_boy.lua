-- Coconut Boy (Sọ Dừa, MYT, Phe Lạc Hồng, CRD-015). Bị phá: its owner draws 1.
function on_destroyed(ctx)
  ctx.draw(ctx.owner, 1)
end
