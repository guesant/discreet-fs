package queries

type HelloHandler struct{}

func (HelloHandler) Hello() string {
	return "Hello, DiscreetFS!"
}
