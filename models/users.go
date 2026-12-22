package models

import (
	"context"
	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type Users struct{ auth.ModelUsers[User] }

func (Users) Find(ctx context.Context, id string) (*User, error) {
	u, err := model.Query[User]().WhereNull("suspended_at").Find(ctx, id)
	return auth.Found(&u, err)
}
func (Users) FindForLogin(ctx context.Context, email string) (*User, error) {
	u, err := model.Query[User]().WhereNull("suspended_at").WhereEq("email", email).First(ctx)
	return auth.Found(&u, err)
}
func (u Users) FindByEmail(ctx context.Context, email string) (*User, error) {
	return u.FindForLogin(ctx, email)
}
