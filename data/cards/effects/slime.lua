-- Slime, Bị phá: its owner may Triệu hồi ĐB a Baby Slime token. A public yes / skip step; on
-- yes the engine asks for the slot, then the stance (WEB-023).
function on_destroyed(ctx)
  if #ctx.free_slots(ctx.owner) > 0 then
    ctx.offer()
  end
end

function choice_options(ctx)
  if #ctx.free_slots(ctx.owner) == 0 then return {} end
  return {
    { id = "summon", label = "Triệu hồi Baby Slime", label_en = "Summon Baby Slime" },
    { id = "skip", label = "Bỏ qua", label_en = "Skip" },
  }
end

function on_choice(ctx, id)
  if id == "summon" then
    ctx.summon_token(ctx.owner, { id = "slime_token" })
  end
end
