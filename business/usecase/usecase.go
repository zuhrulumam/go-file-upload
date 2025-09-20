package usecase

import "github.com/zuhrulumam/go-file-upload/business/domain"

type Usecase struct {
	FileUsecase FileUsecaseInterface
}

func NewUsecase(domain *domain.Domain) *Usecase {
	return &Usecase{
		FileUsecase: NewFileUsecase(domain.FileStorage),
	}
}
