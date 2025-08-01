package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Task struct {
	ID int `json:"id"`
	Desc string `json:"desc"`
	Status string `json:"status"` //todo, in-progress, done
	CreatedAt string `json:"createdAt"`
	UpdateAt string `json:"updateAt"`
}

type FuncJSONFile struct{
	filePath string
	Create func(filePath string)
	Read func(filePath string)[]Task
	Write func(filePath string, data []Task)
}

var JSONFile = FuncJSONFile{
	filePath: "list.json",
	Create: func(filePath string){
		_, err := os.Stat(filePath)
		isNotExist := os.IsNotExist(err)

		if isNotExist == true {
			file, err := os.OpenFile(filePath, os.O_CREATE | os.O_WRONLY, 0666)
			if err != nil {
				fmt.Print(err)
			}

			firstTask := [1]Task{
				{
					ID: 0,
					Desc: "Criacao do JSON",
					Status: "Finalizado",
					CreatedAt: time.Now().Local().Format(time.DateTime),
					UpdateAt: time.Now().Local().Format(time.DateTime),
				},
			}

			taskJson, err := json.Marshal(firstTask)
			if err != nil {
				fmt.Println("error:", err)
			}

			file.Write(taskJson)

			defer file.Close()
		}
	},
	Read: func(filePath string)(list []Task){
		data, err := os.ReadFile(filePath)
		if err != nil {
			fmt.Println("error:", err)
		}

		err = json.Unmarshal(data, &list)
		if err != nil {
			fmt.Println("error:", err)
		}

		return
	},
	Write: func (filePath string, data []Task){
		jsonData, err := json.Marshal(data)
		if err != nil {
				fmt.Println("error:", err)
		}
		
		os.WriteFile(filePath, jsonData, os.FileMode(os.O_WRONLY))
	},
}

func main(){
	JSONFile.Create(JSONFile.filePath)

	fmt.Println("-------------------------")
	fmt.Println("Todo List via Console")
	fmt.Print("-------------------------\n")

	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		fmt.Print(err)
	}

	inputArray := strings.Split(input, " ")
	comando := strings.Trim(strings.ToLower(inputArray[0]), "\n")

	switch comando {
		case "list":
			if len(inputArray) < 2 {
				ListTask("all")
			} else {
				ListTask(inputArray[1])
			}

		case "add":
			var desc string = strings.Join(inputArray[1:]," ")

			AddTask(strings.Trim(desc, "\n"))

		case "mark":
			id, err:= strconv.Atoi(inputArray[1])
			if err != nil{
				fmt.Printf("erro na conversao: %v", err)
			}

			var status string = strings.Trim(inputArray[2], "\n")
			if status == "todo" || status == "in-progress" || status == "done"{
				MarkTask(id, status)
			} else {
				fmt.Println(`Só é possível marcar as tarefas com "todo", "in-progress", "done"`)
				Retry()
			}

		case "update":
			id, err:= strconv.Atoi(inputArray[1])
			if err != nil{
				fmt.Printf("erro na conversao: %v", err)
			}

			var desc string = strings.Join(inputArray[2:]," ")
			UpdateTask(id, strings.Trim(desc, "\n"))

		case "delete":
			id, err:= strconv.Atoi(inputArray[1])
			if err != nil{
				fmt.Printf("erro na conversao: %v", err)
			}
			DeleteTask(id)

		default:
			fmt.Println("Funcão não existente")
			Retry()
		}

}

func ListTask(status string){
	data := JSONFile.Read(JSONFile.filePath)

	var list = []Task{}
	if status != "all"{
		for _, task := range data{
			if task.Status == status{
				list = append(list, task)
			}
		}
	} else {
		list = data
	}

	if len(list) == 0{
		fmt.Printf("Você não possui tarefas com o status %v\n", status)
	} else {
		for _, task := range list{
			fmt.Println("--------------------")
			fmt.Printf("ID: %v ", task.ID)
			fmt.Printf("Desc: %#v ", task.Desc)
			fmt.Printf("Status: %#v ", task.Status)
			fmt.Printf("CreateAt: %v ", task.CreatedAt)
			fmt.Printf("UpdateAt: %v \n", task.UpdateAt)
		}
	}
	Retry()
}

func AddTask(desc string){
	data := JSONFile.Read(JSONFile.filePath)
	
	var newTask = Task{
		ID: data[len(data)-1].ID + 1,
		Desc: desc,
		Status: "todo",
		CreatedAt: time.Now().Local().Format(time.DateTime),
		UpdateAt: time.Now().Local().Format(time.DateTime),
	}

	newData := append(data, newTask)

	JSONFile.Write(JSONFile.filePath, newData)
	fmt.Printf("Sua tarefa (Desc: %v) foi adicionada com sucesso!", desc)
	Retry()
}

func MarkTask(id int, status string){
	data := JSONFile.Read(JSONFile.filePath)
	
	for index, task := range data{
		if id > len(data) || id < 0{
			fmt.Println("ID não existe")
			Retry()
		} else if task.ID == id{
			data[index].Status = status
		}
	}

	JSONFile.Write(JSONFile.filePath, data)
	fmt.Printf("Sua tarefa (ID: %v) teve seu Status atualizado (Status: %v) com sucesso!", id, status)
	Retry()
}

func UpdateTask(id int, desc string){
	data := JSONFile.Read(JSONFile.filePath)
	
	for index, task := range data{
		if id > len(data) || id < 0{
			fmt.Println("ID não existe")
			Retry()
		} else if task.ID == id{
			data[index].Desc = desc
		}
	}

	JSONFile.Write(JSONFile.filePath, data)
	fmt.Printf("Sua tarefa (ID: %v) teve sua Desc atualizada (Desc: %v) com sucesso!", id, desc)
	Retry()
}

func DeleteTask(id int){
	data := JSONFile.Read(JSONFile.filePath)
	var newData = []Task{}
	
	for _, task := range data{
		if id > len(data) || id < 0{
			fmt.Println("ID não existe")
			Retry()
		} else if task.ID != id{
			newData = append(newData, task)
		}
	}

	JSONFile.Write(JSONFile.filePath, data)
	fmt.Printf("Sua tarefa (ID: %v) foi deletada com sucesso!", id)
	Retry()
}

func Retry(){
	fmt.Println("--------------------")
	fmt.Println("Gostaria de voltar ao Menu? [S/N]")

	var answer string
	fmt.Scanln(&answer)

	if strings.ToLower(answer) == "s"{
		main()
	} else {
		os.Exit(1)
	}
}