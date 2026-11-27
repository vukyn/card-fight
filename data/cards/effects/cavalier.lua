-- Cavalier.
-- Khi tấn công: the attacked monster has -3 DEF for that battle only (as Elf Archer).
function on_attack(ctx)
  return { target_def = -3 }
end
