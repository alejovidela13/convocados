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

// pageConfig define la plantilla y los recursos de una página.
type pageConfig struct {
	Template string
	Styles   []string
	Scripts  []string
}

// templateData contiene los datos finales del renderizado.
type templateData struct {
	PageData
	Styles  []string
	Scripts []string
}

// page agrupa una plantilla compilada y su configuración.
type page struct {
	template *template.Template
	config   pageConfig
}

// Renderer administra las plantillas HTML.
type Renderer struct {
	pages map[string]page
}

// New carga las plantillas utilizadas por la aplicación.
func New(root string) (*Renderer, error) {
	r := &Renderer{
		pages: make(map[string]page),
	}

	// Configuración de las páginas disponibles.
	configs := map[string]pageConfig{
		"home": {
			Template: "public/home.html",
			Styles: []string{
				"/static/css/pages/home.css",
			},
			Scripts: []string{},
		},
	}

	for name, cfg := range configs {
		files := []string{
			filepath.Join(root, "layouts", "base.html"),
			filepath.Join(root, "partials", "header.html"),
			filepath.Join(root, "partials", "footer.html"),
			filepath.Join(root, cfg.Template),
			filepath.Join(root, "partials", "theme-selector.html"),
		}

		tmpl, err := template.ParseFiles(files...)
		if err != nil {
			return nil, fmt.Errorf(
				"cargar plantilla %s: %w", name, err,
			)
		}

		r.pages[name] = page{
			template: tmpl,
			config:   cfg,
		}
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
	p, exists := r.pages[name]
	if !exists {
		w.Header().Set("Cache-Control", "no-store")
		http.Error(
			w,
			"Error interno del servidor",
			http.StatusInternalServerError,
		)
		return fmt.Errorf("plantilla no encontrada: %s", name)
	}

	// Combinar los datos de la página con sus recursos.
	viewData := templateData{
		PageData: data,
		Styles:   p.config.Styles,
		Scripts:  p.config.Scripts,
	}

	var buffer bytes.Buffer

	if err := p.template.ExecuteTemplate(
		&buffer, "base", viewData,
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
