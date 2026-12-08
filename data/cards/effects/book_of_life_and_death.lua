-- Book of Life and Death / Sổ Sinh Tử (EFX-092). Lasts 3 turns (card data), castable with no gate
-- (EFX-092 ruling, 2026-12-08). Each own Journey West monster destroyed goes from the graveyard back to
-- the hand (grave_to_hand takes the newest copy here: the card that just arrived). A token has no
-- faction, and a foreign unit goes to its owner's graveyard (RUL-021), so neither comes back.
function on_ally_destroyed(ctx)
  local destroyed = ctx.event.destroyed
  if destroyed.faction ~= "tay_du" or destroyed.owner ~= ctx.owner then return end
  for _, card in ipairs(ctx.grave_cards{ faction = "tay_du" }) do
    if card.id == destroyed.id then
      ctx.grave_to_hand(destroyed.id)
      return
    end
  end
end
