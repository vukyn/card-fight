-- Princess Iron Fan / Thiết Phiến Công Chúa (monster, Phe Tây Du, EFX-060). Mỗi lượt: pick one
-- opponent unit and Thu hồi it to its owner's hand. The pick is public (field units), lists every
-- opponent unit (tokens included, so a token recalled vanishes) and has no skip: activating is
-- already a choice. The gate needs an opponent unit, so the activation is never spent for nothing.
local MAX_OPTIONS = 16

function can_activate(ctx)
  return #ctx.opp_field() > 0
end

function on_activate(ctx)
  ctx.offer{}
end

function choice_options(ctx)
  local options = {}
  for _, unit in ipairs(ctx.opp_field()) do
    if #options >= MAX_OPTIONS then break end
    options[#options + 1] = { id = "slot:" .. unit.slot, label = unit.name .. " (ô " .. (unit.slot + 1) .. ")", label_en = unit.name .. " (slot " .. (unit.slot + 1) .. ")", card = unit.id }
  end
  return options
end

function on_choice(ctx, id)
  local slot = id:match("^slot:(%d+)$")
  ctx.recall(1 - ctx.owner, tonumber(slot), "hand")
end
