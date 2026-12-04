-- Dark Forest (Khu Rừng Tối, environment, Phe Cổ Tích, MYT 78, CRD-011). No aura. Mỗi lượt: place 1 Wolf
-- Cub token on an empty slot; the engine asks the slot and the stance (WEB-023). The gate is "a slot is
-- free": free_slots is not available in a gate, so it compares the own field count with max_field.
function can_activate(ctx)
  return #ctx.own_field() < ctx.max_field()
end

function on_activate(ctx)
  ctx.summon_token(ctx.owner, { id = "wolf_cub_token" })
end
