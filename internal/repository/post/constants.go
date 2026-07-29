package post

const authorColumn string = "author"
const bodyColumn string = "body"
const createdAtColumn string = "created_at"
const idColumn string = "id"
const scoreColumn string = "score"
const subredditNameColumn string = "subreddit_name"
const titleColumn string = "title"
const updatedAtColumn string = "updated_at"

const postsTable string = "posts"

var postsTableAllColumns = []string{"id", "author", "title", "body", "subreddit_name", "score", "created_at", "updated_at"}

const conflictErrorCode = "23505"
const pgForeignKeyValidation = "23503"
