-- Gust (instant spell). Cast: destroy 1 Phép/Bẫy card on either field, environments included.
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
    local sideEN = spell.player == ctx.owner and "yours" or "opponent"
    -- A face-down trap has no name to show: name the zone (players count them from 1).
    local name = spell.face_down and ("Lá úp (ô " .. (tonumber(spell.zone) + 1) .. ")") or spell.name
    local nameEN = spell.face_down and ("Face-down (slot " .. (tonumber(spell.zone) + 1) .. ")") or spell.name
    options[#options + 1] = {
      id = "p" .. spell.player .. ":" .. spell.zone,
      label = name .. " (" .. side .. ")",
      label_en = nameEN .. " (" .. sideEN .. ")",
      -- A face-down trap names no card (its id is hidden): only a face-up spell sets `card`.
      card = (not spell.face_down) and spell.id or nil,
    }
  end
  return options
end

function on_choice(ctx, id)
  local player, zone = string.match(id, "^p([01]):(.+)$")
  ctx.destroy_spell(tonumber(player), zone)
end
