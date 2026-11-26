-- Gió lốc (instant spell). Cast: destroy 1 Phép/Bẫy card on either field, environments included.
-- The choice is public (the options are face-up cards) and has no skip.
local MAX_OPTIONS = 16

function can_cast(ctx)
  return #ctx.spell_cards() > 0
end

function on_cast(ctx)
  ctx.offer{}
end

function choice_options(ctx)
  local options = {}
  for _, spell in ipairs(ctx.spell_cards()) do
    if #options >= MAX_OPTIONS then break end
    local side = spell.player == ctx.owner and "của bạn" or "đối thủ"
    options[#options + 1] = {
      id = "p" .. spell.player .. ":" .. spell.zone,
      label = spell.name .. " (" .. side .. ")",
    }
  end
  return options
end

function on_choice(ctx, id)
  local player, zone = string.match(id, "^p([01]):(.+)$")
  ctx.destroy_spell(tonumber(player), zone)
end
