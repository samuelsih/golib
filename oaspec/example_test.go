package oaspec

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"net/http"

	"github.com/guregu/null/v6"
)

// printJSON prints v as indented, deterministic JSON.
func printJSON(v any) {
	data, err := json.Marshal(v, json.Deterministic(true), jsontext.WithIndent("  "))
	if err != nil {
		panic(err)
	}
	fmt.Println(string(data))
}

// ExampleOpenAPI builds a complete OpenAPI 3.0 document: info, servers,
// tags, security, paths with operations, and reusable components.
func ExampleOpenAPI() {
	openapi := NewOpenAPI()

	openapi.Version = "1.0.0"
	openapi.Title = "Swagger Petstore"
	openapi.License = null.ValueFrom(License{
		Name: "MIT",
	})

	openapi.AddTag(nil)
	openapi.AddTag(NewTag("pets"))

	openapi.AddSecurityScheme("token", NewHTTPSecurityScheme("bearer", "JWT"))

	openapi.AddServer(NewServer("http://petstore.swagger.io/v1"))

	name := String().
		WithDesc("The name of the pet").
		WithValidation(&SchemaValidation{
			MinLength: null.ValueFrom(uint64(1)),
			MaxLength: null.ValueFrom(uint64(32)),
		})
	name.Example = "doggie"

	openapi.AddSchema("Pet", ObjectOf(Props{
		"id":   Long().WithDesc("The unique identifier of the pet"),
		"name": name,
		"tag":  String().WithDesc("The category of the pet"),
	}, "id", "name").WithTitle("Pet"))

	openapi.AddSchema("Pets", ItemsOf(openapi.RefSchema("Pet")))

	openapi.AddSchema("Error", ObjectOf(Props{
		"code":    Integer(),
		"message": String(),
	}, "code", "message"))

	{
		op := NewOperation("listPets")
		op.Summary = "List all pets"
		op.Tags = []string{"pets"}

		parameterLimit := QueryParameter("limit", Integer(), false).
			WithDesc("How many items to return at one time (max 100)")

		op.AddParameter(parameterLimit)

		{
			resp := NewResponse("An paged array of pets")

			s := String()
			s.Description = "A link to the next page of responses"
			resp.AddHeader("x-next", NewHeaderWithSchema(s))
			resp.AddContent("application/json", NewMediaTypeWithSchema(openapi.RefSchema("Pets")))

			op.AddResponse(http.StatusOK, resp)
		}

		{
			resp := NewResponse("unexpected error")
			resp.AddContent("application/json", NewMediaTypeWithSchema(openapi.RefSchema("Error")))

			op.SetDefaultResponse(resp)
		}

		openapi.AddOperation(GET, "/pets", op)
	}

	{
		op := NewOperation("createPets")
		op.Summary = "Create a pet"
		op.Tags = []string{"pets"}

		{
			resp := NewResponse("Null response")

			op.AddResponse(http.StatusNoContent, resp)
		}

		{
			resp := NewResponse("unexpected error")
			resp.AddContent("application/json", NewMediaTypeWithSchema(openapi.RefSchema("Error")))

			op.SetDefaultResponse(resp)
		}

		openapi.AddOperation(POST, "/pets", op)
	}

	data, _ := json.Marshal(openapi, json.Deterministic(true), jsontext.WithIndentPrefix("\t"), jsontext.WithIndent("\t"))
	fmt.Println(string(data))
	/* Output:
	{
		"openapi": "3.0.3",
		"info": {
			"title": "Swagger Petstore",
			"license": {
				"name": "MIT"
			},
			"version": "1.0.0"
		},
		"paths": {
			"/pets": {
				"get": {
					"tags": [
						"pets"
					],
					"summary": "List all pets",
					"operationId": "listPets",
					"parameters": [
						{
							"name": "limit",
							"in": "query",
							"description": "How many items to return at one time (max 100)",
							"schema": {
								"type": "integer",
								"format": "int32"
							}
						}
					],
					"responses": {
						"200": {
							"description": "An paged array of pets",
							"headers": {
								"x-next": {
									"schema": {
										"type": "string",
										"description": "A link to the next page of responses"
									}
								}
							},
							"content": {
								"application/json": {
									"schema": {
										"$ref": "#/components/schemas/Pets"
									}
								}
							}
						},
						"default": {
							"description": "unexpected error",
							"content": {
								"application/json": {
									"schema": {
										"$ref": "#/components/schemas/Error"
									}
								}
							}
						}
					}
				},
				"post": {
					"tags": [
						"pets"
					],
					"summary": "Create a pet",
					"operationId": "createPets",
					"responses": {
						"204": {
							"description": "Null response"
						},
						"default": {
							"description": "unexpected error",
							"content": {
								"application/json": {
									"schema": {
										"$ref": "#/components/schemas/Error"
									}
								}
							}
						}
					}
				}
			}
		},
		"servers": [
			{
				"url": "http://petstore.swagger.io/v1"
			}
		],
		"tags": [
			{
				"name": "pets"
			}
		],
		"components": {
			"schemas": {
				"Error": {
					"type": "object",
					"properties": {
						"code": {
							"type": "integer",
							"format": "int32"
						},
						"message": {
							"type": "string"
						}
					},
					"required": [
						"code",
						"message"
					]
				},
				"Pet": {
					"title": "Pet",
					"type": "object",
					"properties": {
						"id": {
							"type": "integer",
							"format": "int64",
							"description": "The unique identifier of the pet"
						},
						"name": {
							"type": "string",
							"maxLength": 32,
							"minLength": 1,
							"description": "The name of the pet",
							"example": "doggie"
						},
						"tag": {
							"type": "string",
							"description": "The category of the pet"
						}
					},
					"required": [
						"id",
						"name"
					]
				},
				"Pets": {
					"type": "array",
					"items": {
						"$ref": "#/components/schemas/Pet"
					}
				}
			},
			"securitySchemes": {
				"token": {
					"type": "http",
					"scheme": "bearer",
					"bearerFormat": "JWT"
				}
			}
		}
	}
	*/
}

