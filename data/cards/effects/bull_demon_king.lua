-- Bull Demon King (Ngưu Ma Vương, MYT, Phe Tây Du, EFX-056). Tiêu diệt: +1 ATK.
-- Trên sân: the owner's Princess Iron Fan and Red Boy get +2 ATK (a targeted grant by English name).
function on_kill(ctx)
  ctx.add_atk(1)
end

function on_field(ctx)
  return { grants = { { to = { names = { "Princess Iron Fan", "Red Boy" } }, atk = 2 } } }
end
