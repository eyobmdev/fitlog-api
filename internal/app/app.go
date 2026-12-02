package app

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/eyobmdev/femProject/internal/api"
	"github.com/eyobmdev/femProject/internal/store"
	"github.com/eyobmdev/femProject/migrations"
	"github.com/eyobmdev/femProject/internal/middleware"
)

type Application struct {
	Logger         *log.Logger
	UserHandler    *api.UserHandler
	TokenHandler   *api.TokenHandler
	Middleware 	   *middleware.UserMiddleware
	WorkoutHandler *api.WorkoutHandler
	DB             *sql.DB
}

func NewApplication() (*Application, error) {
	pgDB, err := store.Open()
	if err != nil {
		return nil, fmt.Errorf("app: open database: %w", err)
	}

	err = store.MigrateFS(pgDB, migrations.FS, ".")
	if err != nil {
		pgDB.Close()
		return nil, fmt.Errorf("app: migrate database: %w", err)
	}

	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime|log.Lshortfile)

	workoutStore := store.NewPostgresWorkoutStore(pgDB)
	userStore :=    store.NewPostgresUserStore(pgDB)
	tokenStore := store.NewPostgresTokenStore(pgDB)
	


	workoutHandler := api.NewWorkoutHandler(workoutStore, logger)
	userHandler := api.NewUserHandler(userStore,logger)
	tokenHandler := api.NewTokenHandler(tokenStore,userStore,logger)
	middlewareHandler := middleware.NewUserMiddleware(userStore)

	app := &Application{
		Logger:         logger,
		WorkoutHandler: workoutHandler,
		UserHandler: userHandler,
		TokenHandler: tokenHandler,
		Middleware: middlewareHandler,
		DB:             pgDB,
	}

	return app, nil
}

func (app *Application) HealthChecker(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Status is available\n")

}
