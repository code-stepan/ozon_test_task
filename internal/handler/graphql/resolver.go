package graphql

import (
	"encoding/json"
	"net/http"
	"net/url"
	"time"

	"ozon-posts-api/internal/domain"
	"ozon-posts-api/internal/service"

	"github.com/google/uuid"
	"github.com/graphql-go/graphql"
	"github.com/graphql-go/handler"
	"github.com/gorilla/websocket"
)

var allowedOrigins = map[string]bool{
	"localhost":      true,
	"127.0.0.1":      true,
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		if origin == "" {
			return true
		}
		u, err := url.Parse(origin)
		if err != nil {
			return false
		}
		return allowedOrigins[u.Hostname()]
	},
}

type Resolver struct {
	postService    *service.PostService
	commentService *service.CommentService
	subManager     *SubscriptionManager
	schema         graphql.Schema
}

func NewResolver(postService *service.PostService, commentService *service.CommentService) (*Resolver, error) {
	subManager := NewSubscriptionManager()
	r := &Resolver{
		postService:    postService,
		commentService: commentService,
		subManager:     subManager,
	}

	schema, err := r.initSchema()
	if err != nil {
		return nil, err
	}

	r.schema = schema
	return r, nil
}

func (r *Resolver) NotifyNewComment(comment *domain.Comment) {
	r.subManager.Notify(comment.PostID, comment)
}

