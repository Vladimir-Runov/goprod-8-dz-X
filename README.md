# Разработка тестируемого приложения (Urlshortener)


### структура проекта
```txt
urlshortener/  
├── main.go             // HTTP-сервер и маршруты  
├── shortener.go        // Бизнес-логика сокращения URL  

├── shortener_test.go   // Unit-тесты бизнес-логики  
└── handlers_test.go    // Тесты HTTP-обработчиков  

```
### инсталляция 
```bat
cd <...>\go-urlshortener
```

```go
go mod init go-urlshortener
go mod tidy
go run .     
```

### тестирование 
```bat
PS C:\Users\Admin\Documents\go\git_netology\go-urlshortener> go test
2026/06/20 10:00:51 shorten URL (short ID = g3m97fzy) -> https://example.com
2026/06/20 10:00:51 redirect (short ID = e92gy3jn) <- https://example.com
PASS
ok      go-urlshortener 0.091s
```  

### покрытие
```bat
PS C:\Users\Admin\Documents\go\git_netology\go-urlshortener> go test -cover                                                                                                                    
2026/06/20 10:00:56 shorten URL (short ID = j64cx0d4) -> https://example.com
2026/06/20 10:00:56 redirect (short ID = 2nwks8sd) <- https://example.com
PASS
coverage: 82.7% of statements
ok      go-urlshortener 0.096s
```