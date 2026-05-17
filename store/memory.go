package store

import (
	"context"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/thanhpk/randstr"
)

type Store struct {
	// Переменная для хранения сокращенных ссылок
	// Ключ - айди сокращенной ссылки
	// Значение - адрес полной большой ссылки
	links map[int]string
	size  int
}

var urlDatabase string = "postgres://postgres:postgres@localhost:5432/urlShortener"

var ctx context.Context = context.Background()

func NewStore() *Store {
	return &Store{links: make(map[int]string), size: 0}
}

func (s *Store) AddLink(longLink string) string {
	conn, err := pgx.Connect(context.Background(), urlDatabase)
	if err != nil {
		fmt.Println("Error! Couldn't connect to Postgres database!")
	}
	defer conn.Close(ctx)

	var shrt string

	query := `SELECT short FROM url_links WHERE long = $1`
	if err := conn.QueryRow(ctx, query, longLink).Scan(&shrt); err == nil {
		return shrt
	}

	var temp int

	hash := randstr.Hex(8)

	query1 := `SELECT MAX(id) FROM url_links`
	if err := conn.QueryRow(ctx, query1).Scan(&temp); err != nil {
		fmt.Println(err.Error())
		temp = 0
	}

	newAddres := hash

	query = `INSERT INTO url_links(short, long) VALUES ($1, $2)`
	conn.Exec(ctx, query, newAddres, longLink)

	fmt.Println("Успешное добавление новой ссылки!")

	return string(hash)
}

func (s *Store) ListLinks() map[int]string {
	tmp := make(map[int]string)
	for k, v := range s.links {
		tmp[k] = v
	}

	return tmp
}

func (s *Store) GetLink(id int) (string, error) {
	var longLink string

	conn, err := pgx.Connect(ctx, urlDatabase)
	if err != nil {
		fmt.Println("Error! Couldn't connect to Postgres database!")
	}
	defer conn.Close(ctx)

	id_str := strconv.Itoa(id)

	query := `SELECT long FROM url_links WHERE id=$1`
	if err := conn.QueryRow(ctx, query, id_str).Scan(&longLink); err != nil {
		fmt.Println("Fatal error! Can't get data from pg database")
		err = ErrCantRead
		return "", err
	}

	return longLink, nil
}

func (s *Store) GetSize() int {
	return s.size
}
