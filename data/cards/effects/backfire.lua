-- Backfire / Phản Hoả (trap, Khi quái của bạn bị phá trong chiến đấu, EFX-091, CRD-028). When one of your monsters
-- is destroyed in battle: 3 damage to the opponent, through the effect-damage path (Lua API v66 trap result
-- damage). No can_trigger: the window opens whenever it was set in an earlier turn, as for Promise.
function on_trigger(ctx)
  return { damage = 3 }
end
