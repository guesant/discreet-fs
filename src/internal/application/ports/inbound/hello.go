package inbound

// HelloQuery returns the application greeting.
type HelloQuery interface {
	Hello() string
}
