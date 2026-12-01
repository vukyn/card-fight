-- My Chau / Mị Châu (monster, Phe Lạc Hồng, EFX-063). Trên sân: the exposure of her side's face-down
-- cards is card data (exposes_sets), and Divine Crossbow's +2 is read by its own script from her
-- name, so the aura adds no ATK. Bị phá: one Pearl token; the engine asks the slot and the stance.
function on_field(ctx)
  return 0
end

function on_destroyed(ctx)
  ctx.summon_token(ctx.owner, { id = "pearl_token" })
end
