-- Square Rice Cake (Bánh Chưng, MYT instant, Phe Lạc Hồng, CRD-015). Cast: heal 3 HP, then draw 1.
-- Not castable at full HP, so it is never cast for nothing (as Forest Rain).
function can_cast(ctx)
  return ctx.owner_hp() < ctx.max_hp()
end

function on_cast(ctx)
  ctx.heal(3)
  ctx.draw(ctx.owner, 1)
end
