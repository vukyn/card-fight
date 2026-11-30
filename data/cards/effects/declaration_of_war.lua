-- Declaration of War / Lời Tuyên Chiến (instant spell, EFX-035, the faction's reserve card shipped on
-- the owner's request 2026-11-28). Cast: choose one of your Phe Hiệp sĩ monsters; it may attack one
-- more time this turn (ctx.grant_extra_attack(slot)). Castable only beside such a monster (a token
-- never counts: it has no faction). The pick is public (field units) and has no skip, like Dragon
-- Heart. Cast it in Main 1: the extra attack lasts only this turn.
local function knights(ctx)
  local out = {}
  for _, unit in ipairs(ctx.own_field()) do
    if unit.faction == "knight" then
      out[#out + 1] = unit
    end
  end
  return out
end

function can_cast(ctx)
  return #knights(ctx) > 0
end

function on_cast(ctx)
  ctx.offer{}
end

function choice_options(ctx)
  local options = {}
  for _, unit in ipairs(knights(ctx)) do
    options[#options + 1] = { id = "slot:" .. unit.slot, label = unit.name .. " (ô " .. (unit.slot + 1) .. ")", label_en = unit.name .. " (slot " .. (unit.slot + 1) .. ")", card = unit.id }
  end
  return options
end

function on_choice(ctx, id)
  local slot = id:match("^slot:(%d+)$")
  ctx.grant_extra_attack(tonumber(slot))
end
