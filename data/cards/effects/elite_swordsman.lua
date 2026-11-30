-- Elite Swordsman.
-- Bị phá: its owner may summon a Squire from the hand, the graveyard or the deck. One private step
-- picks the source (it tells which zones hold a Squire); the engine then asks for the slot, then
-- the stance (WEB-023). The step opens whenever a slot is free, even with no Squire anywhere, so
-- whether a decision opens tells the opponent nothing.
-- Trên sân: +1 ATK to every other monster of its owner's, nothing to itself.
function on_destroyed(ctx)
  if #ctx.free_slots(ctx.owner) > 0 then
    ctx.offer{ step = "source", private = true }
  end
end

function on_field(ctx)
  return { self = 0, others = 1 }
end

local sources = {
  { id = "hand", label = "Từ tay", label_en = "From hand" },
  { id = "grave", label = "Từ mộ", label_en = "From graveyard" },
  { id = "deck", label = "Từ deck", label_en = "From deck" },
}

function choice_options(ctx)
  -- Another offer may have filled the last slot since this one was queued. Free slots are
  -- public, so dropping the offer here tells the opponent nothing.
  if #ctx.free_slots(ctx.owner) == 0 then return {} end
  local opts = {}
  for _, s in ipairs(sources) do
    if ctx.has_card(s.id, "squire") then table.insert(opts, { id = s.id, label = s.label, label_en = s.label_en }) end
  end
  table.insert(opts, { id = "skip", label = "Bỏ qua", label_en = "Skip" })
  return opts
end

function on_choice(ctx, id)
  if id == "hand" or id == "grave" or id == "deck" then
    ctx.summon_card(id, "squire")
  end
end
