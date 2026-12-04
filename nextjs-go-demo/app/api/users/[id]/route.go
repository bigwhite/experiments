package route

import (
	"encoding/json"
	"net/http"
	"strings"
)

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func GET(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if id == "" {
		http.Error(w, "missing user id",
			http.StatusBadRequest)
		return
	}

	user := User{
		ID:   id,
		Name: "Tony Bai",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func POST(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var user User

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "invalid JSON",
			http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(user.Name) == "" {
		http.Error(w, "name is required",
			http.StatusBadRequest)
		return
	}

	user.ID = id

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}
