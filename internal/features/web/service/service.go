package web_service

type WebService struct {
	webReposytory WebReposytory
}

type WebReposytory interface {
	GetFile(filepath string) ([]byte, error)
}

func NewWebService(
	WebReposytory WebReposytory,
) *WebService {
	return &WebService{
		webReposytory: WebReposytory,
	}
}
