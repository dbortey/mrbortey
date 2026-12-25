package editor

import (
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"path/filepath"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/content"
	editorstore "app/editor"
)

const maxDocumentBytes = 1 << 20

var errDocumentTooLarge = errors.New("editor: document is too large")

// Local rejects every request that did not originate on this machine.
func Local(r *web.Request, next web.Next) *web.Response {
	ip := net.ParseIP(r.IP())
	if ip == nil || !ip.IsLoopback() {
		return web.Abort(http.StatusNotFound)
	}
	return next(r)
}

type state struct {
	Schema content.Schema             `json:"schema"`
	Site   json.RawMessage            `json:"site"`
	Pages  map[string]json.RawMessage `json:"pages"`
	Works  json.RawMessage            `json:"works"`
	Tokens map[string]string          `json:"tokens"`
	Media  []string                   `json:"media"`
}

func workspace(r *web.Request) (editorstore.Workspace, content.Schema, error) {
	cfg := config.From(r)
	schema, err := content.New(filepath.Join(cfg.App.BasePath, "content")).Schema()
	if err != nil {
		return editorstore.Workspace{}, content.Schema{}, err
	}
	ws, err := editorstore.New(cfg, schema)
	return ws, schema, err
}

func buildState(r *web.Request) (state, error) {
	ws, schema, err := workspace(r)
	if err != nil {
		return state{}, err
	}
	out := state{Schema: schema, Pages: make(map[string]json.RawMessage, len(schema.Pages))}
	if out.Site, err = ws.Read("site"); err != nil {
		return state{}, err
	}
	for name := range schema.Pages {
		raw, err := ws.Read("page-" + name)
		if err != nil {
			return state{}, err
		}
		out.Pages[name] = raw
	}
	if out.Works, err = ws.Read("works"); err != nil {
		return state{}, err
	}
	if out.Tokens, err = ws.Tokens(); err != nil {
		return state{}, err
	}
	if out.Media, err = ws.Images(); err != nil {
		return state{}, err
	}
	return out, nil
}

func Page(r *web.Request) *web.Response {
	st, err := buildState(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Editor", inertia.Props{"state": st})
}

func State(r *web.Request) *web.Response {
	st, err := buildState(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(st)
}

func readDocument(r *web.Request) ([]byte, error) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxDocumentBytes+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > maxDocumentBytes {
		return nil, errDocumentTooLarge
	}
	return raw, nil
}
