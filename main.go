package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type TodoItems struct {
	// tag_name
	Id          int        `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	CreatedAt   *time.Time `json:"created_at"`           // we use * meaning allow Null in this field
	UpdatedAt   *time.Time `json:"updated_at,omitempty"` // omitempty //not assign wrong
}

func main() {
	now := time.Now().UTC()

	item := TodoItems{
		Id:          1,
		Title:       "Task 1",
		Description: "Content 1",
		Status:      "Doing",
		// CreatedAt:   time.Now().UTC(), //this is pointer, not use like this
		// Step 1: define it
		// Step 2: use pointer in this line
		CreatedAt: &now,
		// UpdatedAt: nil, //what is nil ? => no value
		// is the zero value for pointers, slices, maps, channels, functions, interfaces and errors
		UpdatedAt: &now,
	}

	// convert struct to jsonstring
	jsData, err := json.Marshal(item)
	if err != nil {
		log.Fatalln(err)
	}

	// log.Println(jsData) //array byte

	log.Println(string(jsData))

	jsString := "{\"id\":1,\"title\":\"Task 1\",\"description\":\"Content 1\",\"status\":\"Doing\",\"created_at\":\"2026-12-07T04:13:26.762163916Z\",\"updated_at\":\"2026-12-07T04:13:26.762163916Z\"}"

	var item2 TodoItems

	// should use when func return one value
	// convert jsonstring to struct
	if err := json.Unmarshal([]byte(jsString), &item2); err != nil {
		log.Fatalln(err)
	}

	log.Println(item2)
	/*
		//full version unhide
		// err2 := json.Unmarshal([]byte(jsString), &item2)
		// if err2 != nil {
		// 	log.Fatalln(err2)
		// }
	*/

	/////////////////////////////////////////////////////
	r := gin.Default()
	// now I write to api
	v1 := r.Group("v1")
	{
		items := v1.Group("/items")
		{
			items.POST("")
			items.GET("")
			items.GET("/:id")
			items.PUT("")
			items.DELETE("/:id")
		}
	}

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})

	r.Run(":8080")

	/*
		RESTfull API:
		REpresentaional
		State
		Transfer
		Who create it ? => Roy Fielding

		Client sends a request <====== json =======> HTTP methods()  <====== HTTP =====> Server sends q request
		State Transfer
	*/
}
