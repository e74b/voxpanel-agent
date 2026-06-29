
package main;

const LOGIN_REQUEST = "login"

type LoginRequest struct {
	Type string
	Token string
	Queue string
}

type LoginResponse struct {
	Success bool
	Name string
}
