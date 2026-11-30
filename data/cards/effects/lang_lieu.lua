-- Lang Lieu (Lang Liêu, Phe Lạc Hồng, EFX-065). Khi được Triệu hồi thường: a created Square Rice
-- Cake (Bánh Chưng) lands in the owner's hand; a created card vanishes instead of reaching the
-- graveyard or a deck.
function on_summoned(ctx)
  ctx.create_card("square_rice_cake")
end