func (r *Resolver) initSchema() (graphql.Schema, error) {
	var commentType *graphql.Object
	commentType = graphql.NewObject(graphql.ObjectConfig{
		Name: "Comment",
		Fields: graphql.FieldsThunk(func() graphql.Fields {
			return graphql.Fields{
				"id":         &graphql.Field{Type: graphql.NewNonNull(graphql.ID)},
				"postId":     &graphql.Field{Type: graphql.NewNonNull(graphql.ID)},
				"parentId":   &graphql.Field{Type: graphql.ID},
				"authorId":   &graphql.Field{Type: graphql.NewNonNull(graphql.ID)},
				"content":    &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
				"createdAt":  &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
				"children": &graphql.Field{
					Type: graphql.NewList(commentType),
					Resolve: func(p graphql.ResolveParams) (interface{}, error) {
						if comment, ok := p.Source.(domain.Comment); ok {
							return comment.Children, nil
						}
						if comment, ok := p.Source.(*domain.Comment); ok {
							return comment.Children, nil
						}
						return nil, nil
					},
				},
			}
		}),
	})

	subscriptionType := graphql.NewObject(graphql.ObjectConfig{
		Name: "Subscription",
		Fields: graphql.Fields{
			"commentAdded": &graphql.Field{
				Type: commentType,
				Args: graphql.FieldConfigArgument{
					"postId": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.ID)},
				},
			},
		},
	})

	pageInfoType := graphql.NewObject(graphql.ObjectConfig{
		Name: "PageInfo",
		Fields: graphql.Fields{
			"hasNextPage": &graphql.Field{Type: graphql.NewNonNull(graphql.Boolean)},
			"endCursor":   &graphql.Field{Type: graphql.String},
		},
	})

	commentEdgeType := graphql.NewObject(graphql.ObjectConfig{
		Name: "CommentEdge",
		Fields: graphql.Fields{
			"cursor": &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
			"node":   &graphql.Field{Type: commentType},
		},
	})

	commentConnectionType := graphql.NewObject(graphql.ObjectConfig{
		Name: "CommentConnection",
		Fields: graphql.Fields{
			"edges":      &graphql.Field{Type: graphql.NewNonNull(graphql.NewList(graphql.NewNonNull(commentEdgeType)))},
			"pageInfo":   &graphql.Field{Type: graphql.NewNonNull(pageInfoType)},
			"totalCount": &graphql.Field{Type: graphql.NewNonNull(graphql.Int)},
		},
	})

	pageInputType := graphql.NewInputObject(graphql.InputObjectConfig{
		Name: "PageInput",
		Fields: graphql.InputObjectConfigFieldMap{
			"first":  &graphql.InputObjectFieldConfig{Type: graphql.Int},
			"after":  &graphql.InputObjectFieldConfig{Type: graphql.String},
		},
	})

	postType := graphql.NewObject(graphql.ObjectConfig{
		Name: "Post",
		Fields: graphql.FieldsThunk(func() graphql.Fields {
			return graphql.Fields{
				"id":               &graphql.Field{Type: graphql.NewNonNull(graphql.ID)},
				"title":            &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
				"content":          &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
				"authorId":         &graphql.Field{Type: graphql.NewNonNull(graphql.ID)},
				"commentsDisabled": &graphql.Field{Type: graphql.NewNonNull(graphql.Boolean)},
				"createdAt": &graphql.Field{
					Type: graphql.NewNonNull(graphql.String),
					Resolve: func(p graphql.ResolveParams) (interface{}, error) {
						if post, ok := p.Source.(*domain.Post); ok {
							return post.CreatedAt.Format(time.RFC3339), nil
						}
						return nil, nil
					},
				},
				"comments": &graphql.Field{
					Type: graphql.NewNonNull(commentConnectionType),
					Args: graphql.FieldConfigArgument{
						"pagination": &graphql.ArgumentConfig{Type: pageInputType},
					},
					Resolve: func(p graphql.ResolveParams) (interface{}, error) {
						post, ok := p.Source.(*domain.Post)
						if !ok {
							return nil, nil
						}

						pagination := domain.PageInput{First: domain.DefaultPageSize}
						if pag, ok := p.Args["pagination"].(map[string]interface{}); ok {
							if first, ok := pag["first"].(int); ok {
								pagination.First = first
							}
							if after, ok := pag["after"].(string); ok {
								pagination.After = &after
							}
						}

						return r.commentService.GetCommentsByPostID(p.Context, post.ID, pagination)
					},
				},
			}
		}),
	})

	createPostInputType := graphql.NewInputObject(graphql.InputObjectConfig{
		Name: "CreatePostInput",
		Fields: graphql.InputObjectConfigFieldMap{
			"title":            &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.String)},
			"content":          &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.String)},
			"authorId":         &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.ID)},
			"commentsDisabled": &graphql.InputObjectFieldConfig{Type: graphql.Boolean},
		},
	})

	createCommentInputType := graphql.NewInputObject(graphql.InputObjectConfig{
		Name: "CreateCommentInput",
		Fields: graphql.InputObjectConfigFieldMap{
			"postId":   &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.ID)},
			"parentId": &graphql.InputObjectFieldConfig{Type: graphql.ID},
			"authorId": &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.ID)},
			"content":  &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.String)},
		},
	})

	rootQuery := graphql.NewObject(graphql.ObjectConfig{
		Name: "Query",
		Fields: graphql.Fields{
			"posts": &graphql.Field{
				Type: graphql.NewNonNull(graphql.NewList(graphql.NewNonNull(postType))),
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					return r.postService.ListPosts(p.Context)
				},
			},
			"post": &graphql.Field{
				Type: postType,
				Args: graphql.FieldConfigArgument{
					"id": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.ID)},
				},
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					id, _ := p.Args["id"].(string)
					return r.postService.GetPost(p.Context, id)
				},
			},
			"comments": &graphql.Field{
				Type: graphql.NewNonNull(commentConnectionType),
				Args: graphql.FieldConfigArgument{
					"postId":     &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.ID)},
					"pagination": &graphql.ArgumentConfig{Type: pageInputType},
				},
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					postID, _ := p.Args["postId"].(string)

					pagination := domain.PageInput{First: domain.DefaultPageSize}
					if pag, ok := p.Args["pagination"].(map[string]interface{}); ok {
						if first, ok := pag["first"].(int); ok {
							pagination.First = first
						}
						if after, ok := pag["after"].(string); ok {
							pagination.After = &after
						}
					}

					return r.commentService.GetCommentsByPostID(p.Context, postID, pagination)
				},
			},
		},
	})

	rootMutation := graphql.NewObject(graphql.ObjectConfig{
		Name: "Mutation",
		Fields: graphql.Fields{
			"createPost": &graphql.Field{
				Type: postType,
				Args: graphql.FieldConfigArgument{
					"input": &graphql.ArgumentConfig{Type: graphql.NewNonNull(createPostInputType)},
				},
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					inputMap, _ := p.Args["input"].(map[string]interface{})

					input := domain.CreatePostInput{
						Title:    inputMap["title"].(string),
						Content:  inputMap["content"].(string),
						AuthorID: inputMap["authorId"].(string),
					}

					if disabled, ok := inputMap["commentsDisabled"].(bool); ok {
						input.CommentsDisabled = disabled
					}

					post, err := r.postService.CreatePost(p.Context, input)
					if err != nil {
						return nil, err
					}

					return post, nil
				},
			},
			"createComment": &graphql.Field{
				Type: commentType,
				Args: graphql.FieldConfigArgument{
					"input": &graphql.ArgumentConfig{Type: graphql.NewNonNull(createCommentInputType)},
				},
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					inputMap, _ := p.Args["input"].(map[string]interface{})

					input := domain.CreateCommentInput{
						PostID:   inputMap["postId"].(string),
						AuthorID: inputMap["authorId"].(string),
						Content:  inputMap["content"].(string),
					}

					if parentID, ok := inputMap["parentId"].(string); ok {
						input.ParentID = &parentID
					}

					comment, err := r.commentService.CreateComment(p.Context, input)
					if err != nil {
						return nil, err
					}

					r.NotifyNewComment(comment)

					return comment, nil
				},
			},
			"disableComments": &graphql.Field{
				Type: postType,
				Args: graphql.FieldConfigArgument{
					"postId":   &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.ID)},
					"authorId": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.ID)},
				},
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					postID, _ := p.Args["postId"].(string)
					authorID, _ := p.Args["authorId"].(string)
					return r.postService.DisableComments(p.Context, postID, authorID)
				},
			},
			"enableComments": &graphql.Field{
				Type: postType,
				Args: graphql.FieldConfigArgument{
					"postId":   &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.ID)},
					"authorId": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.ID)},
				},
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					postID, _ := p.Args["postId"].(string)
					authorID, _ := p.Args["authorId"].(string)
					return r.postService.EnableComments(p.Context, postID, authorID)
				},
			},
		},
	})

	schemaConfig := graphql.SchemaConfig{
		Query:        rootQuery,
		Mutation:     rootMutation,
		Subscription: subscriptionType,
	}

	return graphql.NewSchema(schemaConfig)
}

