-- Purple-Gold Gourd / Bình Hồ Lô (trap, Phe Tây Du, EFX-073). Khi bị tấn công: the attacking
-- monster is Thu hồi'd into its owner's deck (shuffled; no damage, the attack never resolves). With
-- Golden & Silver Horn Kings on your field the trap also draws 1 card. No gate: every attack opens
-- the window once the trap was set in an earlier turn (a direct attack included).
local HORN_KINGS = "Golden & Silver Horn Kings"

function on_trigger(ctx)
  local result = { attacker = "deck" }
  for _, unit in ipairs(ctx.own_field()) do
    if unit.name == HORN_KINGS then
      result.draw = 1
      break
    end
  end
  return result
end
