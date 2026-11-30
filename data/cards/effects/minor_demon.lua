-- Minor Demon (Tiểu Yêu, MYT, Phe Tây Du, CRD-016). Xuống mộ: its owner draws 1, whether it was
-- destroyed on the field or discarded in the End phase (as Goblin Scout).
function on_graveyard(ctx)
  ctx.draw(ctx.owner, 1)
end
