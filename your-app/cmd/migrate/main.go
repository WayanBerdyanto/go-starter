package main

import (
    "context"
    "database/sql"
    "fmt"
    "os"
    "path/filepath"
    "sort"
    "strings"
    "your-app/internal/config"
    "your-app/pkg/database"
)

func main() {
    cfg := config.Load()
    db := database.Connect(cfg)
    defer db.Close()
    cmd := "migrate"
    if len(os.Args) > 1 {
        cmd = os.Args[1]
    }
    switch cmd {
    case "migrate":
        if err := runMigrations(db); err != nil {
            fmt.Println("migrate error:", err)
            os.Exit(1)
        }
        fmt.Println("migrate done")
    case "fresh":
        if err := fresh(db, cfg.DBName); err != nil {
            fmt.Println("fresh error:", err)
            os.Exit(1)
        }
        if err := runMigrations(db); err != nil {
            fmt.Println("migrate error:", err)
            os.Exit(1)
        }
        fmt.Println("fresh done")
    default:
        fmt.Println("usage: go run ./cmd/migrate [migrate|fresh]")
        os.Exit(2)
    }
}

func runMigrations(db *sql.DB) error {
    dir := "migrations"
    entries, err := os.ReadDir(dir)
    if err != nil {
        return err
    }
    var files []string
    for _, e := range entries {
        if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
            files = append(files, e.Name())
        }
    }
    sort.Strings(files)
    for _, name := range files {
        p := filepath.Join(dir, name)
        b, err := os.ReadFile(p)
        if err != nil {
            return err
        }
        stmts := splitSQL(string(b))
        for _, s := range stmts {
            if s == "" {
                continue
            }
            if _, err := db.ExecContext(context.Background(), s); err != nil {
                return fmt.Errorf("%s: %w", name, err)
            }
        }
        fmt.Println("applied:", name)
    }
    return nil
}

func splitSQL(s string) []string {
    parts := strings.Split(s, ";")
    var out []string
    for _, p := range parts {
        t := strings.TrimSpace(p)
        if t != "" {
            out = append(out, t)
        }
    }
    return out
}

func fresh(db *sql.DB, dbName string) error {
    if _, err := db.Exec("SET FOREIGN_KEY_CHECKS = 0"); err != nil {
        return err
    }
    rows, err := db.Query("SELECT table_name FROM information_schema.tables WHERE table_schema = ? AND table_type='BASE TABLE'", dbName)
    if err != nil {
        return err
    }
    defer rows.Close()
    var names []string
    for rows.Next() {
        var n string
        if err := rows.Scan(&n); err != nil {
            return err
        }
        names = append(names, n)
    }
    if err := rows.Err(); err != nil {
        return err
    }
    for _, n := range names {
        stmt := fmt.Sprintf("DROP TABLE IF EXISTS `%s`", n)
        if _, err := db.Exec(stmt); err != nil {
            return err
        }
        fmt.Println("dropped:", n)
    }
    if _, err := db.Exec("SET FOREIGN_KEY_CHECKS = 1"); err != nil {
        return err
    }
    return nil
}

