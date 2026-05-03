package user

type UserService struct {
	userRepo IUserRepository
}

func NewUserService(params Params) *UserService {
	return &UserService{
		userRepo: params.UserRepo,
	}
}
