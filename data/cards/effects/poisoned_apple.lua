-- Poisoned Apple (Táo Độc, MYT 89, CRD-017). Khi bị tấn công: while the Evil Queen stands on its
-- owner's field, destroy the attacking monster.
local function queen_on_field(ctx)
  for _, u in ipairs(ctx.own_field()) do
    if u.id == "evil_queen" then
      return true
    end
  end
  return false
end

function can_trigger(ctx)
  return queen_on_field(ctx)
end

function on_trigger(ctx)
  return { destroy = "attacker" }
end
