-- Treant. Mỗi lượt: sacrifice 1 other own unit and heal HP equal to its printed DEF.
-- Public decision: one option per other own unit (a token counts), then skip. The gate needs
-- another unit and missing HP, so activating never wastes the once-per-turn use.

function can_activate(ctx)
  -- can_activate has no self_slot: own_field lists the Treant too, so "another unit" means more than one.
  return #ctx.own_field() > 1 and ctx.owner_hp() < ctx.max_hp()
end

function on_activate(ctx)
  ctx.offer()
end

function choice_options(ctx)
  local opts = {}
  for _, unit in ipairs(ctx.own_field()) do
    if unit.slot ~= ctx.self_slot then
      table.insert(opts, { id = "slot:" .. unit.slot, label = unit.name .. " (DEF " .. unit.def .. ")", label_en = unit.name .. " (DEF " .. unit.def .. ")", card = unit.id })
    end
  end
  if #opts == 0 then return {} end
  table.insert(opts, { id = "skip", label = "Bỏ qua", label_en = "Skip" })
  return opts
end

function on_choice(ctx, id)
  local slot = id:match("^slot:(%d+)$")
  if slot == nil then return end
  local def = ctx.sacrifice(tonumber(slot))
  if def >= 1 then ctx.heal(def) end
end
