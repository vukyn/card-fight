-- Typhoon / Cuồng Phong (instant spell, CRD-029): a stronger Gust at a price. Pay 4 HP (the `cost` hook,
-- RUL-018: paid before the link, so a negated cast still paid), then destroy every Phép/Bẫy card on the
-- opponent's field, face-down traps and the environment included, with no confirm step (`destroy_spell` in
-- on_cast, Lua API v58). Castable only while HP is above 4 and the opponent has a Phép/Bẫy card.
local function opponent_spells(ctx)
  local out = {}
  for _, spell in ipairs(ctx.spell_cards()) do
    if spell.player ~= ctx.owner then out[#out + 1] = spell end
  end
  return out
end

function can_cast(ctx)
  return ctx.owner_hp() > 4 and #opponent_spells(ctx) > 0
end

function cost(ctx)
  ctx.pay_hp(4)
end

function on_cast(ctx)
  -- Re-read after each destroy: a zone emptied by an earlier destroy is skipped.
  for _ = 1, 8 do
    local left = opponent_spells(ctx)
    if #left == 0 then return end
    ctx.destroy_spell(left[1].player, left[1].zone)
  end
end
