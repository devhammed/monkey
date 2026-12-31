package object

// Resource wraps a Go-side resource for use by Monkey code.
type Resource struct {
	// Kind labels the resource and appears in its inspection string.
	Kind string
	// Handle holds the underlying Go value.
	Handle any
}

// Type returns RESOURCE_OBJ.
func (r *Resource) Type() Type {
	return RESOURCE_OBJ
}

// Inspect returns a label of the form "<resource:kind>" without displaying the handle.
func (r *Resource) Inspect() string {
	return "<resource:" + r.Kind + ">"
}
