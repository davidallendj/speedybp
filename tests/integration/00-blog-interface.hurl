GET {{base_url}}/status
HTTP 200

GET {{base_url}}/blogs
HTTP 200
[Asserts]
header "Content-Type" == "application/json"
