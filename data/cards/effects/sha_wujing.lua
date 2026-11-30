-- Sha Wujing (Sa Tăng, MYT, Phe Tây Du, CRD-016). Bị phá: its owner draws 1.
function on_destroyed(ctx)
  ctx.draw(ctx.owner, 1)
end
