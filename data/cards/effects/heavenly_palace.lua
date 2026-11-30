-- Heavenly Palace (Thiên Đình, environment, Phe Tây Du, CRD-016). The +1 ATK aura is engine data
-- (`environment`). Mỗi lượt: place 1 Heavenly Guard token on an empty slot; the engine asks for the
-- slot and the stance (WEB-023). The gate is "a slot is free": free_slots is not available in a gate,
-- so it compares the own field count with max_field, and an activation is never wasted on a full field.
function can_activate(ctx)
  return #ctx.own_field() < ctx.max_field()
end

function on_activate(ctx)
  ctx.summon_token(ctx.owner, { id = "heavenly_guard_token" })
end
