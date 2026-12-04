# be-nilai (Hitung Nilai IP - Backend)

Backend for a simple GPA (IP/IPK) calculator web app. Work in progress.

## Status
- [x] MySQL database designed (tables: `semesters`, `mata_kuliahs`)
- [x] Go (Gin) server connected to MySQL with pool connection
- [x] Test endpoint: `GET /ping`
- [ ] API endpoints for semesters and courses
- [ ] Next.js frontend (separate repository, planned)

## Tech
Go, Gin, MySQL (`go-sql-driver/mysql`)

## Requirements
- Go (version in `go.mod`)
- MySQL with a database named `db_nilai`

## Run
Set the database connection first. Do not write passwords in the code.
```
export DB_DSN="USER:PASSWORD@tcp(127.0.0.1:3306)/db_nilai?parseTime=true&charset=utf8mb4"
go run .
```
The server runs on port 8080. Test it:
```
curl http://localhost:8080/ping
```
Expected response: `{"message":"pong"}`
