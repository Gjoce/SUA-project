# Members: registration, login, JWT and roles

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

POST {{members}}/auth/register
{"name": "Ana Novak", "email": "{{email}}", "password": "secret123"}
HTTP 409
[Asserts]
jsonpath "$.message" contains "email already registered"

POST {{members}}/auth/register
{"name": "", "email": "not-an-email", "password": "short"}
HTTP 400

POST {{members}}/auth/login
{"email": "{{email}}", "password": "wrong-password"}
HTTP 401
[Asserts]
jsonpath "$.message" contains "wrong email or password"

POST {{members}}/auth/login
{"email": "{{email}}", "password": "secret123"}
HTTP 200
[Captures]
token: jsonpath "$.accessToken"
[Asserts]
jsonpath "$.tokenType" == "Bearer"
jsonpath "$.expiresIn" == 3600

GET {{members}}/auth/me
Authorization: Bearer {{token}}
HTTP 200
[Asserts]
jsonpath "$.id" == {{member_id}}
jsonpath "$.role" == "MEMBER"

GET {{members}}/auth/me
HTTP 401

GET {{members}}/auth/me
Authorization: Bearer not.a.jwt
HTTP 401

GET {{members}}/members/{{member_id}}
Authorization: Bearer {{token}}
HTTP 200
[Asserts]
jsonpath "$.email" == "{{email}}"

GET {{members}}/members
Authorization: Bearer {{token}}
HTTP 403

PUT {{members}}/members/{{member_id}}
Authorization: Bearer {{token}}
{"name": "Ana", "email": "{{email}}", "role": "LIBRARIAN"}
HTTP 403

PUT {{members}}/members/{{member_id}}
Authorization: Bearer {{token}}
{"name": "Ana N.", "email": "{{email}}"}
HTTP 200
[Asserts]
jsonpath "$.name" == "Ana N."

PUT {{members}}/members/{{member_id}}/password
Authorization: Bearer {{token}}
{"currentPassword": "wrong", "newPassword": "secret456"}
HTTP 400
[Asserts]
jsonpath "$.message" contains "current password is wrong"

PUT {{members}}/members/{{member_id}}/password
Authorization: Bearer {{token}}
{"currentPassword": "secret123", "newPassword": "secret456"}
HTTP 204

POST {{members}}/auth/login
{"email": "{{admin_email}}", "password": "{{admin_password}}"}
HTTP 200
[Captures]
admin_token: jsonpath "$.accessToken"

GET {{members}}/members/1
Authorization: Bearer {{token}}
HTTP 403

GET {{members}}/members/999999999
Authorization: Bearer {{admin_token}}
HTTP 404
[Asserts]
jsonpath "$.message" contains "not found"

GET {{members}}/members
Authorization: Bearer {{admin_token}}
[Query]
query: {{email}}
HTTP 200
[Asserts]
jsonpath "$" count == 1

POST {{members}}/members
Authorization: Bearer {{token}}
{"name": "Sneaky", "email": "sneaky-{{newUuid}}@example.si", "password": "secret123", "role": "LIBRARIAN"}
HTTP 403

POST {{members}}/members
Authorization: Bearer {{admin_token}}
{"name": "Librarian", "email": "lib-{{newUuid}}@example.si", "password": "secret123", "role": "LIBRARIAN"}
HTTP 201
[Captures]
librarian_id: jsonpath "$.id"
[Asserts]
jsonpath "$.role" == "LIBRARIAN"

DELETE {{members}}/members/{{librarian_id}}
Authorization: Bearer {{token}}
HTTP 403

DELETE {{members}}/members/{{librarian_id}}
Authorization: Bearer {{admin_token}}
HTTP 204

DELETE {{members}}/members/{{librarian_id}}
Authorization: Bearer {{admin_token}}
HTTP 404

PUT {{members}}/members/{{member_id}}
Authorization: Bearer {{admin_token}}
{"name": "Ana N.", "email": "{{email}}", "status": "suspended"}
HTTP 200
[Asserts]
jsonpath "$.status" == "suspended"

POST {{members}}/auth/login
{"email": "{{email}}", "password": "secret456"}
HTTP 403
[Asserts]
jsonpath "$.message" contains "suspended"

DELETE {{members}}/members
Authorization: Bearer {{token}}
[Query]
status: suspended
HTTP 403

DELETE {{members}}/members
Authorization: Bearer {{admin_token}}
[Query]
status: suspended
HTTP 204

GET {{members}}/members/{{member_id}}
Authorization: Bearer {{admin_token}}
HTTP 404
