package router

import (
	"net/http"

	"bitbucket-push.com/controller"
)

type Router struct {
	Route string
	Handler func(http.ResponseWriter, *http.Request)
}

// func JenkinsWebHook() Router {
// 	return Router{
// 		Route: "performance-check",
// 		Handler: controller.PerformanceCheck,
// 	}
// }

func ImageUpload() Router {
	return Router {
		Route: "/upload",
		Handler: controller.ImageUpload,
	}
}

func ImageDownload() Router {
	return Router{
		Route: "/download/",
		Handler: controller.ImageDownload,
	}
}