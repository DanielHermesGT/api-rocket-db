package User

import (
	"context"
	"database/sql"
	"fmt"
	store "projeto-opt/internal/sqlc"

	"github.com/google/uuid"
)

type Application struct {
	queries *store.Queries
}

func NewApplication(db *sql.DB) *Application {
	return &Application{
		queries: store.New(db),
	}
}

type User struct {
	ID        uuid.UUID `json:"id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Biography string    `json:"biography"`
}

func (a *Application) FindAll() []User {
	users, err := a.queries.GetAllUsers(context.Background())
	if err != nil {
		return []User{}
	}
	usersList := make([]User, 0, len(users))
	for _, u := range users {
		usersList = append(usersList, User{
			ID:        uuid.MustParse(u.ID),
			FirstName: u.FirstName,
			LastName:  u.LastName,
			Biography: u.Biography,
		})
	}
	return usersList
}

func (a *Application) FindById(id uuid.UUID) *User {
	u, err := a.queries.GetUserById(context.Background(), id.String())
	if err != nil {
		return nil
	}
	return &User{
		ID:        id,
		FirstName: u.FirstName,
		LastName:  u.LastName,
		Biography: u.Biography,
	}
}

func (a *Application) Insert(newUser UserSchema) User {
	id := uuid.New()
	args := store.CreateUserParams{
		ID:        id.String(),
		FirstName: newUser.FirstName,
		LastName:  newUser.LastName,
		Biography: newUser.Biography,
	}

	data, err := a.queries.CreateUser(context.Background(), args)
	if err != nil {
		return User{}
	}
	fmt.Println("data: ", data)
	return User{
		ID:        id,
		FirstName: newUser.FirstName,
		LastName:  newUser.LastName,
		Biography: newUser.Biography,
	}
}

func (a *Application) Update(id uuid.UUID, userUpdates UserSchema) *User {
	_, err := a.queries.UpdateUser(context.Background(), store.UpdateUserParams{
		ID:        id.String(),
		FirstName: userUpdates.FirstName,
		LastName:  userUpdates.LastName,
		Biography: userUpdates.Biography,
	})
	if err != nil {
		return nil
	}
	return &User{
		ID:        id,
		FirstName: userUpdates.FirstName,
		LastName:  userUpdates.LastName,
		Biography: userUpdates.Biography,
	}
}

func (a *Application) Delete(id uuid.UUID) *User {
	err := a.queries.DeleteUser(context.Background(), id.String())
	if err != nil {
		return nil
	}
	return nil
}
