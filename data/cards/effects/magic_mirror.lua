-- Magic Mirror (Gương Thần, MYT 90, CRD-017). Khi bị tấn công: the attacking monster gets -1 ATK for
-- each Phe Cổ Tích monster on its owner's field (tokens have no faction), at most -9.
local function tales(ctx)
  local n = 0
  for _, u in ipairs(ctx.own_field()) do
    if u.faction == "fairy_tale" then
      n = n + 1
    end
  end
  return n
end

function can_trigger(ctx)
  return tales(ctx) > 0
end

function on_trigger(ctx)
  return { attacker_atk = -math.min(tales(ctx), 9) }
end
