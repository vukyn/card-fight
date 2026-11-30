-- Five Elements Mountain (Ngũ Hành Sơn, MYT instant spell, Phe Tây Du, CRD-016). Cast: pick one opponent
-- monster; it cannot attack until the end of its owner's next turn (EFX-038, EFX-046). The pick is public
-- (field units) and has no skip. A unit already locked is not listed, and the gate needs one unlocked
-- unit, so the spell is never cast for nothing. Tokens and defense-stance monsters are valid targets.
-- The same body as Binding Roots (binding_roots.lua).
local MAX_OPTIONS = 16

local function unlocked(ctx)
  local out = {}
  for _, unit in ipairs(ctx.opp_field()) do
    if not unit.attack_locked then out[#out + 1] = unit end
  end
  return out
end

function can_cast(ctx)
  return #unlocked(ctx) > 0
end

function on_cast(ctx)
  ctx.offer{}
end

function choice_options(ctx)
  local options = {}
  for _, unit in ipairs(unlocked(ctx)) do
    if #options >= MAX_OPTIONS then break end
    options[#options + 1] = { id = "slot:" .. unit.slot, label = unit.name .. " (ô " .. (unit.slot + 1) .. ")", label_en = unit.name .. " (slot " .. (unit.slot + 1) .. ")", card = unit.id }
  end
  return options
end

function on_choice(ctx, id)
  local slot = id:match("^slot:(%d+)$")
  ctx.lock_attack(tonumber(slot))
end
