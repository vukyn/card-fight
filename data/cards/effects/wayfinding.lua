-- Wayfinding (EFX-055 card 2). Kích hoạt: an environment from the deck to the hand, shown to the opponent.
-- The gate reads the owner's own deck (owner decision 2026-11-29), so it is never cast for nothing.
-- One private step: the deck's environment cards by name (at most 15, the 16-option limit with Bỏ qua).
local KIND = "environment"
local MAX = 15

function can_cast(ctx)
  return #ctx.deck_cards{ kind = KIND } > 0
end

function on_cast(ctx)
  ctx.offer{ private = true }
end

function choice_options(ctx)
  local out = {}
  for _, c in ipairs(ctx.deck_cards{ kind = KIND }) do
    if #out >= MAX then break end
    out[#out + 1] = { id = "card:" .. c.id, label = c.name, label_en = c.name, card = c.id }
  end
  out[#out + 1] = { id = "skip", label = "Bỏ qua", label_en = "Skip" }
  return out
end

function on_choice(ctx, id)
  local card = id:match("^card:(.+)$")
  if card then ctx.search(card) end
end
