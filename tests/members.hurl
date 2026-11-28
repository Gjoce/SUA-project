# Members: registration and member management

POST {{members}}/auth/register
{"name": "Ana Novak", "email": "ana-{{newUuid}}@example.si", "password": "secret123"}
HTTP 201
[Captures]
member_id: jsonpath "$.id"
email: jsonpath "$.email"
[Asserts]
jsonpath "$.role" == "MEMBER"
jsonpath "$.status" == "active"
jsonpath "$.password" not exists

# Same email again
POST {{members}}/auth/register
{"name": "Ana Novak", "email": "{{email}}", "password": "secret123"}
HTTP 409
[Asserts]
jsonpath "$.message" contains "email already registered"

# Validation from the OpenAPI schema
POST {{members}}/auth/register
{"name": "", "email": "not-an-email", "password": "short"}
HTTP 400

GET {{members}}/members/{{member_id}}
HTTP 200
[Asserts]
jsonpath "$.email" == "{{email}}"

GET {{members}}/members/999999999
HTTP 404
[Asserts]
jsonpath "$.message" contains "not found"

GET {{members}}/members
[Query]
query: {{email}}
HTTP 200
[Asserts]
jsonpath "$" count == 1

PUT {{members}}/members/{{member_id}}
{"name": "Ana N.", "email": "{{email}}", "status": "suspended"}
HTTP 200
[Asserts]
jsonpath "$.name" == "Ana N."
jsonpath "$.status" == "suspended"

PUT {{members}}/members/{{member_id}}/password
{"currentPassword": "wrong", "newPassword": "secret456"}
HTTP 400
[Asserts]
jsonpath "$.message" contains "current password is wrong"

PUT {{members}}/members/{{member_id}}/password
{"currentPassword": "secret123", "newPassword": "secret456"}
HTTP 204

POST {{members}}/members
{"name": "Librarian", "email": "lib-{{newUuid}}@example.si", "password": "secret123", "role": "LIBRARIAN"}
HTTP 201
[Captures]
librarian_id: jsonpath "$.id"
[Asserts]
jsonpath "$.role" == "LIBRARIAN"

DELETE {{members}}/members/{{librarian_id}}
HTTP 204

DELETE {{members}}/members/{{librarian_id}}
HTTP 404
[Asserts]
jsonpath "$.message" contains "not found"

# Remove every suspended member, Ana included
DELETE {{members}}/members
[Query]
status: suspended
HTTP 204

GET {{members}}/members
[Query]
status: suspended
HTTP 200
[Asserts]
jsonpath "$" count == 0

GET {{members}}/members/{{member_id}}
HTTP 404
[Asserts]
jsonpath "$.message" contains "not found"
