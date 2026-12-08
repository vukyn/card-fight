-- Prince Charming (Hoàng Tử, MYT 84, CRD-017). Mỗi lượt: Special Summon Sleeping Beauty or Snow White
-- from the owner's graveyard. The graveyard is public, so the pick is a public step with no skip; the
-- gate needs a free slot and one of them in the graveyard, so an activation is never wasted.
local PRINCESSES = { "Sleeping Beauty", "Snow White" }

local function sleepers(ctx)
  local out, seen = {}, {}
  for _, name in ipairs(PRINCESSES) do
    for _, c in ipairs(ctx.grave_cards{ name = name }) do
      if not c.no_special_summon and not seen[c.id] then
        seen[c.id] = true
        table.insert(out, c)
      end
    end
  end
  return out
end

function can_activate(ctx)
  return #ctx.own_field() < ctx.max_field() and #sleepers(ctx) > 0
end

function on_activate(ctx)
  ctx.offer{ step = "card" }
end

function choice_options(ctx)
  if #ctx.free_slots(ctx.owner) == 0 then return {} end
  local opts = {}
  for _, c in ipairs(sleepers(ctx)) do
    table.insert(opts, { id = "card:" .. c.id, label = c.name, label_en = c.name, card = c.id })
  end
  return opts
end

function on_choice(ctx, id)
  local card = id:match("^card:(.+)$")
  if card then
    ctx.summon_card("grave", card)
  end
end
