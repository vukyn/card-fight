-- Brick Wall / Bức Tường Gạch (trap, Phe Cổ Tích, EFX-070). Khi bị tấn công: Special Summon Brick House
-- Pig from hand or deck, then the attack moves to it. The gate keeps the window shut unless a pig is
-- there and a slot is free, so the trap is never fired for nothing (free_slots raises in a gate, so it
-- compares the field with max_field).
local PIG = "brick_house_pig"

function can_trigger(ctx)
  if #ctx.own_field() >= ctx.max_field() then
    return false
  end
  return ctx.has_card("hand", PIG) or ctx.has_card("deck", PIG)
end

function on_trigger(ctx)
  return { summon = { id = PIG } }
end
