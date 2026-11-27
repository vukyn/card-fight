-- Vine Trap / Bẫy Dây Leo (trap, Khi bị tấn công, EFX-034). When the opponent attacks (a monster
-- of yours or your HP directly): cancel that attack, and the attacking monster goes to Phòng thủ.
-- No can_trigger: every attack opens the window once the trap was set in an earlier turn. The
-- engine applies the result: the cancelled attack counts as the attacker's attack (owner option
-- A, 2026-11-28) and nothing of it happens; the attacker can switch back on its owner's next turn.
function on_trigger(ctx)
  return { cancel = true, attacker_stance = "defense" }
end
