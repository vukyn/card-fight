-- Warding Charm / Bùa Hộ Thân (trap, Khi bị tấn công or Khi đối thủ kích hoạt hiệu ứng, EFX-055). Either window: until the end of this turn you take no damage (battle or effect; HP costs are not damage).
-- No can_trigger: either window opens once the trap was set in an earlier turn. The engine
-- applies the ward (see TrapResult.Ward / ChainTrapResult.Ward) for the rest of the turn.
function on_trigger(ctx)
  return { ward = "damage" }
end
