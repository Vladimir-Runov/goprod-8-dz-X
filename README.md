# Urlshortener


```bat
cd c:\Users\Admin\Documents\go\git_netology\go-urlshortener
```

```go
go mod init go-urlshortener
go mod tidy
go run .     
```


### структура проекта
```txt
urlshortener/  
├── main.go             // HTTP-сервер и маршруты  
├── shortener.go        // Бизнес-логика сокращения URL  

├── shortener_test.go   // Unit-тесты бизнес-логики  
└── handlers_test.go    // Тесты HTTP-обработчиков  

```cmd
PS C:\Users\Admin\Documents\go\git_netology\go-urlshortener> go test -v
=== RUN   TestAboutHandler
--- PASS: TestAboutHandler (0.00s)
=== RUN   TestShortenHandler
--- PASS: TestShortenHandler (0.00s)
=== RUN   TestLstHandler
--- PASS: TestLstHandler (0.00s)
=== RUN   TestExitHandler
2026/06/18 18:59:44 Server is shutting down...
--- PASS: TestExitHandler (0.06s)
=== RUN   TestURLShortener
2026/06/18 18:59:44 TestURLShortener ... 
=== RUN   TestURLShortener/валидный_HTTP_URL
=== RUN   TestURLShortener/валидный_HTTPS_URL
=== RUN   TestURLShortener/невалидный_URL
=== RUN   TestURLShortener/невалидный_URL#01
=== RUN   TestURLShortener/пустая_строка
2026/06/18 18:59:44 ------ us mapInt2Ext list ----- 
2026/06/18 18:59:44 0) 7f827f8b24b45c69655e192006d744bf http://example.com
2026/06/18 18:59:44 1) 0b17d8207ca40aaa03e50d0c241e8725 https://google.com/search?q=test
2026/06/18 18:59:44 ------------------------------ 
2026/06/18 18:59:44 TestURLShortener exit Ok 
--- PASS: TestURLShortener (0.00s)
    --- PASS: TestURLShortener/валидный_HTTP_URL (0.00s)
    --- PASS: TestURLShortener/валидный_HTTPS_URL (0.00s)
    --- PASS: TestURLShortener/невалидный_URL (0.00s)
    --- PASS: TestURLShortener/невалидный_URL#01 (0.00s)
    --- PASS: TestURLShortener/пустая_строка (0.00s)
PASS
ok      go-urlshortener 0.769s


```txt   go tool cover -html=coverage.out
   
PS C:\Users\Admin\Documents\go\git_netology\go-urlshortener> go test cover ./...                        
# cover
package cover is not in std (C:\Program Files\Go\src\cover)
FAIL    cover [setup failed]
ok      go-urlshortener (cached)
FAIL
PS C:\Users\Admin\Documents\go\git_netology\go-urlshortener>    go test -coverprofile=coverage.out ./...
# .out
no required module provides package .out; to add it:
        go get .out
FAIL    .out [setup failed]
ok      go-urlshortener (cached)        coverage: 28.4% of statements
FAIL
PS C:\Users\Admin\Documents\go\git_netology\go-urlshortener>