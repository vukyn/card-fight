-- Erlang Shen (Nhị Lang Thần, MYT, Phe Tây Du, CRD-016).
-- Khi được Triệu hồi thường: place 1 Celestial Hound token; the engine asks for the slot and the stance
-- (WEB-023). Only a Normal Summon fires it, so an effect placement brings no hound.
-- Khi tấn công: the attacked monster has -3 DEF for that battle only (as Cavalier).
function on_summoned(ctx)
  ctx.summon_token(ctx.owner, { id = "celestial_hound_token" })
end

function on_attack(ctx)
  return { target_def = -3 }
end
