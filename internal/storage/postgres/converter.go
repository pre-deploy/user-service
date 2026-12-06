package postgres

import (
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/pre-deploy/user-service/internal/domain"
	"github.com/pre-deploy/user-service/internal/storage/postgres/db"
)

//go:generate go run go install github.com/jmattheis/goverter/cmd/goverter@latest gen ./

// goverter:converter
// goverter:output:file ./converter.gen.go
// goverter:output:file ../converter/converter_gen.go
// goverter:output:package converter
// goverter:skipCopySameType
// goverter:extend PgTextToString
// goverter:extend StringToPgText
type Converter interface {
	// goverter:ignore Friends
	ToDomainUser(source db.User) domain.User
	// goverter:ignore Deleted
	// goverter:ignore Undeleted
	// goverter:ignore Reundeleted
	ToDBUser(source domain.User) db.User

	ToDomainUserList(source []db.User) []domain.User
}

func PgTextToString(t pgtype.Text) string {
	if !t.Valid {
		return ""
	}
	return t.String
}

func StringToPgText(s string) pgtype.Text {
	return pgtype.Text{
		String: s,
		Valid:  s != "",
	}
}
