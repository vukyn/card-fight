-- Blood Price / Giá Máu (instant spell, CRD-029). Cast: a public choice, pay 3 HP and draw 1, or pay 5 HP
-- and draw 2 (owner, 2026-12-05). The HP is paid in on_choice (the price depends on the pick), so a negated
-- cast pays nothing. Castable only while HP is above 3 and the deck holds a card; the 5 HP option is listed
-- only while HP is above 5.
function can_cast(ctx)
  return ctx.owner_hp() > 3 and ctx.deck_count() >= 1
end

function on_cast(ctx)
  ctx.offer{}
end

function choice_options(ctx)
  local options = { { id = "pay3", label = "Trả 3 HP, rút 1 lá", label_en = "Pay 3 HP, draw 1 card" } }
  if ctx.owner_hp() > 5 then
    options[#options + 1] = { id = "pay5", label = "Trả 5 HP, rút 2 lá", label_en = "Pay 5 HP, draw 2 cards" }
  end
  return options
end

function on_choice(ctx, id)
  if id == "pay5" then
    ctx.pay_hp(5)
    ctx.draw(ctx.owner, 2)
  else
    ctx.pay_hp(3)
    ctx.draw(ctx.owner, 1)
  end
end
