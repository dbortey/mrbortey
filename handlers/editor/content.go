package editor

import (
	"errors"
	"net/http"
	"os"

	"go.laravel.com/web"

	editorstore "app/editor"
)

func SaveSite(r *web.Request) *web.Response  { return saveDocument(r, "site") }
func SaveWorks(r *web.Request) *web.Response { return saveDocument(r, "works") }

func SavePage(r *web.Request) *web.Response {
	target := "page-" + r.PathValue("page")
	if _, ok := editorstore.ParseTarget(target); !ok {
		return web.Abort(http.StatusNotFound)
	}
	return saveDocument(r, target)
}

func saveDocument(r *web.Request, target string) *web.Response {
	ws, schema, err := workspace(r)
	if err != nil {
		return web.Fail(err)
	}
	if _, err := ws.TargetPath(target); err != nil {
		return web.Abort(http.StatusNotFound)
	}
	raw, err := readDocument(r)
	if errors.Is(err, errDocumentTooLarge) {
		return web.Abort(http.StatusRequestEntityTooLarge)
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := editorstore.ValidateDocument(schema, target, raw); err != nil {
		return web.Invalid("document", err.Error())
	}
	if err := ws.Save(target, raw); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]bool{"ok": true})
}

func History(r *web.Request) *web.Response {
	ws, target, ok := resolveTarget(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	snapshots, err := ws.History(target)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"snapshots": snapshots})
}

func Restore(r *web.Request) *web.Response {
	ws, target, ok := resolveTarget(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	var input struct {
		Snapshot string `json:"snapshot"`
	}
	if err := r.JSONInto(&input); err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	if err := ws.Restore(target, input.Snapshot); err != nil {
		if errors.Is(err, editorstore.ErrInvalidSnapshot) || errors.Is(err, os.ErrNotExist) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return web.JSON(map[string]bool{"ok": true})
}

func resolveTarget(r *web.Request) (editorstore.Workspace, string, bool) {
	ws, _, err := workspace(r)
	if err != nil {
		return editorstore.Workspace{}, "", false
	}
	target, ok := editorstore.ParseTarget(r.PathValue("target"))
	if !ok {
		return editorstore.Workspace{}, "", false
	}
	if _, err := ws.TargetPath(target); err != nil {
		return editorstore.Workspace{}, "", false
	}
	return ws, target, true
}
