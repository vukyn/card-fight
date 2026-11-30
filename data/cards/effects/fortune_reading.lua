-- Fortune Reading (EFX-055 card 11). Kích hoạt: reveal the top 3 of the owner's deck to both seats,
-- take one of them to the hand; the engine shuffles the rest when the decision closes.
-- Public step: the revealed cards are on the table for both sides anyway.
local COUNT = 3

function can_cast(ctx)
  return ctx.deck_count() >= COUNT
end

function on_cast(ctx)
  ctx.reveal_top(COUNT)
  ctx.offer{ step = "pick" }
end

function choice_options(ctx)
  local out = {}
  for _, c in ipairs(ctx.revealed()) do
    out[#out + 1] = { id = "top:" .. c.pos, label = c.name, label_en = c.name, card = c.id }
  end
  if #out == 0 then return {} end
  out[#out + 1] = { id = "skip", label = "Bỏ qua", label_en = "Skip" }
  return out
end

function on_choice(ctx, id)
  local pos = id:match("^top:(%d+)$")
  if pos then ctx.take_revealed(tonumber(pos)) end
end
