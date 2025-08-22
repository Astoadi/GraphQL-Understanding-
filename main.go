package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/graphql-go/graphql"
	"github.com/graphql-go/handler"
)

//users directory
//support get /graphql (users and a particular user)

type User struct {
	Id   string `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

var users = []User{
	{
		Id:   "1",
		Name: "alice",
		Age:  37,
	},
	{
		Id:   "2",
		Name: "Pepper",
		Age:  38,
	},
	{
		Id:   "3",
		Name: "Bruce",
		Age:  39,
	},
	{
		Id:   "4",
		Name: "Tony",
		Age:  48,
	},
}

// defining object
var userType = graphql.NewObject(graphql.ObjectConfig{
	Name: "User",
	Fields: graphql.Fields{
		"id": &graphql.Field{
			Type: graphql.String,
		},
		"name": &graphql.Field{
			Type: graphql.String,
		},
		"age": &graphql.Field{
			Type: graphql.Int,
		},
	},
})

// defining query type -- like what can user query
var queryType = graphql.NewObject(graphql.ObjectConfig{
	Name: "query",
	Fields: graphql.Fields{
		"users": &graphql.Field{
			Type: graphql.NewList(userType),
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				return users, nil
			},
		},

		"user": &graphql.Field{
			Type: userType,
			Args: graphql.FieldConfigArgument{
				"id": &graphql.ArgumentConfig{
					Type: graphql.String,
				},
			},
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				id := p.Args["id"].(string)
				for _, user := range users {
					if user.Id == id {
						return user, nil
					}
				}
				return nil, fmt.Errorf("user not found")
			},
		},
	},
})

// mutation
var mutationType = graphql.NewObject(graphql.ObjectConfig{
	Name: "mutation",
	Fields: graphql.Fields{
		"adduser": &graphql.Field{
			Type: userType,
			Args: graphql.FieldConfigArgument{
				"name": &graphql.ArgumentConfig{
					Type: graphql.NewNonNull(graphql.String),
				},
				"age": &graphql.ArgumentConfig{
					Type: graphql.NewNonNull(graphql.Int),
				},
			},
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				name := p.Args["name"].(string)
				age := p.Args["age"].(int)

				newUser := User{
					Id:   fmt.Sprintf("%d", len(users)+1),
					Name: name,
					Age:  age,
				}

				users = append(users, newUser)
				return newUser, nil
			},
		},
	},
})

// defining a schema
var schema, _ = graphql.NewSchema(graphql.SchemaConfig{
	Query:    queryType,
	Mutation: mutationType,
})

func main() {
	h := handler.New(&handler.Config{
		Schema:   &schema,
		Pretty:   true,
		GraphiQL: true,
	})

	http.Handle("/graphql", h)
	fmt.Println("graphql servere started")
	log.Fatal(http.ListenAndServe(":3015", nil))
}
