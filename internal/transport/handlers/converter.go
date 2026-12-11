package handlers

import (
	"github.com/pre-deploy/user-service/internal/api"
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
	ToDomainUser(source api.User) domain.User

	// goverter:map ID Id
	// goverter:map Username Name
	ToAPIUser(source domain.User) api.User

	ToDomainUserList(source []api.User) []domain.User
	ToAPIUserList(source []domain.User) []api.User
}
