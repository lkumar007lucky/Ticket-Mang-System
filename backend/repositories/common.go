package repositories

import (
	"errors"
	"strings"

	"employee-support-portal/utils"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// ErrNotFound is returned when a single-row lookup finds nothing.
var ErrNotFound = errors.New("not found")

func noRows(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// EscapeLike neutralises LIKE wildcards in user-supplied search text.
func EscapeLike(s string) string { return likeEscaper.Replace(s) }

// IsUniqueViolation reports a PostgreSQL unique constraint error (23505).
func IsUniqueViolation(err error) bool {
	var pe *pgconn.PgError
	return errors.As(err, &pe) && pe.Code == "23505"
}

// MapNotFound turns ErrNotFound into a 404 AppError for the given resource name.
func MapNotFound(err error, what string) error {
	if errors.Is(err, ErrNotFound) {
		return utils.NotFound(what)
	}
	return err
}
