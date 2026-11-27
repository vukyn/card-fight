-- Goblin Trap / Bẫy Goblin (trap, Khi đối thủ Triệu hồi thường, EFX-033). Right after the opponent's
-- Triệu hồi thường, before the summoned monster's own Khi được Triệu hồi thường: that monster goes
-- back to its owner's hand, or is destroyed instead while the trap's owner has a Phe Goblin
-- monster on the field (a token never counts: it has no faction). Any monster, any ATK; any deck
-- may run it. The engine applies the result; this hook only decides which.
function on_trigger(ctx)
  for _, unit in ipairs(ctx.own_field()) do
    if unit.faction == "goblin" then
      return { summoned = "destroy" }
    end
  end
  return { summoned = "return" }
end
