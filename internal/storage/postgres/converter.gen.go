//go:build !goverter

package postgres

import (
	domain "github.com/pre-deploy/user-service/internal/domain"
	db "github.com/pre-deploy/user-service/internal/storage/postgres/db"
)

type ConverterImpl struct{}

func (c *ConverterImpl) ToDBUser(source domain.User) db.User {
	var dbUser db.User
	dbUser.ID = source.ID
	dbUser.Username = source.Username
	dbUser.Email = StringToPgText(source.Email)
	dbUser.Phone = StringToPgText(source.Phone)
	dbUser.CreatedAt = source.CreatedAt
	return dbUser
}
func (c *ConverterImpl) ToDomainUser(source db.User) domain.User {
	var domainUser domain.User
	domainUser.ID = source.ID
	domainUser.Username = source.Username
	domainUser.Email = PgTextToString(source.Email)
	domainUser.Phone = PgTextToString(source.Phone)
	domainUser.CreatedAt = source.CreatedAt
	return domainUser
}
func (c *ConverterImpl) ToDomainUserList(source []db.User) []domain.User {
	var domainUserList []domain.User
	if source != nil {
		domainUserList = make([]domain.User, len(source))
		for i := 0; i < len(source); i++ {
			domainUserList[i] = c.ToDomainUser(source[i])
		}
	}
	return domainUserList
}
