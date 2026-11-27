-- Forest Rain (instant spell). Cast: heal 4 HP. Not castable at full HP, so it is never cast for
-- nothing (as the healers).
function can_cast(ctx)
  return ctx.owner_hp() < ctx.max_hp()
end

function on_cast(ctx)
  ctx.heal(4)
end
