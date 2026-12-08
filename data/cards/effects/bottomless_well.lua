-- Bottomless Well / Giếng Không Đáy (trap, Khi đối thủ kích hoạt hiệu ứng rút bài hoặc tìm bài, EFX-086, CRD-028).
-- Answers an opponent's link whose effect line draws or searches (the card-data label draws: true).
-- The opponent mills their top 3 before that effect resolves (Lua API v70 result opp_mill); a short
-- deck mills what it holds. No can_trigger: any labelled link opens the window.
function on_trigger(ctx)
  return { opp_mill = 3 }
end
