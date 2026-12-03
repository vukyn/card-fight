-- Eighty-One Tribulations / 81 Kiếp Nạn (EFX-069): each Phe Tây Du monster of yours destroyed adds 1
-- Nạn; at 9 Nạn, draw 3 cards, then the spell goes to the graveyard (retire: no destroy event).
function on_ally_destroyed(ctx)
  if ctx.event.destroyed.faction ~= "tay_du" then
    return
  end
  ctx.add_counter("tribulation")
  if ctx.counter("tribulation") >= 9 then
    ctx.draw(ctx.owner, 3)
    ctx.retire()
  end
end
