POST {{base_url}}/blogs/{{blog_id}}
Authorization: Bearer {{publish_token}}
Content-Type: application/json
{
  "name": "Hurl test blog"
}
HTTP 201

POST {{base_url}}/blogs/{{blog_id}}/posts
Authorization: Bearer {{publish_token}}
Content-Type: text/markdown
```
---
id: intro
title: Introduction
---
# Welcome

Hello **world**.
```
HTTP 201

GET {{base_url}}/blogs/{{blog_id}}/posts/intro
HTTP 200
[Asserts]
body contains "<strong>world</strong>"

GET {{base_url}}/blogs/{{blog_id}}/posts/intro/metadata
HTTP 200
[Asserts]
jsonpath "$.title" == "Introduction"

DELETE {{base_url}}/blogs/{{blog_id}}
Authorization: Bearer {{publish_token}}
HTTP 204
