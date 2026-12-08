-- Hung King's Offering (Lễ Vật Vua Hùng, MYT instant, Phe Lạc Hồng, CRD-015). Cast: draw 1; with
-- Hung King XVIII on its owner's field, also heal 3 HP and draw 1 more. Reads the field in on_cast
-- (Lua API v34). Hung King XVIII shipped with EFX-058 (MYT 26); this checks its card id.
local KING = "hung_king_xviii"

function on_cast(ctx)
  ctx.draw(ctx.owner, 1)
  for _, u in ipairs(ctx.own_field()) do
    if u.id == KING then
      ctx.heal(3)
      ctx.draw(ctx.owner, 1)
      return
    end
  end
end
