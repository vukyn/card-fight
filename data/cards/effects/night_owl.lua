-- Night Owl / Cú Mèo Canh Đêm (from_hand monster, RUL-030, EFX-082): only on the opponent's turn
-- (ctx.is_opp_turn(), Lua API v64) and only in the chain window (never the third-summon window,
-- EFX-078). Until the end of the turn the owner draws 1 each time the opponent Special Summons a
-- monster, tokens included, at most 2 times.
function can_trigger(ctx)
  return ctx.event.kind == "chain" and ctx.is_opp_turn()
end

function on_trigger(ctx)
  return { summon_draw = 2 }
end
