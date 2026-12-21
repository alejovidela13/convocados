package render

import (
	"bytes"
	"fmt"
	"html/template"
	"net/http"
	"path/filepath"
)

// PageData contiene los datos comunes de las páginas.
type PageData struct {
	Title   string
	AppName string
	Data    any
}

// Renderer administra las plantillas HTML.
type Renderer struct {
	templates map[string]*template.Template
}

// New carga las plantillas utilizadas por la aplicación.
func New(root string) (*Renderer, error) {
	r := &Renderer{
		templates: make(map[string]*template.Template),
	}

	pages := map[string]string{
		"home": "public/home.html",
	}

	for name, page := range pages {
		files := []string{
			filepath.Join(root, "layouts", "base.html"),
			filepath.Join(root, "partials", "header.html"),
			filepath.Join(root, "partials", "footer.html"),
			filepath.Join(root, page),
			filepath.Join(root, "partials", "theme-selector.html"),
		}

		tmpl, err := template.ParseFiles(files...)
		if err != nil {
			return nil, fmt.Errorf(
				"cargar plantilla %s: %w", name, err,
			)
		}

		r.templates[name] = tmpl
	}

	return r, nil
}

// Render genera una respuesta HTML.
func (r *Renderer) Render(
	w http.ResponseWriter,
	status int,
	name string,
	data PageData,
) error {
	tmpl, exists := r.templates[name]
	if !exists {
		w.Header().Set("Cache-Control", "no-store")
		http.Error(
			w,
			"Error interno del servidor",
			http.StatusInternalServerError,
		)
		return fmt.Errorf("plantilla no encontrada: %s", name)
	}

	var buffer bytes.Buffer

	if err := tmpl.ExecuteTemplate(
		&buffer, "base", data,
	); err != nil {
		w.Header().Set("Cache-Control", "no-store")
		http.Error(
			w,
			"Error interno del servidor",
			http.StatusInternalServerError,
		)
		return fmt.Errorf("renderizar %s: %w", name, err)
	}

	w.Header().Set(
		"Content-Type", "text/html; charset=utf-8",
	)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)

	_, err := buffer.WriteTo(w)
	return err
}
