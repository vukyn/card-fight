-- Fails if any state survives from an earlier call.
if seen then error("state leaked between calls") end
seen = true

function on_destroyed(ctx)
  if count then error("state leaked between calls") end
  count = 1
  ctx.draw(ctx.owner, 1)
end
