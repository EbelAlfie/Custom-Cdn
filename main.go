package main

import (
	"net/http"

	"bitbucket-push.com/router"
)

func main() {
	server := http.NewServeMux()

	//Routes
	// jenkinsRoute := router.JenkinsWebHook()

	// server.HandleFunc(jenkinsRoute.Route, jenkinsRoute.Handler)

	uploadRoute := router.ImageUpload() 
	downloadRoute := router.ImageDownload() //http://myIp:8081/download/20250628_211409.jpg atau pakai port tunneling
	
	server.HandleFunc(uploadRoute.Route, uploadRoute.Handler)
	server.HandleFunc(downloadRoute.Route, downloadRoute.Handler)

	http.ListenAndServe("0.0.0.0:8081", server)
}