-- Goblin King, Trên sân: +1 ATK for every other Goblin-faction monster on its owner's field (the King
-- itself is left out, as its text says "khác", i.e. "ngoại trừ bản thân").
function on_field(ctx)
  return ctx.count_own_field({ faction = "goblin", exclude_self = true })
end
