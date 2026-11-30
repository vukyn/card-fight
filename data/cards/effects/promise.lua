-- Promise / Lời Hẹn Ước (trap, Khi quái của bạn bị phá trong chiến đấu, EFX-064). When one of your
-- monsters is destroyed in battle: the monster that destroyed it is destroyed too. No can_trigger:
-- the window opens whenever it was set in an earlier turn. The engine destroys the killer by effect
-- (so an effect-immune killer stays) and only if it is still on the field.
function on_trigger(ctx)
  return { destroy = "killer" }
end
