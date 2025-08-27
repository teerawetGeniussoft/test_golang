package user

type Servicer interface {
	GetAllUser() Response
}

type service struct {
}

func NewService() service {
	return service{}
}

func (s service) GetAllUser() Response {
	resp := Response{}

	/****

		Logic

	****/

	return resp
}
