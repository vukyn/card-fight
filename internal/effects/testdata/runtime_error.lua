function on_destroyed(ctx)
  ctx.draw(ctx.owner, 1)
  error("boom")
end
