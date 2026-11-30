-- Heaven's Net / Thiên La Địa Võng (trap, Khi bị tấn công). Only a direct attack on its owner opens
-- it (a monster target never does): the attack is cancelled, and when the attacking monster has Bay
-- it is destroyed too, by effect (so Arcane Ward keeps it, v38). No stance change.
function can_trigger(ctx)
  return ctx.event.target == nil
end

function on_trigger(ctx)
  if ctx.event.attacker.flying then
    return { cancel = true, destroy = "attacker" }
  end
  return { cancel = true }
end
