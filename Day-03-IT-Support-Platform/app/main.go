package main

import (
    "database/sql"
    "encoding/json"
    "log"
    "net/http"
    "os"

    _ "github.com/lib/pq"
)

var db *sql.DB

type Ticket struct {
    ID     int    `json:"id"`
    Title  string `json:"title"`
    Status string `json:"status"`
}

func main() {
    var err error

    db, err = sql.Open("postgres", os.Getenv("DATABASE_URL"))
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    http.HandleFunc("/health", health)
    http.HandleFunc("/tickets", tickets)

    log.Println("API running on port 8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}

func health(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("API is running"))
}

func tickets(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")

    switch r.Method {
    case http.MethodGet:
        rows, err := db.Query("SELECT id, title, status FROM tickets ORDER BY id")
        if err != nil {
            http.Error(w, err.Error(), 500)
            return
        }
        defer rows.Close()

        result := []Ticket{}

        for rows.Next() {
            var t Ticket
            if err := rows.Scan(&t.ID, &t.Title, &t.Status); err != nil {
                http.Error(w, err.Error(), 500)
                return
            }
            result = append(result, t)
        }

        if err := rows.Err(); err != nil {
            http.Error(w, err.Error(), 500)
            return
        }

        json.NewEncoder(w).Encode(result)

    case http.MethodPost:
        var t Ticket

        if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
            http.Error(w, "Invalid JSON", 400)
            return
        }

        err := db.QueryRow(
            "INSERT INTO tickets (title, status) VALUES ($1, $2) RETURNING id",
            t.Title, t.Status,
        ).Scan(&t.ID)

        if err != nil {
            http.Error(w, err.Error(), 500)
            return
        }

        w.WriteHeader(http.StatusCreated)
        json.NewEncoder(w).Encode(t)

    default:
        http.Error(w, "Method not allowed", 405)
    }
}
