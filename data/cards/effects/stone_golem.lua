-- Stone Golem, Bị phá: its owner gets two "Rubble" tokens in defense. Compulsory: the engine
-- asks for each token's slot (owner decision 2026-11-30, WEB-023); the Golem's own slot is
-- already empty, so it counts. One free slot left places the second at once, none drops it.
function on_destroyed(ctx)
  ctx.summon_token(ctx.owner, { id = "rubble_token" }, { stance = "defense" })
  ctx.summon_token(ctx.owner, { id = "rubble_token" }, { stance = "defense" })
end
