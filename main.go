package main

import (
	"fmt"
	"net/http"
	"time"
)

func handler2(w http.ResponseWriter, r *http.Request) {
	_, err := w.Write([]byte("Привет из ХЭНДЛЕР2"))
	if err != nil {
		fmt.Println("err", err.Error())
		return
	}
	fmt.Println("ХЭНДЛЕР2 отработал успешно!")
}

func handlerSleep(w http.ResponseWriter, r *http.Request) {
	time.Sleep(5 * time.Second)
	_, err := w.Write([]byte("HTTP response!"))
	if err != nil {
		fmt.Println("err", err.Error())
		return
	}

}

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

	http.HandleFunc("/", handler2)

	http.HandleFunc("/sleep", handlerSleep)

	fmt.Println("Запускаю HTTP сервер!")
	err := http.ListenAndServe(":9091", nil)
	if err != nil {
		fmt.Println("Произошла ошибка:", err.Error())
	}
	fmt.Println("Программа закончила свое выполнение!")

	первая пепре
	gntn


	3 от 1

	в мейн
}
