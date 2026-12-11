package handlers

import (
	restapi "github.com/pre-deploy/user-service/internal/api/rest"
	"github.com/pre-deploy/user-service/internal/domain"
)

//go:generate go run github.com/jmattheis/goverter/cmd/goverter@latest gen ./

// goverter:converter
// goverter:output:file ./converter.gen.go
// goverter:skipCopySameType
// goverter:useEmptyOnNil:slice
type Converter interface {
	// goverter:map Id ID
	// goverter:map Name Username
	// goverter:ignore Email
	// goverter:ignore Phone
	// goverter:ignore Friends
	// goverter:ignore CreatedAt
	ToDomainUser(source restapi.User) domain.User

	// goverter:map ID Id
	// goverter:map Username Name
	ToAPIUser(source domain.User) restapi.User

	ToDomainUserList(source []restapi.User) []domain.User
	ToAPIUserList(source []domain.User) []restapi.User
}
