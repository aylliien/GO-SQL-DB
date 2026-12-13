package main

import (
	"database/sql"
	"errors"
	"fmt"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

// sub 4
type Product struct {
	ID    int
	Name  string
	Price int
	Stock int
}

func main() {
	// sub 1
	_ = godotenv.Load()
	dsn2 := os.Getenv("DATABASE_URL")
	fmt.Println(dsn2)
	if dsn2 == "" {
		dsn2 = "postgres://postgres:postgres@localhost:5433/lesson?sslmode=disable&connect_timeout=5"
	}

	db, error := connectdb(dsn2)
	defer db.Close()
	if error != nil {
		fmt.Println(error)
		return
	}

	//sub2
	createTable(db)

	//sub 3
	addProduct(db, "Coke", 350, 1)

	//sub4

	p, err := findProduct(db, 1)
	if errors.Is(err, sql.ErrNoRows) {
		fmt.Println("Товар не найден", err)
	} else if err != nil {
		fmt.Println(err)

	} else {
		fmt.Println(p)
	}

	p, err = findProduct(db, -1)
	if errors.Is(err, sql.ErrNoRows) {
		fmt.Println("Товар не найден", err)
	} else if err != nil {
		fmt.Println(err)

	} else {
		fmt.Println(p)
	}

	//sub 5
	_, err = listProducts(db, 100)
	if err != nil {
		fmt.Println(err)
		return
	}

	//sub 6

	_, err = updatePrice(db, 25, 1)
	if err != nil {
		fmt.Println(err)
	}

	//sub 7

	_, err = deleteProduct(db, 3)
	if err != nil {
		fmt.Println(err)
	}
	_, err = findProduct(db, 3)
	if err != nil {
		fmt.Println(err)
	}

	_, err = deleteProduct(db, 3)
	if err != nil {
		fmt.Println(err)
	}
	_, err = findProduct(db, 3)
	if err != nil {
		fmt.Println(err)
	}

	//sub 8

	p2 := []Product{
		{Name: "Fanta", Price: 350, Stock: 15},
		{Name: "Pepsi", Price: 320, Stock: 123},
		{Name: "Coke", Price: 451, Stock: 1231},
	}

	addProducts(db, p2)
	listProducts(db, 0)

	//sub9
	count, sum, err := productStats(db)

	if err != nil {
		fmt.Println("error", err)
	} else {
		fmt.Printf("Товаров: %d, Количество: %d", count, sum)
	}

	//sub 10
	err = addPair(db, Product{Name: "s", Price: 3, Stock: 1}, Product{Name: "s1", Price: 4, Stock: 2})
	if err != nil {
		fmt.Println("error", err)
	}

	err = addPair(db, Product{Name: "ssd", Price: 2, Stock: 12}, Product{Name: "ss", Price: 3, Stock: -1})
	if err != nil {
		fmt.Println("error", err)
	}
	err = addPair(db, Product{Name: "13123", Price: 2, Stock: 12}, Product{Name: "123123", Price: 3, Stock: 2})
	if err != nil {
		fmt.Println("error", err)
	}
}

// sub 1
func connectdb(dsn string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		if db != nil {
			db.Close()
		}
		return nil, err
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func createTable(db *sql.DB) error {
	_, error := db.Exec(`CREATE TABLE IF NOT EXISTS products2(
	id SERIAL PRIMARY KEY,
	name TEXT NOT NULL,
	price INTEGER NOT NULL CHECK (price >=0),
	stock INTEGER NOT NULL CHECK (stock >=0))`)
	if error != nil {
		return error
	}
	return nil
}

// sub3
func addProduct(db *sql.DB, name string, price int, stock int) (int, error) {
	var id int
	err := db.QueryRow(
		"INSERT INTO PRODUCTS2 (name,price,stock) VALUES ($1,$2,$3) RETURNING id", name, price, stock,
	).Scan(&id)
	if err == nil {
		fmt.Println("INSERT, Новый id: ", id)
	}
	return id, err
}

//sub4

func findProduct(db *sql.DB, id int) (Product, error) {
	var p Product
	err := db.QueryRow(
		"SELECT id,name,price,stock FROM products2 WHERE id = $1", id,
	).Scan(&p.ID, &p.Name, &p.Price, &p.Stock)
	if err != nil {

		return Product{}, err
	}
	return p, nil
}

//sub 5

func listProducts(db *sql.DB, minPrice int) ([]Product, error) {
	rows, err := db.Query(
		"SELECT id,name,price FROM products2 WHERE price >= $1 ORDER BY id", minPrice,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Price); err != nil {
			return nil, err
		}
		fmt.Println(p.ID, p.Name, p.Price)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return []Product{}, err
}

//sub 6

func updatePrice(db *sql.DB, id int, price int) (int64, error) {
	result, err := db.Exec(
		"UPDATE products2 SET price = $1 WHERE id = $2 returning id", price, id,
	)
	if err != nil {
		return 0, err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	if count == 0 {
		return 0, errors.New("Не повлияло не на одну строчку")
	}
	fmt.Println("Товаров изменено", count)
	return 0, err
}

// sub 7

func deleteProduct(db *sql.DB, id int) (int64, error) {

	res, err1 := db.Exec(
		"DELETE FROM products2 WHERE id = $1", id,
	)
	if err1 != nil {
		return 0, err1
	}
	count, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	fmt.Println("Удалено товаров", count)
	return 0, err
}

//sub 8

func addProducts(db *sql.DB, products []Product) error {
	stmt, err := db.Prepare(
		"INSERT INTO products2 (name,price,stock) VALUES ($1,$2,$3) RETURNING id",
	)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, p := range products {
		stmt.Exec(p.Name, p.Price, p.Stock)
	}
	return nil
}

//sub 9

func productStats(db *sql.DB) (int, int64, error) {
	var count int
	var sum int64
	err := db.QueryRow(
		"SELECT COUNT(*), COALESCE(SUM(STOCK),0) FROM products2",
	).Scan(&count, &sum)

	if err != nil {
		return 0, 0, err
	}
	return count, sum, nil
}

//sub 10

func addPair(db *sql.DB, first Product, Second Product) error {
	dd, err := db.Begin()
	if err != nil {
		return err
	}
	defer dd.Rollback()
	_, err = dd.Exec("INSERT INTO products2 (name,price,stock) VALUES ($1,$2,$3)", first.Name, first.Price, first.Stock)
	if err != nil {
		dd.Rollback()
		return err
	}

	_, err = dd.Exec("INSERT INTO products2 (name,price,stock) VALUES ($1,$2,$3)", Second.Name, Second.Price, Second.Stock)
	if err != nil {
		dd.Rollback()
		return err
	}
	dd.Commit()
	return nil
}
