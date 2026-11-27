-- Forest Cleric. Mỗi lượt: heal 2 HP, no decision. The gate refuses at full HP, so activating
-- never wastes the once-per-turn use (as Forest Guardian).
function can_activate(ctx)
  return ctx.owner_hp() < ctx.max_hp()
end

function on_activate(ctx)
  ctx.heal(2)
end
