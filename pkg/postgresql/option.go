package postgresql

type Option func(s *Server)

func URL(url string) Option {
	return func(s *Server) {
		s.url = url
	}
}
