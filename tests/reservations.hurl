# Reservations: availability check, preferences and both cancellation paths

POST {{members}}/auth/login
{"email":"{{admin_email}}","password":"{{admin_password}}"}
HTTP 200
[Captures]
admin_token: jsonpath "$.accessToken"

POST {{members}}/auth/register
{"name":"Test Member","email":"matej-{{newUuid}}@example.test","password":"test-pass-123"}
HTTP 201
[Captures]
member_id: jsonpath "$.id"
member_email: jsonpath "$.email"

POST {{members}}/auth/login
{"email":"{{member_email}}","password":"test-pass-123"}
HTTP 200
[Captures]
member_token: jsonpath "$.accessToken"

POST {{catalog}}/books
Authorization: Bearer {{admin_token}}
{"title":"Integration {{newUuid}}","author":"Test Author"}
HTTP 201
[Captures]
book_id: jsonpath "$.id"

GET {{reservations}}/health
HTTP 200
[Asserts]
jsonpath "$.status" == "ok"

GET {{reservations}}/docs/openapi.json
HTTP 200
[Asserts]
jsonpath "$.info.title" == "Reservations service"

GET {{reservations}}/reservations
HTTP 401

POST {{reservations}}/reservations
Authorization: Bearer {{member_token}}
{"memberId":{{member_id}},"bookId":999999999}
HTTP 404

POST {{inventory}}/copies
Authorization: Bearer {{admin_token}}
{"bookId":{{book_id}},"barcode":"test-{{newUuid}}"}
HTTP 201
[Captures]
copy_id: jsonpath "$.id"

POST {{reservations}}/reservations
Authorization: Bearer {{member_token}}
{"memberId":{{member_id}},"bookId":{{book_id}}}
HTTP 409
[Asserts]
jsonpath "$.message" contains "copy is available"

PATCH {{inventory}}/copies/{{copy_id}}
Authorization: Bearer {{admin_token}}
{"status":"maintenance","expectedStatus":"available"}
HTTP 200

POST {{reservations}}/reservations
Authorization: Bearer {{member_token}}
{"memberId":{{member_id}},"bookId":{{book_id}}}
HTTP 201
[Captures]
reservation_id: jsonpath "$.id"
[Asserts]
jsonpath "$.status" == "active"

POST {{reservations}}/reservations
Authorization: Bearer {{member_token}}
{"memberId":{{member_id}},"bookId":{{book_id}}}
HTTP 409

GET {{reservations}}/reservations
Authorization: Bearer {{member_token}}
[Query]
memberId: {{member_id}}
HTTP 200
[Asserts]
jsonpath "$" count == 1

GET {{reservations}}/reservations/{{reservation_id}}
Authorization: Bearer {{member_token}}
HTTP 200
[Asserts]
jsonpath "$.bookId" == {{book_id}}

PUT {{reservations}}/reservations/{{reservation_id}}
Authorization: Bearer {{member_token}}
{"note":"Pickup in the afternoon"}
HTTP 200
[Asserts]
jsonpath "$.note" == "Pickup in the afternoon"

PUT {{reservations}}/reservations/{{reservation_id}}/notification
Authorization: Bearer {{member_token}}
{"notify":true}
HTTP 200
[Asserts]
jsonpath "$.notify" == true

DELETE {{reservations}}/reservations/{{reservation_id}}/note
Authorization: Bearer {{member_token}}
HTTP 204

GET {{reservations}}/reservations/{{reservation_id}}
Authorization: Bearer {{member_token}}
HTTP 200
[Asserts]
jsonpath "$.note" == ""

POST {{reservations}}/reservations/{{reservation_id}}/cancel
Authorization: Bearer {{member_token}}
HTTP 200
[Asserts]
jsonpath "$.status" == "cancelled"

PUT {{reservations}}/reservations/{{reservation_id}}
Authorization: Bearer {{member_token}}
{"note":"Already cancelled"}
HTTP 409

POST {{reservations}}/reservations
Authorization: Bearer {{member_token}}
{"memberId":{{member_id}},"bookId":{{book_id}}}
HTTP 201
[Captures]
reservation_id: jsonpath "$.id"

DELETE {{reservations}}/reservations/{{reservation_id}}
Authorization: Bearer {{member_token}}
HTTP 204

GET {{reservations}}/reservations/{{reservation_id}}
Authorization: Bearer {{member_token}}
HTTP 200
[Asserts]
jsonpath "$.status" == "cancelled"

DELETE {{inventory}}/copies/{{copy_id}}
Authorization: Bearer {{admin_token}}
HTTP 204

DELETE {{catalog}}/books/{{book_id}}
Authorization: Bearer {{admin_token}}
HTTP 204

DELETE {{members}}/members/{{member_id}}
Authorization: Bearer {{admin_token}}
HTTP 204
