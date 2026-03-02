package usecase

type UseCase struct {
	pgRepository RepositoryInterface
}

func NewUseCase(pgRepository RepositoryInterface) *UseCase {
	return &UseCase{
		pgRepository: pgRepository,
	}
}

type RepositoryInterface interface {
}
