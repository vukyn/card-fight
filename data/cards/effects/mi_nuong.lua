-- Mi Nuong (Mị Nương, MYT 33, EFX-061, Phe Lạc Hồng). Trên sân: the owner's other Son Tinh and Thuy Tinh
-- get +3 ATK and Bất tử (1). She never gives the aura to herself or to any other monster.
function on_field(ctx)
  return { grants = { { to = { names = { "Son Tinh", "Thuy Tinh" } }, atk = 3, undying = 1 } } }
end
