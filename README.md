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
PS C:\Users\Admin\Documents\go\git_netology\go-urlshortener> go test
2026/06/18 13:59:22 TestAboutHandler
2026/06/18 13:59:22 TestShortenHandler
2026/06/18 13:59:22 TestLstHandler
2026/06/18 13:59:22 TestExitHandler
2026/06/18 13:59:22 Server is shutting down...
2026/06/18 13:59:22 TestURLShortener ... 
2026/06/18 13:59:22 ------ us mapInt2Ext list ----- 
2026/06/18 13:59:22 0) aad495fd1f1366555d725ae7840314c5 http://example.com
2026/06/18 13:59:22 1) 7f512f1aaf9b0f80adead4d07de4cd2a https://google.com/search?q=test
2026/06/18 13:59:22 ------------------------------ 
2026/06/18 13:59:22 TestURLShortener exit Ok 
PASS
ok      go-urlshortener 0.782s
```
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