function on_destroyed(ctx)
  while true do
    pcall(function() while true do end end)
  end
end
