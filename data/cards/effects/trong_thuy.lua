-- Trong Thuy (RUL-021): at its owner's turn start it takes one random card from the opponent's
-- hand (the opponent controls the unit); when it leaves the field its owner draws 1.

function on_turn_start(ctx)
  ctx.take_random_opp_hand()
end

function on_leave(ctx)
  ctx.draw(ctx.owner, 1)
end
