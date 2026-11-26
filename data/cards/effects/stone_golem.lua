-- Stone Golem, Bị phá: its owner gets two "Rubble" tokens in defense, in the lowest free
-- slots (the Golem's own slot is already empty, so it counts). One free slot gives one
-- token, none gives nothing. Compulsory, so no decision.
function on_destroyed(ctx)
  local free = ctx.free_slots(ctx.owner)
  for i = 1, math.min(2, #free) do
    ctx.summon_token(ctx.owner, free[i], "defense", { id = "rubble_token" })
  end
end
