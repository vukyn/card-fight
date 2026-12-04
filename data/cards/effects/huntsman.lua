-- The Huntsman (Người Thợ Săn, MYT 74, CRD-011). Khi tấn công: the attacked monster has -2 ATK and
-- -2 DEF for that battle only.
function on_attack(ctx)
  return { target_atk = -2, target_def = -2 }
end
