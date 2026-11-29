-- Dark Elf.
-- Dưới mộ: pay 3 HP (only while HP stays above 3), Triệu hồi ĐB this card from the graveyard
-- in defense. The engine asks for the slot (one free slot places at once; WEB-023). No free slot
-- or too little HP pays nothing.
function on_activate(ctx)
  if #ctx.free_slots(ctx.owner) == 0 then return end
  if ctx.owner_hp() <= 3 then return end
  ctx.pay_hp(3)
  ctx.summon_self({ stance = "defense" })
end
