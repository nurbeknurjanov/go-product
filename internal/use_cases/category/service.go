package category

type CategoryService struct {
	categoryRepo ICategoryRepository
}

func NewCategoryService(params Params) *CategoryService {
	return &CategoryService{
		categoryRepo: params.CategoryRepo,
	}
}