// ExampleQueryParameter shows how to build a query parameter with a schema.
func ExampleQueryParameter() {
	param := QueryParameter("limit", Integer(), true).
		WithDesc("How many items to return at one time (max 100)")
	printJSON(param)
	// Output:
	// {
	//   "name": "limit",
	//   "in": "query",
	//   "description": "How many items to return at one time (max 100)",
	//   "required": true,
	//   "schema": {
	//     "type": "integer",
	//     "format": "int32"
	//   }
	// }
}

// ExampleItemsOf shows how to build an array schema.
func ExampleItemsOf() {
	ids := ItemsOf(Long())
	printJSON(ids)
	// Output:
	// {
	//   "type": "array",
	//   "items": {
	//     "type": "integer",
	//     "format": "int64"
	//   }
	// }
}

// ExampleObjectOf shows how to build an object schema with required members.
func ExampleObjectOf() {
	pet := ObjectOf(Props{
		"id":   Long(),
		"name": String(),
		"tag":  String(),
	}, "id", "name")
	printJSON(pet)
	// Output:
	// {
	//   "type": "object",
	//   "properties": {
	//     "id": {
	//       "type": "integer",
	//       "format": "int64"
	//     },
	//     "name": {
	//       "type": "string"
	//     },
	//     "tag": {
	//       "type": "string"
	//     }
	//   },
	//   "required": [
	//     "id",
	//     "name"
	//   ]
	// }
}

// ExampleSchema_WithValidation shows how to add constraints to a schema.
func ExampleSchema_WithValidation() {
	validation := &SchemaValidation{
		MinLength: null.ValueFrom(uint64(2)),
		MaxLength: null.ValueFrom(uint64(10)),
	}
	printJSON(String().WithValidation(validation))
	// Output:
	// {
	//   "type": "string",
	//   "maxLength": 10,
	//   "minLength": 2
	// }
}

// ExampleNewRequestBody shows how to build a request body.
func ExampleNewRequestBody() {
	body := NewRequestBody("Pet to add to the store", true)
	body.AddContent("application/json", NewMediaTypeWithSchema(String()))
	printJSON(body)
	// Output:
	// {
	//   "description": "Pet to add to the store",
	//   "required": true,
	//   "content": {
	//     "application/json": {
	//       "schema": {
	//         "type": "string"
	//       }
	//     }
	//   }
	// }
}

// ExampleNewOAuth2SecurityScheme shows how to build an OAuth2 security scheme.
func ExampleNewOAuth2SecurityScheme() {
	scheme := NewOAuth2SecurityScheme(OAuthFlowsObject{
		AuthorizationCode: null.ValueFrom(OAuthFlow{
			AuthorizationURL: "https://example.com/oauth/authorize",
			TokenURL:         "https://example.com/oauth/token",
			Scopes: map[string]string{
				"read:pets": "read your pets",
			},
		}),
	})
	printJSON(scheme)
	// Output:
	// {
	//   "type": "oauth2",
	//   "flows": {
	//     "authorizationCode": {
	//       "authorizationUrl": "https://example.com/oauth/authorize",
	//       "tokenUrl": "https://example.com/oauth/token",
	//       "scopes": {
	//         "read:pets": "read your pets"
	//       }
	//     }
	//   }
	// }
}

// ExampleNewServer shows how to build a server with a variable.
func ExampleNewServer() {
	server := NewServer("https://{environment}.example.com/v1")
	server.AddVariable("environment", NewServerVariable("production"))
	printJSON(server)
	// Output:
	// {
	//   "url": "https://{environment}.example.com/v1",
	//   "variables": {
	//     "environment": {
	//       "default": "production"
	//     }
	//   }
	// }
}
