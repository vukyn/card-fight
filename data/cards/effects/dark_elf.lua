-- Dark Elf.
-- Dưới mộ: pay 3 HP (only while HP stays above 3), Triệu hồi ĐB this card from the graveyard
-- in defense. One free slot summons at once; several open a public slot decision with no skip,
-- since the cost is already paid. No free slot or too little HP pays nothing.
function on_activate(ctx)
  local slots = ctx.free_slots(ctx.owner)
  if #slots == 0 then return end
  if ctx.owner_hp() <= 3 then return end
  ctx.pay_hp(3)
  if #slots == 1 then
    ctx.summon_self(slots[1], "defense")
  else
    ctx.offer()
  end
end

function choice_options(ctx)
  local opts = {}
  -- Free slots are public: dropping the offer when the field filled meanwhile reveals nothing.
  for _, slot in ipairs(ctx.free_slots(ctx.owner)) do
    table.insert(opts, { id = "slot:" .. slot, label = "Ô " .. (slot + 1) })
  end
  return opts
end

function on_choice(ctx, id)
  local slot = id:match("^slot:(%d+)$")
  ctx.summon_self(tonumber(slot), "defense")
end
