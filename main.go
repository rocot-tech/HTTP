package main

import (
	"fmt"
	"net/http"
)

func paylHandler(w http.ResponseWriter, r *http.Request) {
	str := "Новый платеж обработан!"
	b := []byte(str)

	_, err := w.Write(b)
	if err != nil {
		fmt.Println("Во время записи HTTP ответа произошла ошиюка:", err.Error())
	} else {
		fmt.Println("Я корректно совершил оплату!")
	}

}

func canselHandler(w http.ResponseWriter, r *http.Request) {
	str := "Оплата отменена!"
	b := []byte(str)

	_, err := w.Write(b)
	if err != nil {
		fmt.Println("Во время записи HTTP ответа произошла ошиюка:", err.Error())
	} else {
		fmt.Println("Я корректно отменил оплату!")
	}

}

func handler(w http.ResponseWriter, r *http.Request) {
	str := "Hello, world!"
	b := []byte(str)

	_, err := w.Write(b)
	if err != nil {
		fmt.Println("Во время записи HTTP ответа произошла ошиюка:", err.Error())
	} else {
		fmt.Println("Я корректно обработал HTTP запрос!")
	}

}

func main() {
	http.HandleFunc("/defoult", handler)
	http.HandleFunc("/pay", paylHandler)
	http.HandleFunc("/cansel", canselHandler)

	fmt.Println("Запускаю HTTP сервер!")
	err := http.ListenAndServe(":9091", nil)
	if err != nil {
		fmt.Println("Произошла ошибка:", err.Error())
	}
	fmt.Println("Программа закончила свое выполнение!")

}
