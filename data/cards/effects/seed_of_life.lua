-- Seed of Life (equip spell, Phe Rừng only). Khi quái được gắn bị phá: its owner heals 4 HP
-- (EFX-048). It runs before the equip goes to the graveyard, only when the equipped monster is
-- destroyed (battle, Tự huỷ, an effect's destroy): never on Hiến tế, Thu hồi or when the equip
-- itself is destroyed. The heal is partial at the cap and nothing at full HP.
function on_equip_destroyed(ctx)
  ctx.heal(4)
end
