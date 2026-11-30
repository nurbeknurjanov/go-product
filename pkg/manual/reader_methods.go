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
	fr, _ := os.Open("1.txt")
	reader := bufio.NewReader(fr)
	for {
		text, err := reader.ReadString('\n')
		if err == io.EOF {
			break
		}
		fmt.Print(text)
	}


	fr, _ := os.Open("1.txt")
	scanner := bufio.NewScanner(fr)
	for scanner.Scan() {
		fmt.Println(scanner.Text())
	}

	fw, _ := os.Create("2.txt")
	writer := bufio.NewWriter(fw)
	writer.WriteString("Hi")
	writer.Flush()
	writer.WriteString("Hello")
	writer.Flush()
*/
/*
readers
os.Open
bytes.Buffer{}
bytes.NewBuffer(bytes)
bytes.NewBufferString
strings.NewReader
bytes.NewReader(bytes)
req.Body io.ReadCloser!
os.Stdin!

bufio.NewReader - обертка
bufio.NewScanner - оберт\x00\x00\x00ка

writers
os.OpenFile
os.Create
bytes.Buffer buf.Reset()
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
