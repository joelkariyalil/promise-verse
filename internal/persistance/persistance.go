package persistance

import (
	"context"

	"github.com/joelkariyalil/promise-verse/internal/model"
)

type Repo interface {
	CreateUserVerses(context.Context, model.User, model.Verses) error
	RetrieveUserVerses(context.Context, model.User) (*model.Verses, error)
}
