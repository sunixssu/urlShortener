package handlers

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"sync"
	"urlShortener/store"

	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5"
)

var mtx sync.RWMutex

var urlDatabase, er = os.LookupEnv("urlDatable")
var ctx context.Context = context.Background()

type HTTPHandlers struct {
	linksStore *store.Store
}

func NewHTTPHandler(linksStore *store.Store) *HTTPHandlers {
	return &HTTPHandlers{linksStore: linksStore}
}

func openURL(url string) error {
	var cmd *exec.Cmd

	cmd = exec.Command("cmd", "/c", "start", url)

	if err := cmd.Start(); err != nil {
		return err
	}

	return nil
}

/*
Через POST запрос в теле запроса мне передают длинную ссылку
*/
func (h HTTPHandlers) HandleShortenURL(w http.ResponseWriter, r *http.Request) {
	long_url, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Println("Ошибка чтения из тела запроса")
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if string(long_url) == "" {
		fmt.Println("Тело запроса не может быть пустым!")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	mtx.Lock()
	generated := h.linksStore.AddLink(string(long_url))
	mtx.Unlock()

	w.WriteHeader(http.StatusCreated)
	if _, err := w.Write([]byte("localhost:8080/" + generated)); err != nil {
		fmt.Println("Ошибка при записи в тело HTTP запроса")
		return
	}
}

func (h HTTPHandlers) HandleOpenURL(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r) // считали в типе string
	idShortLink_string := vars["id"]
	var idShortLink_int int

	// надо в idShortLink_int положить serial из таблицы

	conn, err := pgx.Connect(ctx, urlDatabase)
	if err != nil {
		fmt.Println("Error! Couldn't connect to Postgres database!")
	}
	defer conn.Close(ctx)

	query := `SELECT id FROM url_links WHERE short = $1`
	conn.QueryRow(ctx, query, idShortLink_string).Scan(&idShortLink_int)

	mtx.RLock()
	longLink, err := h.linksStore.GetLink(idShortLink_int)
	mtx.RUnlock()
	if err != nil {
		if errors.Is(err, store.ErrNoSuchID) {
			w.WriteHeader(http.StatusBadRequest)
			return
		} else {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
	}

	http.Redirect(w, r, longLink, http.StatusPermanentRedirect)
}
