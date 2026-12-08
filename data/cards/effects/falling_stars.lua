-- Falling Stars / Mưa Sao Băng (trap, Khi đối thủ Triệu hồi lá thứ 3 trong lượt, EFX-078, EFX-079).
-- Destroys every monster the opponent summoned this turn, through the effect-destroy path. No
-- can_trigger: the window opens whenever it was set in an earlier turn.
function on_trigger(ctx)
  return { destroy_summoned = true }
end
