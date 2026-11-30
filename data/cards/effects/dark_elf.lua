-- Dark Elf.
-- Dưới mộ: pay 3 HP (only while HP stays above 3), Triệu hồi ĐB this card from the graveyard
-- in defense. The engine asks for the slot (one free slot places at once; WEB-023). No free slot
-- or too little HP pays nothing.
-- The HP is a cost (RUL-018): `cost` pays it before the link, so a negated activation still paid.
-- It returns false, and no link is built, when there is no slot or HP is 3 or less.
function cost(ctx)
  if #ctx.free_slots(ctx.owner) == 0 or ctx.owner_hp() <= 3 then return false end
  ctx.pay_hp(3)
end

function on_activate(ctx)
  ctx.summon_self({ stance = "defense" })
end
