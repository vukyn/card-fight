-- Eighty-One Tribulations / 81 Kiếp Nạn (EFX-069, reworked CRD-039): the journey moves on by itself.
-- Đầu lượt: +1 Nạn; each Phe Tây Du monster of yours destroyed: +1 Nạn. At 3 and at 6 Nạn draw 1; at 9
-- Nạn draw 2, then the spell goes to the graveyard (retire: no destroy event; at Đầu lượt since v73,
-- EFX-094).
local function step(ctx)
  ctx.add_counter("tribulation")
  local n = ctx.counter("tribulation")
  if n == 3 or n == 6 then
    ctx.draw(ctx.owner, 1)
  elseif n >= 9 then
    ctx.draw(ctx.owner, 2)
    ctx.retire()
  end
end

function on_turn_start(ctx)
  step(ctx)
end

function on_ally_destroyed(ctx)
  if ctx.event.destroyed.faction == "tay_du" then
    step(ctx)
  end
end
