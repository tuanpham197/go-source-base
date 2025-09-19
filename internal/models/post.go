package models

type CreatePostInput struct {
	Title    string `json:"title" binding:"required"`
	Content  string `json:"content" binding:"required"`
	Slug     string `json:"slug" binding:"required"`
	AuthorID uint64 `json:"author_id" binding:"required"`
}
