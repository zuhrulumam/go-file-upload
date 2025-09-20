package domain

type Domain struct {
	FileStorage FileStorageDomainInterface
}

func NewDomain(uploadDir string) *Domain {
	return &Domain{
		FileStorage: NewFileStorageDomain(uploadDir),
	}
}
