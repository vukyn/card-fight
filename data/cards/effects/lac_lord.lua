-- Lac Lord (Lạc Tướng, MYT, Phe Lạc Hồng, EFX-056). Trên sân: +1 ATK for each token on its owner's field.
function on_field(ctx)
  return { self = ctx.count_own_field({ token = true }), others = 0 }
end
