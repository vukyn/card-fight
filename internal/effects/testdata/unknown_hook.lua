-- A typo next to a valid hook: on_destroy never fires, so loading must fail.
function on_destroyed(ctx)
  ctx.draw(ctx.owner, 1)
end

function on_destroy(ctx)
  ctx.draw(ctx.owner, 1)
end
