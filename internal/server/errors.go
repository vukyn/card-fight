package server

import "net/http"

// Stable error codes. A code never changes once shipped: clients translate by
// it, while the `error` text beside it stays what it always was.
const (
	codeNotLoggedIn          = "not_logged_in"
	codeBadCredentials       = "bad_credentials"
	codeUsernameTaken        = "username_taken"
	codeInvalidUsername      = "invalid_username"
	codeInvalidPassword      = "invalid_password"
	codeServerError          = "server_error"
	codeBadContentType       = "bad_content_type"
	codeBodyTooLarge         = "body_too_large"
	codeBadJSON              = "bad_json"
	codeNotFound             = "not_found"
	codeDeckNotFound         = "deck_not_found"
	codeDeckNameTaken        = "deck_name_taken"
	codeDeckBadName          = "deck_bad_name"
	codeTooManyCards         = "too_many_cards"
	codeDeckUnknownCard      = "deck_unknown_card"
	codeDeckBadCount         = "deck_bad_count"
	codeDeckNoPrinting       = "deck_no_printing"
	codeDeckTooSmall         = "deck_too_small"
	codeDeckTooLarge         = "deck_too_large"
	codeDeckBanned           = "deck_banned"
	codeDeckOverLimit        = "deck_over_limit"
	codeDeckNotOwned         = "deck_not_owned"
	codeUnknownPack          = "unknown_pack"
	codePackComingSoon       = "pack_coming_soon"
	codeInsufficientFunds    = "insufficient_funds"
	codePackSaveFailed       = "pack_save_failed"
	codePackOpenFailed       = "pack_open_failed"
	codeCollectionReadFailed = "collection_read_failed"
	codeUnknownDeck          = "unknown_deck"
	codeMatchRunning         = "match_running"
	codeReviewRunning        = "review_running"
	codeMatchStartFailed     = "match_start_failed"
	codeAgentStartFailed     = "agent_start_failed"
)

// errorBody is every JSON error answer: the unchanged text, a stable code and
// optional params (cards named by id, printings by style).
type errorBody struct {
	Error  string         `json:"error"`
	Code   string         `json:"code"`
	Params map[string]any `json:"params,omitempty"`
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeErrorParams(w, status, code, msg, nil)
}

func writeErrorParams(w http.ResponseWriter, status int, code, msg string, params map[string]any) {
	writeJSON(w, status, errorBody{Error: msg, Code: code, Params: params})
}
