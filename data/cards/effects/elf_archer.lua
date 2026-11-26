-- Elf Archer.
-- Khi tấn công: the attacked monster has -3 DEF for that battle only. It only matters against
-- a monster in defense; an attack-stance target fights on ATK alone.
function on_attack(ctx)
  return { target_def = -3 }
end
