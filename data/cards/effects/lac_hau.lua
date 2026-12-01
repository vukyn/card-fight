-- Lac Hau / Lạc Hầu (monster, Phe Lạc Hồng, RUL-020). Khi được Triệu hồi thường: raise or lower the
-- Mực nước by 1, a public pick offering only the legal moves (no skip). One move is always legal,
-- since the level is never 0 and 5 at once.
local MAX_WATER = 5

function on_summoned(ctx)
  ctx.offer{}
end

function choice_options(ctx)
  local level = ctx.water_level()
  local options = {}
  if level < MAX_WATER then
    options[#options + 1] = { id = "raise", label = "Nâng Mực nước 1", label_en = "Raise the Water Level by 1" }
  end
  if level > 0 then
    options[#options + 1] = { id = "lower", label = "Hạ Mực nước 1", label_en = "Lower the Water Level by 1" }
  end
  return options
end

function on_choice(ctx, id)
  if id == "raise" then
    ctx.raise_water(1)
  elseif id == "lower" then
    ctx.lower_water(1)
  end
end
