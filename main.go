package main

import (
	"net/http"
	"urlShortener/handlers"
	"urlShortener/store"

	"github.com/gorilla/mux"
)

/*
Сокращение:
Отправляется POST запрос, в теле которого в text формате передается длинная ссылка
Handler этого запроса достает из тела ссылку, генерирует новый номер для сократителя и
сохраняет в map'у {короткая_ссылка:длинная_ссылка}.

Переход:
Отправляется GET? запрос на localhost, где мы через "/id". Из этой ссылки мы достаем
вот этот "id", по которому мы в map'е ищем нужную нам ссылку. После того как мы ее нашли, мы
эту ссылку открываем.
*/

func enableCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next(w, r)
	}
}

func main() {
	linksStore := store.NewStore()
	handler := handlers.NewHTTPHandler(linksStore)

	r := mux.NewRouter()
	r.HandleFunc("/", enableCORS(handler.HandleShortenURL)).Methods("POST", "OPTIONS")
	r.HandleFunc("/{id}", enableCORS(handler.HandleOpenURL)).Methods("GET", "OPTIONS")

	if err := http.ListenAndServe(":8080", r); err != nil {
		panic("Ошибка запуска сервера!")
	}
}
