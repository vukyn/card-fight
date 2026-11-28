-- Cataclysm (EFX-055 card 7). Kích hoạt: destroy every monster on both fields, by effect.
-- The engine walks the caster's side first, then the opponent's, each in slot order; Bất tử does not
-- save, a unit wearing Arcane Ward stays. The gate needs a unit the cast can destroy, so it is never
-- spent on nothing.

local function destroyable(field)
  for _, u in ipairs(field) do
    if not u.effect_immune then return true end
  end
  return false
end

function can_cast(ctx)
  return destroyable(ctx.own_field()) or destroyable(ctx.opp_field())
end

function on_cast(ctx)
  ctx.destroy_all_monsters()
end
