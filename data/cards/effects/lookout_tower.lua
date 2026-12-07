-- Lookout Tower / Chòi Canh (continuous spell, 3 turns, EFX-082): draws 1 on the opponent's FIRST Special
-- Summon of each opponent turn. ctx.event = { count, card, opp_turn }; count is the opponent's Special
-- Summons so far this turn, this one included.
function on_opp_special_summon(ctx)
  if ctx.event.opp_turn and ctx.event.count == 1 then
    ctx.draw(ctx.owner, 1)
  end
end
