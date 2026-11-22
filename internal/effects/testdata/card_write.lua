function on_destroyed(ctx)
  local c = ctx.card
  if c.id ~= "probe" or c.name ~= "Probe" or c.atk ~= 2 or c.def ~= 1 then
    error("bad card copy")
  end
  c.id, c.name, c.atk, c.def = "x", "x", 99, 99
  ctx.card = nil
  ctx.draw(ctx.owner, 1)
end
