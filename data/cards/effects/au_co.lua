-- Au Co / Âu Cơ (monster, Phe Lạc Hồng, EFX-057). Khi được Triệu hồi thường: one Hundred-Egg Sac,
-- placed by the engine (slot and stance); the sac hatches by its own card data. Xuống mộ: one
-- private step that always opens (so it tells the opponent nothing about the deck) listing the Lạc
-- Hồng spells and traps of the deck, at most 15, plus Bỏ qua; the pick goes to the hand.
local MAX = 15

function on_summoned(ctx)
  ctx.summon_token(ctx.owner, { id = "egg_sac_token" })
end

function on_graveyard(ctx)
  ctx.offer{ private = true }
end

function choice_options(ctx)
  local out, seen = {}, {}
  for _, kind in ipairs({ "spell", "trap" }) do
    for _, c in ipairs(ctx.deck_cards{ kind = kind, faction = "lac_hong" } or {}) do
      if #out < MAX and not seen[c.id] then
        seen[c.id] = true
        out[#out + 1] = { id = "card:" .. c.id, label = c.name, label_en = c.name, card = c.id }
      end
    end
  end
  out[#out + 1] = { id = "skip", label = "Bỏ qua", label_en = "Skip" }
  return out
end

function on_choice(ctx, id)
  local cid = string.match(id, "^card:(.+)$")
  if cid then ctx.search(cid) end
end
