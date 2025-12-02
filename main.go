package main

import (
	"fmt"
	"log"
	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"os"
)

type Todo struct {
    ID        int    `json:"id"`       
    Completed bool   `json:"completed"` 
    Body      string `json:"body"`      
}


func main(){
	fmt.Println("Hello!")
	app := fiber.New()
	err := godotenv.Load(".env")
	if err !=nil{
		log.Fatal("Error loading .env file")
	}
	PORT := os.Getenv("PORT")
	todos := []Todo{}

	// return todos
	app.Get("/api/todos", func(c *fiber.Ctx) error{
		return c.Status(200).JSON(fiber.Map{"msg": "hello world!"})
	})
	//create a todo
	app.Post("/api/todos", func(c *fiber.Ctx) error {
		todo := &Todo{}//it points to (creating a struct that have body and all dat)
		if err := c.BodyParser(todo); err != nil {
			return err
		}
		if todo.Body == ""{
			return c.Status(400).JSON(fiber.Map{"error":"Todo body is required"})
		}
		todo.ID = len(todos) + 1
		todos = append(todos, *todo)//it is a pointer

		return c.Status(201).JSON(todo)
	})
	//update a todo
	app.Patch("/api/todos/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")

		for i, todo := range todos {
			if fmt.Sprint(todo.ID) == id {
				todos[i].Completed = true
				return c.Status(200).JSON(todos[i])
			}
		}

		return c.Status(404).JSON(fiber.Map{"error": "Todo not found"})
	})
	//Delete a Todo
	// Delete a Todo
	app.Delete("/api/todos/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")

		for i, todo := range todos {
			if fmt.Sprint(todo.ID) == id {
				todos = append(todos[:i], todos[i+1:]...)
				return c.Status(200).JSON(fiber.Map{"msg": "Todo deleted"})
			}
		}

		return c.Status(404).JSON(fiber.Map{"error": "Todo not found"})
	})

	log.Fatal(app.Listen(":"+PORT))
}
//var x int = 5 //lt's say it's address is 0x0001
//var p *int = &x(it's address is 0x0001)
//fmt.Println(p) //output will be 0x0001
//fmt.Println(*p) //output is 5 it's value