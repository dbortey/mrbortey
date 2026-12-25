package editor

import (
	"io"
	"net/http"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

const maxUploadBytes = 5 << 20

type mediaUpload struct {
	File   *web.Upload `json:"file"`
	Width  int         `json:"width"`
	Height int         `json:"height"`
}

func (in *mediaUpload) Rules() validation.Rules {
	return validation.For(in,
		rule.Field(&in.File, rule.Required, rule.Image, rule.Max(5120)),
	)
}

func UploadMedia(r *web.Request) *web.Response {
	input, err := r.Validate[mediaUpload]()
	if err != nil {
		return web.Fail(err)
	}
	ws, _, err := workspace(r)
	if err != nil {
		return web.Fail(err)
	}
	file, err := input.File.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxUploadBytes+1))
	if err != nil {
		return web.Fail(err)
	}
	if len(data) > maxUploadBytes {
		return web.Abort(http.StatusRequestEntityTooLarge)
	}
	src, err := ws.SaveImage(input.File.Name, data)
	if err != nil {
		return web.Invalid("file", err.Error())
	}
	return web.JSON(map[string]any{"src": src, "width": input.Width, "height": input.Height})
}
