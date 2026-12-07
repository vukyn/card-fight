-- Bookworm / Mọt Sách (monster 1/1, EFX-084, CRD-028). Khi được Triệu hồi thường: the opponent sends the top 3
-- cards of their deck to the graveyard (ctx.mill_opp, public mill events; a short deck mills what it holds).
function on_summoned(ctx)
  ctx.mill_opp(3)
end
