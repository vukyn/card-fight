-- Heaven's Bounty / Lộc Trời (instant spell, CRD-029). Cast: the opponent draws 3. Since RUL-032 a draw
-- from an empty deck loses, so against a short deck it is a finisher; otherwise it hands them cards.
function on_cast(ctx)
  ctx.draw(1 - ctx.owner, 3)
end
