# Reservations: availability check, preferences and both cancellation paths

POST {{members}}/auth/register
{"name":"Test Member","email":"matej-{{newUuid}}@example.test","password":"test-pass-123"}
HTTP 201
[Captures]
member_id: jsonpath "$.id"

POST {{catalog}}/books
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

POST {{reservations}}/reservations
{"memberId":{{member_id}},"bookId":999999999}
HTTP 404

POST {{inventory}}/copies
{"bookId":{{book_id}},"barcode":"test-{{newUuid}}"}
HTTP 201
[Captures]
copy_id: jsonpath "$.id"

POST {{reservations}}/reservations
{"memberId":{{member_id}},"bookId":{{book_id}}}
HTTP 409
[Asserts]
jsonpath "$.message" contains "copy is available"

PATCH {{inventory}}/copies/{{copy_id}}
{"status":"maintenance","expectedStatus":"available"}
HTTP 200

POST {{reservations}}/reservations
{"memberId":{{member_id}},"bookId":{{book_id}}}
HTTP 201
[Captures]
reservation_id: jsonpath "$.id"
[Asserts]
jsonpath "$.status" == "active"

POST {{reservations}}/reservations
{"memberId":{{member_id}},"bookId":{{book_id}}}
HTTP 409

GET {{reservations}}/reservations
[Query]
memberId: {{member_id}}
HTTP 200
[Asserts]
jsonpath "$" count == 1

GET {{reservations}}/reservations/{{reservation_id}}
HTTP 200
[Asserts]
jsonpath "$.bookId" == {{book_id}}

PUT {{reservations}}/reservations/{{reservation_id}}
{"note":"Pickup in the afternoon"}
HTTP 200
[Asserts]
jsonpath "$.note" == "Pickup in the afternoon"

PUT {{reservations}}/reservations/{{reservation_id}}/notification
{"notify":true}
HTTP 200
[Asserts]
jsonpath "$.notify" == true

DELETE {{reservations}}/reservations/{{reservation_id}}/note
HTTP 204

GET {{reservations}}/reservations/{{reservation_id}}
HTTP 200
[Asserts]
jsonpath "$.note" == ""

POST {{reservations}}/reservations/{{reservation_id}}/cancel
HTTP 200
[Asserts]
jsonpath "$.status" == "cancelled"

PUT {{reservations}}/reservations/{{reservation_id}}
{"note":"Already cancelled"}
HTTP 409

POST {{reservations}}/reservations
{"memberId":{{member_id}},"bookId":{{book_id}}}
HTTP 201
[Captures]
reservation_id: jsonpath "$.id"

DELETE {{reservations}}/reservations/{{reservation_id}}
HTTP 204

GET {{reservations}}/reservations/{{reservation_id}}
HTTP 200
[Asserts]
jsonpath "$.status" == "cancelled"

DELETE {{inventory}}/copies/{{copy_id}}
HTTP 204

DELETE {{catalog}}/books/{{book_id}}
HTTP 204

DELETE {{members}}/members/{{member_id}}
HTTP 204
