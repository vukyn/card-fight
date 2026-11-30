-- Goblin Elder. Mỗi lượt: sacrifice 1 other own Goblin (Phe Goblin) and draw 1 card.
-- Public decision: one option per such unit, then skip. A token has no faction, so it never counts.
-- The gate needs such a unit, so activating never wastes the once-per-turn use.
local GOBLIN = "goblin"

-- can_activate has no self_slot: the Elder is itself a goblin that own_field lists, so "another"
-- means more than one goblin.
local function goblins(ctx)
  local list = {}
  for _, unit in ipairs(ctx.own_field()) do
    if unit.faction == GOBLIN then table.insert(list, unit) end
  end
  return list
end

function can_activate(ctx)
  return #goblins(ctx) > 1
end

function on_activate(ctx)
  ctx.offer()
end

function choice_options(ctx)
  local opts = {}
  for _, unit in ipairs(goblins(ctx)) do
    if unit.slot ~= ctx.self_slot then
      table.insert(opts, { id = "slot:" .. unit.slot, label = unit.name, label_en = unit.name, card = unit.id })
    end
  end
  if #opts == 0 then return {} end
  table.insert(opts, { id = "skip", label = "Bỏ qua", label_en = "Skip" })
  return opts
end

function on_choice(ctx, id)
  local slot = id:match("^slot:(%d+)$")
  if slot == nil then return end
  ctx.sacrifice(tonumber(slot))
  ctx.draw(ctx.owner, 1)
end
