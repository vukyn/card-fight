-- Taishang Laojun (Thái Thượng Lão Quân, MYT, Phe Tây Du, CRD-016). Mỗi lượt: sacrifice 1 other
-- own unit and draw 2 cards. Public decision: one option per other own unit (a token counts, any
-- faction), then skip. The gate needs another unit, so activating never wastes the once-per-turn use.
-- Khi được Triệu hồi thường (EFX-058): a private step that always opens, "take Lò Luyện Đan" only
-- while the deck holds it, Bỏ qua always. The two effects share one choice_options / on_choice,
-- told apart by ctx.trigger.
local FURNACE = "alchemy_furnace"

function can_activate(ctx)
  -- can_activate has no self_slot: own_field lists the Laojun too, so "another unit" means more than one.
  return #ctx.own_field() > 1
end

function on_activate(ctx)
  ctx.offer()
end

function on_summoned(ctx)
  ctx.offer{ private = true }
end

function choice_options(ctx)
  local opts = {}
  if ctx.trigger == "summoned" then
    -- has_card skips spells and traps, so the deck is read by name.
    if #ctx.deck_cards{ name = "Alchemy Furnace" } > 0 then
      table.insert(opts, { id = "card:" .. FURNACE, label = "Lấy Lò Luyện Đan", label_en = "Take Alchemy Furnace", card = FURNACE })
    end
    table.insert(opts, { id = "skip", label = "Bỏ qua", label_en = "Skip" })
    return opts
  end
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
  if ctx.trigger == "summoned" then
    if id == "card:" .. FURNACE then ctx.search(FURNACE) end
    return
  end
  local slot = id:match("^slot:(%d+)$")
  if slot == nil then return end
  ctx.sacrifice(tonumber(slot))
  ctx.draw(ctx.owner, 2)
end
