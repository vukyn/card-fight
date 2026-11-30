-- Dragon Whelp. Tiêu diệt: +1 counter Trưởng thành (at most 2). Mỗi lượt, with 2 of them:
-- sacrifice itself and Special Summon a Legendary Dragon from the hand or the deck. One private
-- step picks the source (it tells what the hand and deck hold); the Whelp is then sacrificed and
-- the engine asks for the slot (its own freed slot included), then the stance (WEB-023). The step
-- always opens (Bỏ qua at least), so opening it tells the opponent nothing.
local DRAGON = "legendary_dragon"

function on_kill(ctx)
  ctx.add_counter("growth")
end

function can_activate(ctx)
  return ctx.counter("growth") >= 2
end

function on_activate(ctx)
  ctx.offer{ step = "source", private = true }
end

function choice_options(ctx)
  local opts = {}
  if ctx.has_card("hand", DRAGON) then table.insert(opts, { id = "hand", label = "Từ tay", label_en = "From hand" }) end
  if ctx.has_card("deck", DRAGON) then table.insert(opts, { id = "deck", label = "Từ deck", label_en = "From deck" }) end
  table.insert(opts, { id = "skip", label = "Bỏ qua", label_en = "Skip" })
  return opts
end

function on_choice(ctx, id)
  if id ~= "hand" and id ~= "deck" then return end
  ctx.sacrifice_self()
  ctx.summon_card(id, DRAGON)
end
