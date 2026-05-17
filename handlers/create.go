package handlers

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"strconv"
	"urlShortener/store"

	"github.com/gorilla/mux"
)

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

	h.linksStore.AddLink(string(long_url))
	storeSize := strconv.Itoa(h.linksStore.GetSize())

	w.WriteHeader(http.StatusCreated)
	if _, err := w.Write([]byte("localhost:8080/" + storeSize)); err != nil {
		fmt.Println("Ошибка при записи в тело HTTP запроса")
		return
	}
}

func (h HTTPHandlers) HandleOpenURL(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r) // считали в типе string
	idShortLink_string := vars["id"]
	idShortLink_int, err := strconv.Atoi(idShortLink_string)
	if err != nil {
		fmt.Println("Ошибка при конвертации номера ссылки в int")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	longLink, err := h.linksStore.GetLink(idShortLink_int)
	if err != nil {
		if errors.Is(err, store.ErrNoSuchID) {
			w.WriteHeader(http.StatusBadRequest)
			return
		} else {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
	}

	// Открыть ссылку можно через http.Get()
	if err := openURL(longLink); err != nil {
		fmt.Println("Ошибка при попытке открыть ссылку!")
		return
	}
}
