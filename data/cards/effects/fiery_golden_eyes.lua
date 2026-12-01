-- Fiery Golden Eyes / Hoả Nhãn Kim Tinh (trap, Phe Tây Du, EFX-063). Khi đối thủ Triệu hồi thường:
-- every face-down card of the summoner is shown to both seats until it leaves the field; it can
-- still fire. The window opens only while the opponent has a face-down card to reveal.
function can_trigger(ctx)
  for _, s in ipairs(ctx.spell_cards()) do
    if s.player ~= ctx.owner and s.face_down then
      return true
    end
  end
  return false
end

function on_trigger(ctx)
  return { reveal_sets = true }
end
