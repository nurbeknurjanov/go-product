package profile

type ProfileService struct {
	userRepo IUserRepository
}

func NewProfileService(params Params) *ProfileService {
	return &ProfileService{
		userRepo: params.UserRepo,
	}
}
