-- Cursed Spindle / Con Thoi Nguyền Rủa (trap, Phe Cổ Tích, EFX-070). Khi đối thủ Triệu hồi thường: that
-- monster falls asleep, it switches to defense stance and cannot attack until the end of its owner's
-- next turn. No gate: any Normal Summon opens the window once the trap was set in an earlier turn.
function on_trigger(ctx)
  return { summoned = "sleep" }
end
