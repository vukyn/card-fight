-- Heavenly Soldier (Thiên Binh, MYT 47, CRD-040, CRD-041). Xuống theo quân is card data (follow_summon),
-- run by the engine. Xuống mộ: take 1 Phe Tây Du card other than Heavenly Soldier (any kind) from the
-- deck to the hand, so the card helps every Tây Du deck, not only one that runs Tang Sanzang. One private
-- step that always opens, so opening it tells the opponent nothing about the deck: the deck's Tây Du
-- cards, at most 15, plus Bỏ qua always.
local SELF = "heavenly_soldier"
local MAX = 15

function on_graveyard(ctx)
  ctx.offer{ private = true }
end

function choice_options(ctx)
  local out = {}
  for _, c in ipairs(ctx.deck_cards{ kind = "card", faction = "tay_du" } or {}) do
    if #out < MAX and c.id ~= SELF then
      out[#out + 1] = { id = "card:" .. c.id, label = c.name, label_en = c.name, card = c.id }
    end
  end
  out[#out + 1] = { id = "skip", label = "Bỏ qua", label_en = "Skip" }
  return out
end

function on_choice(ctx, id)
  local cid = string.match(id, "^card:(.+)$")
  if cid and cid ~= SELF then ctx.search(cid) end
end
