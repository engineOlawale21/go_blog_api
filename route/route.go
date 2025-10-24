// route.go
package route

import (
	"github.com/gorilla/mux"

	"go_blog_api/handler"
	"go_blog_api/middleware"
)

func NewRouter() *mux.Router {
	r := mux.NewRouter()
	// create a post
	r.HandleFunc("/create", handler.CreatePost).Methods("POST")
	// list the titles of all posts
	r.HandleFunc("/list", handler.ListPosts).Methods("GET")
	// get a post by the post title
	r.HandleFunc("/post", handler.GetPostByTitle).Methods("GET")
	// edit a post
	r.HandleFunc("/edit", handler.UpdatePost).Methods("PUT")
	// delete a blog post
	r.HandleFunc("/delete", middleware.RequireAuth(handler.DeletePost)).Methods("DELETE")
	return r
}
