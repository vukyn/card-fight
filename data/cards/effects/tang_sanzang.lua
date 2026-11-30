-- Tang Sanzang (Đường Tăng, MYT, Phe Tây Du, EFX-056). Trên sân: the owner's Sun Wukong, Zhu Bajie
-- and Sha Wujing get +2 ATK (a targeted grant by English name); Tang Sanzang itself gets nothing.
function on_field(ctx)
  return { grants = { { to = { names = { "Sun Wukong", "Zhu Bajie", "Sha Wujing" } }, atk = 2 } } }
end
