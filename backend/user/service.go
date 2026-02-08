package user

type Service interface {
	RegisterUser(input RegisterUserInput) (User, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo}
}

func (s *service) RegisterUser(input RegisterUserInput) (User, error) {
	user := User{
		Name:         input.Name,
		Occupation:   input.Occupation,
		Email:        input.Email,
		PasswordHash: input.Password, // TODO: Use Bcrypt to hash this
		Role:         "user",
	}
	return s.repo.Save(user)
}
