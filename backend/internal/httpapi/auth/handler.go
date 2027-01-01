package auth

type Handler struct {
	service       *Service
	secureCookies bool
}

func CreateHandler(service *Service, secureCookies bool) *Handler {
	return &Handler{service: service, secureCookies: secureCookies}
}
