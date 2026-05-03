package manual

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func main() {
	url := "https://jsonplaceholder.typicode.com/posts"

	// Данные, которые будем отправлять
	data := map[string]string{
		"title":  "Hello",
		"body":   "World",
		"userId": "1",
	}

	// Конвертируем данные в JSON
	jsonData, err := json.Marshal(data)
	if err != nil {
		panic(err)
	}

	// Отправляем POST-запрос
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	// Читаем ответ
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}

	fmt.Println("Status Code:", resp.StatusCode)
	fmt.Println("Response Body:", string(body))

	/*url := "https://jsonplaceholder.typicode.com/posts"

	// Данные для отправки
	data := map[string]string{
		"title":  "foo",
		"body":   "bar",
		"userId": "1",
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		panic(err)
	}

	client := &http.Client{}
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		panic(err)
	}

	// Устанавливаем заголовок для JSON
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	fmt.Println("Status Code:", resp.StatusCode)*/

}
