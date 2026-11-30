-- Forest Guardian. Mỗi lượt: sacrifice itself and heal 4 HP. Public decision: heal or skip.
-- The gate refuses at full HP, so activating never wastes the once-per-turn use on nothing.
local HEAL = 4

function can_activate(ctx)
  return ctx.owner_hp() < ctx.max_hp()
end

function on_activate(ctx)
  ctx.offer()
end

function choice_options(ctx)
  return {
    { id = "heal", label = "Hiến tế, hồi " .. HEAL .. " HP", label_en = "Sacrifice, heal " .. HEAL .. " HP" },
    { id = "skip", label = "Bỏ qua", label_en = "Skip" },
  }
end

function on_choice(ctx, id)
  if id ~= "heal" then return end
  ctx.sacrifice_self()
  ctx.heal(HEAL)
end
