-- Hungry Ghost / Ma Đói (monster 2/4, EFX-084, CRD-028). Mỗi lượt: the opponent sends the top 2 cards of
-- their deck to the graveyard (ctx.mill_opp). It may still attack. There is no read of the opponent's deck
-- size, so it has no gate; on an empty deck it mills nothing. Balance with Battle Mage (CRD-025).
function on_activate(ctx)
  ctx.mill_opp(2)
end
