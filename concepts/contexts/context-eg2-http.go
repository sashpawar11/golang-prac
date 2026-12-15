package main

import (
	"context"
	"fmt"
)

type contextKey int

var UserID contextKey

func ProcessUserPost(ctx context.Context, postId int) {

	userId, ok := ctx.Value(UserID).(int) /// .() assert tpye
	if !ok {
		fmt.Println("Erorr Processing User Post..")
		return
	}

	fmt.Printf("Processing post for user = %d with postID =%d", userId, postId)
	return
}
func GetUserPost(postId int) {

	// create derived context (simualte http request)
	ctx := context.WithValue(context.Background(), UserID, 2412412)

	ProcessUserPost(ctx, postId)
}
func main() {

	GetUserPost(200)
}
