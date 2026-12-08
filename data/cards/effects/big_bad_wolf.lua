-- Big Bad Wolf (Sói Già, MYT 74, CRD-011). Khi tấn công: the attacked monster has -4 DEF for that
-- battle only (it floors at 0, and a direct attack has no target, so nothing happens). Tiêu diệt: heal 2 HP;
-- the engine fires it only when the wolf destroys the defender and survives the battle.
function on_attack(ctx)
  return { target_def = -4 }
end

function on_kill(ctx)
  ctx.heal(2)
end
