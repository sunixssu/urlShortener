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

func main() {
	linksStore := store.NewStore()
	handler := handlers.NewHTTPHandler(linksStore)

	r := mux.NewRouter()
	r.HandleFunc("/", handler.HandleShortenURL).Methods("POST")
	r.HandleFunc("/{id}", handler.HandleOpenURL).Methods("GET")

	if err := http.ListenAndServe(":8080", r); err != nil {
		panic("Ошибка запуска сервера!")
	}
}
