-- Lucky Rummage (instant spell). Cast: discard 1 card from your hand, then draw 2.
-- The discard is a private decision (options name hand cards); there is no skip.
local DRAW = 2
local MAX_OPTIONS = 16

function can_cast(ctx)
  -- the spell itself is still in hand, so another card needs a hand of at least 2
  return ctx.hand_count() >= 2
end

function on_cast(ctx)
  ctx.offer{ private = true }
end

function choice_options(ctx)
  local options = {}
  for _, card in ipairs(ctx.hand_cards{}) do
    if #options >= MAX_OPTIONS then break end
    options[#options + 1] = { id = card.id, label = card.name, label_en = card.name, card = card.id }
  end
  return options
end

function on_choice(ctx, id)
  ctx.discard(id)
  ctx.draw(ctx.owner, DRAW)
end
