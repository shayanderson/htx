package htx

import (
	"io"
	"sync"
)

// engine is the default template engine instance
var engine *defaultEngine

// init initializes the default engine
func init() {
	engine = &defaultEngine{}
}

// defaultEngine wraps an Engine with a mutex for safe concurrent access
type defaultEngine struct {
	engine *Engine
	mu     sync.RWMutex
}

// get returns the current default engine
func (d *defaultEngine) get() *Engine {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.engine
}

// set sets the default engine
func (d *defaultEngine) set(e *Engine) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.engine = e
}

// SetDefault sets the default template engine
func SetDefault(e *Engine) {
	engine.set(e)
}

// Default returns the default template engine, panicking if not set
func Default() *Engine {
	e := engine.get()
	if e == nil {
		panic("default engine is not set, use htx.SetDefault")
	}
	return e
}

// Render renders a template using the default engine
func Render(w io.Writer, name string, data any) error {
	return Default().Render(w, name, data)
}
