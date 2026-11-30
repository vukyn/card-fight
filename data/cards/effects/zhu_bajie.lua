-- Zhu Bajie (Trư Bát Giới, MYT, Phe Tây Du, CRD-016). Cuối lượt: if it did not attack this turn,
-- its owner heals 2 HP (the glutton who rests; as Mai An Tiêm). The heal stops at the maximum.
function on_turn_end(ctx)
  if not ctx.attacked then
    ctx.heal(2)
  end
end
