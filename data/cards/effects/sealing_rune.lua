-- Sealing Rune / Bùa Phong Ấn (trap, Khi đối thủ kích hoạt hiệu ứng, RUL-018).
-- When the opponent activates an effect: if it is a monster's effect, negate it. The gate reads
-- the link on the chain; a spell's or trap's effect never opens the window.
function can_trigger(ctx)
  return ctx.event.link.card.type == "monster"
end

function on_trigger(ctx)
  return { negate = true }
end
