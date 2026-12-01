-- Lac Long Quan (Lạc Long Quân, MYT, Phe Lạc Hồng, RUL-019). Trên sân: the owner's other Phe Lạc Hồng
-- monsters get +1 ATK; Lac Long Quan itself gets nothing.
function on_field(ctx)
  return { grants = { { to = { faction = "lac_hong" }, atk = 1 } } }
end
