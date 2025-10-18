package htx

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"io"
	"maps"
	"path/filepath"
	"sync"
)

// Config holds configuration for the template engine
type Config struct {
	Base         string           // base layout template name
	DisableCache bool             // disable template caching
	Extension    string           // template file extension
	Funcs        template.FuncMap // template functions
	Load         []string         // glob patterns to load templates
	Root         string           // path to templates
}

// Options holds options for rendering templates
type Options struct {
	DisableBase    bool             // disable base layout
	DisableCache   bool             // disable template caching
	Funcs          template.FuncMap // additional template functions
	Load           []string         // additional glob patterns to load templates
	stringTemplate bool             // is the template a string
}

// Engine is the template engine
type Engine struct {
	cache  map[string]*template.Template
	config Config
	mu     sync.RWMutex
	store  map[string]any
}

// New creates a new template engine with the given configuration
func New(config Config) *Engine {
	e := &Engine{
		cache:  map[string]*template.Template{},
		config: config,
		store:  map[string]any{},
	}
	if e.config.Base != "" {
		e.config.Base = filepath.Join(e.config.Root, e.addExtension(e.config.Base))
	}
	if e.config.Funcs == nil {
		e.config.Funcs = template.FuncMap{}
	}
	// add default "get" function
	e.config.Funcs["get"] = func(key string) (any, error) {
		e.mu.RLock()
		defer e.mu.RUnlock()
		v, ok := e.store[key]
		if !ok {
			return nil, fmt.Errorf("key %q not found", key)
		}
		return v, nil
	}
	// add default "include" function
	e.config.Funcs["include"] = func(name string, data any) (template.HTML, error) {
		var buf bytes.Buffer
		err := e.execute(&buf, name, data, Options{DisableBase: true})
		// #nosec G203 -- trusted template
		return template.HTML(buf.String()), err
	}
	// add default "list" function
	e.config.Funcs["list"] = func(items ...any) []any {
		return items
	}
	// add default "map" function
	e.config.Funcs["map"] = func(items ...any) (map[string]any, error) {
		if len(items)%2 != 0 {
			return nil, errors.New("need even number of key/value pairs")
		}
		m := make(map[string]any, len(items)/2)
		for i := 0; i < len(items); i += 2 {
			if i+1 < len(items) {
				m[fmt.Sprint(items[i])] = items[i+1]
			}
		}
		return m, nil
	}
	return e
}

// addExtension adds the configured extension to a template name if not already present
func (e *Engine) addExtension(name string) string {
	if e.config.Extension == "" {
		return name
	}
	// check if extension already exists
	if filepath.Ext(name) == e.config.Extension {
		return name
	}
	return name + e.config.Extension
}

// execute executes a template with the given name or string, data and options
func (e *Engine) execute(w io.Writer, value string, data any, opts Options) error {
	if value == "" {
		return errors.New("no template name or string provided")
	}

	var t *template.Template
	var err error

	// merge funcs
	funcs := template.FuncMap{}
	maps.Copy(funcs, e.config.Funcs)
	if len(opts.Funcs) > 0 {
		maps.Copy(funcs, opts.Funcs)
	}

	e.mu.RLock()
	t, ok := e.cache[value]
	e.mu.RUnlock()

	if !ok || e.config.DisableCache || opts.DisableCache {
		// files to load
		files := []string{}
		if e.config.Base != "" && !opts.DisableBase {
			files = append(files, e.config.Base)
		}

		if !opts.stringTemplate {
			// if not a string template, treat value as a file name
			files = append(files, filepath.Join(e.config.Root, e.addExtension(value)))
		}
		if len(files) > 0 {
			// use the first file as the base template name
			t = template.New(filepath.Base(files[0])).Funcs(funcs)
		}
		if opts.stringTemplate {
			// parse string template
			if t == nil {
				// no base, create new template
				t = template.New("string").Funcs(funcs)
			}
			t, err = t.Parse(value)
			if err != nil {
				return fmt.Errorf("parse error: %w", err)
			}
		}

		// load additional templates
		load := []string{}
		if len(e.config.Load) > 0 {
			load = append(load, e.config.Load...)
		}
		if len(opts.Load) > 0 {
			load = append(load, opts.Load...)
		}
		if len(load) > 0 {
			for _, pattern := range load {
				matches, err := filepath.Glob(filepath.Join(e.config.Root, pattern))
				if err != nil {
					return fmt.Errorf("execute error: %w", err)
				}
				if len(matches) > 0 {
					if _, err := t.ParseFiles(matches...); err != nil {
						return fmt.Errorf("execute error: %w", err)
					}
				}
			}
		}

		// parse files
		if len(files) > 0 {
			t, err = t.ParseFiles(files...)
			if err != nil {
				return fmt.Errorf("execute error: %w", err)
			}
		}

		if !e.config.DisableCache && !opts.DisableCache {
			e.mu.Lock()
			e.cache[value] = t
			e.mu.Unlock()
		}
	}

	return t.Execute(w, data)
}

// Render renders a template with the given name, data and options
func (e *Engine) Render(w io.Writer, name string, data any, options ...Options) error {
	var opts Options
	if len(options) > 0 {
		opts = options[0]
	}
	return e.execute(w, name, data, opts)
}

// RenderString renders a template from a string with the given data and options
func (e *Engine) RenderString(w io.Writer, tpl string, data any, options ...Options) error {
	var opts Options
	if len(options) > 0 {
		opts = options[0]
	}
	opts.stringTemplate = true
	return e.execute(w, tpl, data, opts)
}

// Store stores a key-value pair in the engine's store
func (e *Engine) Store(key string, value any) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.store[key] = value
}
