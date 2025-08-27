package user

type User struct {
}

type UserDetails []struct {
}

type Response struct {
	UserResponses []UserResponse `json:"userResponses"`
}

type UserResponse struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Position  string `json:"position"`
}
