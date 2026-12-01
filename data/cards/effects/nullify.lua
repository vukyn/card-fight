-- Nullify / Hư Không Hoá (trap, Khi đối thủ kích hoạt hiệu ứng, EFX-055).
-- Answers any link on the chain, whatever its card type: no gate. Negates it, then the opponent
-- draws 1 when this link resolves (a negated trap does neither).
function on_trigger(ctx)
  return { negate = true, opp_draw = 1 }
end
