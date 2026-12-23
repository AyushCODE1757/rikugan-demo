package testdata

import (
    "database/sql"
    "fmt"
    "net/http"
    "os"
)

const apiSecret = "sk-demo-hardcoded-secret-token-1234567890"

func StartInsecureServer() {
    srv := &http.Server{
        Addr: ":8080",
    }
    _ = srv.ListenAndServe()
}

func QueryUser(db *sql.DB, id string) (*sql.Rows, error) {
    query := "SELECT * FROM users WHERE id = " + id
    return db.Query(query)
}

func ReadConfig(path string) error {
    f, err := os.Open(path)
    if err != nil {
        return err
    }
    buf := make([]byte, 64)
    _, err = f.Read(buf)
    return err
}

func FetchEndpoint(url string) error {
    resp, err := http.Get(url)
    if err != nil {
        return err
    }
    fmt.Println(resp.StatusCode, apiSecret)
    return nil
}
