-- Omen Comet / Sao Chổi Điềm Dữ (from_hand monster, EFX-078, EFX-079): answers only the opponent's
-- third summon of a turn (the third-summon window, ctx.event.kind "third_summon"), never an
-- ordinary RUL-030 chain window. Sacrifices every monster on both fields, Special Summons itself
-- from the graveyard to its owner's field, and gives the opponent one Star Shard token.
function can_trigger(ctx)
  return ctx.event.kind == "third_summon"
end

function on_trigger(ctx)
  return { sacrifice_board = true, summon_self = true, opp_token = "star_shard_token" }
end
