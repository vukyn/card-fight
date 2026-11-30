-- Taishang Laojun (Thái Thượng Lão Quân, MYT, Phe Tây Du, CRD-016). Mỗi lượt: sacrifice 1 other
-- own unit and draw 2 cards. Public decision: one option per other own unit (a token counts, any
-- faction), then skip. The gate needs another unit, so activating never wastes the once-per-turn use.

function can_activate(ctx)
  -- can_activate has no self_slot: own_field lists the Laojun too, so "another unit" means more than one.
  return #ctx.own_field() > 1
end

function on_activate(ctx)
  ctx.offer()
end

function choice_options(ctx)
  local opts = {}
  for _, unit in ipairs(ctx.own_field()) do
    if unit.slot ~= ctx.self_slot then
      table.insert(opts, { id = "slot:" .. unit.slot, label = unit.name .. " (ô " .. (unit.slot + 1) .. ")", label_en = unit.name .. " (slot " .. (unit.slot + 1) .. ")", card = unit.id })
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
  ctx.draw(ctx.owner, 2)
end
