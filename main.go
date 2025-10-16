package main

import (
	"fmt"
	"log"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

type User struct {
	ID      int     `db:"id"`
	Name    string  `db:"name"`
	Email   string  `db:"email"`
	Balance float64 `db:"balance"`
}

func connectDB() (*sqlx.DB, error) {
	dsn := "postgres://postgres:1347714@localhost:5433/postgres?sslmode=disable"

	db, err := sqlx.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("ошибка открытия подключения: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("не удалось подключиться к БД: %w", err)
	}

	return db, nil
}

func InsertUser(db *sqlx.DB, user User) error {
	query := `INSERT INTO users (name, email, balance) VALUES (:name, :email, :balance)`
	_, err := db.NamedExec(query, user)
	if err != nil {
		return fmt.Errorf("ошибка при добавлении пользователя: %w", err)
	}
	return nil
}

func GetAllUsers(db *sqlx.DB) ([]User, error) {
	var users []User
	err := db.Select(&users, "SELECT * FROM users ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("ошибка при получении списка пользователей: %w", err)
	}
	return users, nil
}

func GetUserByID(db *sqlx.DB, id int) (User, error) {
	var user User
	err := db.Get(&user, "SELECT * FROM users WHERE id = $1", id)
	if err != nil {
		return user, fmt.Errorf("пользователь с id=%d не найден: %w", id, err)
	}
	return user, nil
}

func TransferBalance(db *sqlx.DB, fromID int, toID int, amount float64) error {
	tx, err := db.Beginx()
	if err != nil {
		return fmt.Errorf("ошибка при начале транзакции: %w", err)
	}

	var fromUser, toUser User
	if err := tx.Get(&fromUser, "SELECT * FROM users WHERE id = $1", fromID); err != nil {
		tx.Rollback()
		return fmt.Errorf("отправитель не найден: %w", err)
	}
	if err := tx.Get(&toUser, "SELECT * FROM users WHERE id = $1", toID); err != nil {
		tx.Rollback()
		return fmt.Errorf("получатель не найден: %w", err)
	}

	if fromUser.Balance < amount {
		tx.Rollback()
		return fmt.Errorf("недостаточно средств у пользователя %s", fromUser.Name)
	}

	_, err = tx.Exec("UPDATE users SET balance = balance - $1 WHERE id = $2", amount, fromID)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("ошибка при списании: %w", err)
	}

	_, err = tx.Exec("UPDATE users SET balance = balance + $1 WHERE id = $2", amount, toID)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("ошибка при зачислении: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("ошибка при подтверждении транзакции: %w", err)
	}

	return nil
}

func main() {
	db, err := connectDB()
	if err != nil {
		log.Fatalf("Не удалось подключиться к базе: %v", err)
	}
	defer db.Close()

	fmt.Println("Успешное подключение к PostgreSQL!")

	newUser := User{Name: "Diana", Email: "diana@example.com", Balance: 1500.0}
	if err := InsertUser(db, newUser); err != nil {
		log.Println("Ошибка при вставке пользователя:", err)
	} else {
		fmt.Println("Пользователь успешно добавлен!")
	}

	users, err := GetAllUsers(db)
	if err != nil {
		log.Println("Ошибка при получении пользователей:", err)
	} else {
		fmt.Println("\nСписок пользователей:")
		for _, u := range users {
			fmt.Printf("%d. %s (%s) — баланс: %.2f\n", u.ID, u.Name, u.Email, u.Balance)
		}
	}

	fmt.Println("\nПробуем перевести 200.00 от ID=1 к ID=2 ...")
	if err := TransferBalance(db, 1, 2, 200.0); err != nil {
		log.Println("Ошибка перевода:", err)
	} else {
		fmt.Println("Перевод успешно выполнен!")
	}

	fmt.Println("\nОбновлённые данные:")
	users, _ = GetAllUsers(db)
	for _, u := range users {
		fmt.Printf("%d. %s — %.2f\n", u.ID, u.Name, u.Balance)
	}
}
