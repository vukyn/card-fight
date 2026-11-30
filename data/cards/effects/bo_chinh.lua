-- Bo Chinh (Bồ Chính, MYT, Phe Lạc Hồng, EFX-056). Trên sân: the owner's tokens get +1 ATK.
function on_field(ctx)
  return { grants = { { to = { token = true }, atk = 1 } } }
end
