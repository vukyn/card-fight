-- Spider Web / Tơ Nhện (trap, Phe Tây Du, EFX-070). Khi bị tấn công: the attack is cancelled and the
-- attacking monster cannot attack until the end of its owner's next turn. No gate: every attack opens
-- the window once the trap was set in an earlier turn (a direct attack included).
function on_trigger(ctx)
  return { cancel = true, lock_attacker = true }
end
