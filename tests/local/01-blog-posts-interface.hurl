##
## Test the blog API.
##

## Create a new blog.
POST http://localhost:5555/blog/test
{
    "title": "Test blog",
    "description": "This is a test blog",
    "theme": "test",
}
HTTP 200

## Confirm that the blog was created.
GET http://localhost:5555/blog/test
HTTP 200
[Asserts]
jsonpath "$.id" == "test"
jsonpath "$.metadata.title" == "Test blog"
jsonpath "$.metadata.description" == "This is a test blog"
jsonpath "$.metadata.theme" == "test"
jsonpath "$.posts" == "{}"

## Now, create a post.
GET http://localhost:5555/blog/test/
X-CSRF-TOKEN: {{csrf_token}}
HTTP 302

## Verify the post was created.
GET



