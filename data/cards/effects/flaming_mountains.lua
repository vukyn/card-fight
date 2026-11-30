-- Flaming Mountains (Hoả Diệm Sơn, environment, Phe Tây Du, EFX-071). The +1 ATK aura is engine
-- data (`environment`). Đầu lượt của đối thủ: 1 damage to the opponent, whose turn is starting
-- (the damage path: a damage ward stops it, and it can end the game). Nothing at its owner's turn.
function on_opp_turn_start(ctx)
  ctx.damage(1)
end
