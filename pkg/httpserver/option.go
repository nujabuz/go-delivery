package httpserver

type Option func(s *Server)

func AppName(name string) Option {
	return func(s *Server) {
		s.name = name
	}
}

func Host(host string) Option {
	return func(s *Server) {
		s.host = host
	}
}

func Port(port string) Option {
	return func(s *Server) {
		s.port = port
	}
}
