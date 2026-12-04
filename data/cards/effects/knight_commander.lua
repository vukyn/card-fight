-- Knight Commander (RUL-016). Summoned only by a Triệu hồi thường that sacrifices one Elite
-- Swordsman and one Dark Knight (card data: cost.sacrifice_all, no_special_summon); it carries
-- both of their continuous / battle effects.
-- Khi tấn công: the attacked monster has -2 ATK and -2 DEF for that battle only (Dark Knight's before CRD-021).
-- Trên sân: +1 ATK to every other monster of its owner's, nothing to itself (Elite Swordsman).
function on_attack(ctx)
  return { target_atk = -2, target_def = -2 }
end

function on_field(ctx)
  return { self = 0, others = 1 }
end
