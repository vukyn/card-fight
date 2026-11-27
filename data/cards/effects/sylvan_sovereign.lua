-- Sylvan Sovereign. Khi hồi máu: the opponent loses as much HP as the owner just healed.
-- ctx.damage takes 1-9, so a larger amount is dealt in several calls; a call that removes
-- nothing means the game is over.
function on_heal(ctx, amount)
  local left = amount
  while left > 0 do
    local n = math.min(left, 9)
    if ctx.damage(n) == 0 then
      return
    end
    left = left - n
  end
end
