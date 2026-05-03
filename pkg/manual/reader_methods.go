package manual

func init5() {
	//заново сделать новый буфер
	//b4 := io.NopCloser(bytes.NewBuffer(bytesData)) //нету Seek
}

/*
	читает и выходит из EOF
	data, _ := io.ReadAll(os.Stdin)
	fmt.Println("data", string(data))*/
//echo 123 | go run play1.go

/*
	он читает и выходит из \n
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Введите текст: ")
	text, _ := reader.ReadString('\n')
	fmt.Println("Вы ввели:", text)*/

/*
readers
os.Open
bytes.Buffer{}
bytes.NewBuffer(bytes)
bytes.NewBufferString
strings.NewReader
bytes.NewReader(bytes)
req.Body io.ReadCloser!
res.Body io.ReadCloser!
os.Stdin!

bufio.NewReader - обертка
bufio.NewScanner - оберт\x00\x00\x00ка

writers
os.OpenFile
os.Create
bytes.Buffer
strings.Builder
os.Stdout!!!
http.ResponseWriter!
bufio.NewWriter обертка
r, w := io.Pipe() Создаёт соединение между writer и reader (используется для потоковой передачи).


интструменты которые работают с ридерами
reader.Read([]byte{...}) метод
io.ReadAll(r)
io.Copy
обертки сами себя могут читать
json.NewDecoder(r)

инструменты с писателями
w.Write
io.Copy
обертки сами себя могут читать
fmt.Fprintf
io.WriteString
json.NewEncoder
*/
