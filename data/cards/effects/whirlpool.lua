-- Whirlpool / Xoáy Nước (continuous spell, 3 turns, EFX-084, CRD-028). Đầu lượt của đối thủ: the opponent
-- sends the top 2 cards of their deck to the graveyard (ctx.mill_opp), after their draw. A continuous spell's
-- opp_turn_start is new with Lua API v65.
function on_opp_turn_start(ctx)
  ctx.mill_opp(2)
end