func (r *Resolver) Handler() http.Handler {
	return handler.New(&handler.Config{
		Schema:   &r.schema,
		Pretty:   true,
		GraphiQL: true,
	})
}

func (r *Resolver) SubscriptionHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		conn, err := upgrader.Upgrade(w, req, nil)
		if err != nil {
			return
		}
		defer conn.Close()

		conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		conn.SetPongHandler(func(string) error {
			conn.SetReadDeadline(time.Now().Add(60 * time.Second))
			return nil
		})

		done := make(chan struct{})
		go func() {
			ticker := time.NewTicker(30 * time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-ticker.C:
					conn.WriteControl(websocket.PingMessage, []byte{}, time.Now().Add(5*time.Second))
				case <-done:
					return
				}
			}
		}()
		defer close(done)

		activeSubs := make(map[string]string)
		clientID := uuid.New().String()

		for {
			var msg struct {
				Type   string `json:"type"`
				PostID string `json:"postId"`
			}

			err = conn.ReadJSON(&msg)
			if err != nil {
				return
			}

			switch msg.Type {
			case "subscribe":
				if msg.PostID == "" {
					continue
				}
				if existingClientID, ok := activeSubs[msg.PostID]; ok {
					r.subManager.Unsubscribe(msg.PostID, existingClientID)
				}
				ch := r.subManager.Subscribe(msg.PostID, clientID)
				activeSubs[msg.PostID] = clientID

				go func(postID string, ch <-chan interface{}) {
					for data := range ch {
						payload, marshalErr := json.Marshal(data)
						if marshalErr != nil {
							continue
						}
						if writeErr := conn.SetWriteDeadline(time.Now().Add(10 * time.Second)); writeErr != nil {
							return
						}
						if writeErr := conn.WriteMessage(websocket.TextMessage, payload); writeErr != nil {
							return
						}
					}
				}(msg.PostID, ch)

			case "unsubscribe":
				if msg.PostID == "" {
					continue
				}
				if clientID, ok := activeSubs[msg.PostID]; ok {
					r.subManager.Unsubscribe(msg.PostID, clientID)
					delete(activeSubs, msg.PostID)
				}
			}
		}
	})
}
