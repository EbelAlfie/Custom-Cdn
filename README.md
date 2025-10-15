Run
go run main.go

Contoh upload: 

```
curl --location 'http://myIP:8081/upload' \
--form 'file=@"/home/gli/Downloads/underwater.gif"'
```

Ganti aja file=@"" pakai image custom

Contoh download:
```
http://myIP:8081/download/underwater.gif
```


