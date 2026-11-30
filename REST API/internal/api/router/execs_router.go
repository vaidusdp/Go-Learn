package router

import (
	"net/http"
	"restapi/internal/api/handlers"
	"restapi/internal/api/middlewares"
)

func execsRouter() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /execs", handlers.GetExecsHandler)
	mux.HandleFunc("POST /execs", handlers.AddExecsHandler)
	mux.HandleFunc("PATCH /execs", handlers.PatchExecsHandler)

	mux.Handle("GET /execs/{id}", middlewares.JWTMiddleware(http.HandlerFunc(handlers.GetOneExecHandler)))
	mux.HandleFunc("PATCH /execs/{id}", handlers.PatchOneExecHandler)
	mux.HandleFunc("DELETE /execs/{id}", handlers.DeleteOneExecHandler)
	// mux.HandleFunc("POST /execs/{id}/updatepassword", handlers.UpdatePasswordHandler)

	mux.HandleFunc("POST /execs/login", handlers.LoginHandler)
	mux.Handle("POST /execs/logout", middlewares.JWTMiddleware(http.HandlerFunc(handlers.LogoutHandler)))
	// mux.HandleFunc("POST /execs/forgotpassword", handlers.ForgotPasswordHandler)
	// mux.HandleFunc("POST /execs/resetpassword/reset/{resetcode}", handlers.ResetPasswordHandler)

	return mux
}
