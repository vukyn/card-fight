-- Mai An Tiem (Mai An Tiêm, MYT, Phe Lạc Hồng, CRD-015). Cuối lượt: if it did not attack this turn,
-- its owner draws 1 (the castaway who lived off the island instead of fighting).
function on_turn_end(ctx)
  if not ctx.attacked then
    ctx.draw(ctx.owner, 1)
  end
end
