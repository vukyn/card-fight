-- Clean Slate / Làm Lại Từ Đầu (instant spell, EFX-087, CRD-028): both players discard their whole hand
-- (ctx.discard_hand, Lua API v62: public discard events, Xuống mộ fires), then each draws as many as they
-- discarded, at most 5 (ctx.draw's limit). The caster discards and draws first: since RUL-032 a draw from an
-- empty deck loses, and when both decks run short the first player to draw from an empty one loses.
-- Castable only while the caster holds another card, so it never only refreshes the opponent's hand.
local MAX_DRAW = 5

function can_cast(ctx)
  -- the spell itself is still in hand at gate time
  return ctx.hand_count() >= 2
end

function on_cast(ctx)
  local mine = ctx.discard_hand(ctx.owner)
  local theirs = ctx.discard_hand(1 - ctx.owner)
  if mine > 0 then ctx.draw(ctx.owner, math.min(mine, MAX_DRAW)) end
  if theirs > 0 then ctx.draw(1 - ctx.owner, math.min(theirs, MAX_DRAW)) end
end
