-- An Duong Vuong / An Dương Vương (monster, Phe Lạc Hồng, EFX-062). Trên sân: the +2 damage is
-- read by Divine Crossbow itself from its own units' names, so the aura adds no ATK. Bị phá:
-- Triệu hồi ĐB Golden Turtle from the deck; the engine asks slot and stance. No Turtle left in the
-- deck is an ordinary game state, so the refusal is swallowed rather than logged.
function on_field(ctx)
  return 0
end

function on_destroyed(ctx)
  pcall(ctx.summon_card, "deck", "golden_turtle")
end
