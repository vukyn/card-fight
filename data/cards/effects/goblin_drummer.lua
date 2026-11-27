-- Goblin Drummer, Đầu lượt (EFX-050): at its owner's turn start, after the draw, it deals 1
-- damage to the opponent. No decision; it can win the game.
function on_turn_start(ctx)
  ctx.damage(1)
end
