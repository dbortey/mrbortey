package editor

import (
	"net/http"

	"go.laravel.com/web"
)

type tokensInput struct {
	Values map[string]string `json:"values"`
}

func SaveTokens(r *web.Request) *web.Response {
	ws, _, err := workspace(r)
	if err != nil {
		return web.Fail(err)
	}
	var input tokensInput
	if err := r.JSONInto(&input); err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	if err := ws.SaveTokens(input.Values); err != nil {
		return web.Invalid("values", err.Error())
	}
	return web.JSON(map[string]bool{"ok": true})
}
