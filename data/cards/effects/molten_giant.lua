-- Molten Giant / Khổng Lồ Dung Nham (BAS 73, EFX-077): at the start of the turn of the player
-- whose field it stands on, that player loses 2 HP.
function on_controller_turn_start(ctx)
	ctx.lose_hp(2)
end
