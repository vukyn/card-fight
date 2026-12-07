-- Royal Edict / Chiếu Chỉ (instant spell, EFX-080, CRD-028): until the end of the turn every monster on the
-- opponent's field is negated, arrivals included (ctx.negate_opponent_monsters, Lua API v63), and the
-- opponent takes no battle damage this turn. Castable only while the opponent has a monster on the field,
-- so it is never cast for its drawback alone.
function can_cast(ctx)
  return #ctx.opp_field() > 0
end

function on_cast(ctx)
  ctx.negate_opponent_monsters()
end
