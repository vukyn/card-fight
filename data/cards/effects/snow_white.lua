-- Snow White (Bạch Tuyết, MYT 84, CRD-017). Khi được Triệu hồi thường: one Dwarf token in defense on
-- every empty slot of its owner. Every empty slot is filled, so there is no slot step.
function on_summoned(ctx)
  for _, slot in ipairs(ctx.free_slots(ctx.owner)) do
    ctx.summon_token(ctx.owner, slot, "defense", { id = "dwarf_token" })
  end
end
