package controller

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"os"
	"strings"

	"bitbucket-push.com/model"
	"bitbucket-push.com/utils"
)

func ImageUpload(response http.ResponseWriter, request *http.Request) {
	request.ParseMultipartForm(32 << 20)
    file, header, err := request.FormFile("file")
   
	if err != nil {
		fmt.Println("Error Dapet data")
        response.WriteHeader(500)
		msg, _ := json.Marshal(model.BaseResponse[struct {Url string}] {
				Data: nil,
				Error: &model.ErrorModel{
					Status: 500,
					Message: "Error Dapet data",
				},
			},
		)
		response.Write(msg)
		return 
    }

    var buf bytes.Buffer

    defer file.Close()
    io.Copy(&buf, file)
    
	f, err := os.Create(fmt.Sprintf("image/%s", header.Filename))

    if err != nil {
		fmt.Println("Error Create file")
		response.WriteHeader(500)
		msg, _ := json.Marshal(
			model.BaseResponse[struct {Url string}] {
				Data: nil,
				Error: &model.ErrorModel{
					Status: 500,
					Message: "Error create file",
				},
			},
		)
		response.Write(msg)
        return
    }

    _, err = io.Copy(f, &buf)
	if err != nil {
		fmt.Println("Error save file")
		response.WriteHeader(500)
		msg, _ := json.Marshal(model.ErrorModel{
			Status: 500,
			Message: "Error save file",
		})
		response.Write(msg)
        return
	}

	myIp := utils.GetMyIp()
	fmt.Println(myIp)

	sucessResponse := model.BaseResponse[model.FileResponse] {
		Data: &model.FileResponse {
			Url: fmt.Sprintf("http://%s:8081/download/%s", myIp.String(), header.Filename), //Ganti aja pake port tunelling kalau males konek wifi heheeeeeee
		},
		Error: nil,
	}
	jsonRes, err := json.Marshal(sucessResponse)
	if err != nil {
		fmt.Println("Error decode")
		response.WriteHeader(500)
		msg, _ := json.Marshal(
			model.BaseResponse[struct {Url string}] {
				Data: nil,
				Error: &model.ErrorModel{
					Status: 500,
					Message: "Error decode",
				},
			},
		)
		response.Write(msg)
		return 
	}
	
	response.WriteHeader(201)
	response.Write(jsonRes)
}

func ImageDownload(response http.ResponseWriter, request *http.Request) {
	path := strings.Split(request.URL.Path, "/")
	filePath := fmt.Sprintf("image/%s", path[len(path)-1])

	file, err := ioutil.ReadFile(filePath)

	if err != nil {
		response.WriteHeader(404)
		msg, _ := json.Marshal(model.ErrorModel{
			Status: 404,
			Message: "File not found",
		})
		response.Write(msg)
		return 
	}

	fmt.Println("Someone is downloading file!")

	response.WriteHeader(200)
	response.Header().Add("Content-Type", "*/*")
	response.Write(file)
}