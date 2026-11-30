-- Sun Wukong (Tôn Ngộ Không, MYT, Phe Tây Du, CRD-016). Mỗi lượt: place 1 Monkey Clone token on an
-- empty slot; the engine asks for the slot and the stance (WEB-023). The gate is "a slot is free":
-- free_slots is not available in a gate, so it compares the own field count (Wukong itself included)
-- with max_field, and an activation is never wasted on a full field (as Dragon Matriarch).
function can_activate(ctx)
  return #ctx.own_field() < ctx.max_field()
end

function on_activate(ctx)
  ctx.summon_token(ctx.owner, { id = "monkey_clone_token" })
end
