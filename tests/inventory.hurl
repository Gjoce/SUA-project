# Inventory: copies, locations, availability; Inventory -> Catalog call; atomic status change

POST {{members}}/auth/login
{"email": "{{admin_email}}", "password": "{{admin_password}}"}
HTTP 200
[Captures]
admin_token: jsonpath "$.accessToken"

POST {{members}}/auth/register
{"name": "Reader", "email": "reader-{{newUuid}}@example.si", "password": "secret123"}
HTTP 201
[Captures]
reader_email: jsonpath "$.email"

POST {{members}}/auth/login
{"email": "{{reader_email}}", "password": "secret123"}
HTTP 200
[Captures]
reader_token: jsonpath "$.accessToken"

POST {{catalog}}/books
Authorization: Bearer {{admin_token}}
{"title": "Dune", "author": "Frank Herbert"}
HTTP 201
[Captures]
book_id: jsonpath "$.id"

# --- locations ---

POST {{inventory}}/locations
Authorization: Bearer {{admin_token}}
{"name": "Shelf {{newUuid}}", "description": "Ground floor"}
HTTP 201
[Captures]
location_id: jsonpath "$.id"
location_name: jsonpath "$.name"

PUT {{inventory}}/locations/{{location_id}}
Authorization: Bearer {{admin_token}}
{"name": "{{location_name}}", "description": "First floor"}
HTTP 200
[Asserts]
jsonpath "$.description" == "First floor"

GET {{inventory}}/locations
HTTP 200
[Asserts]
jsonpath "$[*].name" contains "{{location_name}}"

# --- copies ---

# Inventory asks Catalog whether the book exists
POST {{inventory}}/copies
Authorization: Bearer {{admin_token}}
{"bookId": 999999999}
HTTP 404
[Asserts]
jsonpath "$.message" contains "not in the catalog"

POST {{inventory}}/copies
Authorization: Bearer {{admin_token}}
{"bookId": {{book_id}}, "barcode": "BC-{{newUuid}}", "locationId": {{location_id}}}
HTTP 201
[Captures]
copy_id: jsonpath "$.id"
barcode: jsonpath "$.barcode"
[Asserts]
jsonpath "$.status" == "available"
jsonpath "$.location" == "{{location_name}}"

POST {{inventory}}/copies
Authorization: Bearer {{admin_token}}
{"bookId": {{book_id}}, "barcode": "{{barcode}}"}
HTTP 409
[Asserts]
jsonpath "$.message" contains "barcode already in use"

GET {{inventory}}/books/{{book_id}}/availability
HTTP 200
[Asserts]
jsonpath "$.totalCopies" == 1
jsonpath "$.availableCopies" == 1
jsonpath "$.availableCopyIds[0]" == {{copy_id}}

PATCH {{inventory}}/copies/{{copy_id}}
{"status": "on_loan", "expectedStatus": "available"}
HTTP 401

POST {{inventory}}/copies
Authorization: Bearer {{reader_token}}
{"bookId": {{book_id}}}
HTTP 403

# Members may only borrow or return, never e.g. mark a copy as lost
PATCH {{inventory}}/copies/{{copy_id}}
Authorization: Bearer {{reader_token}}
{"status": "lost", "expectedStatus": "available"}
HTTP 403
[Asserts]
jsonpath "$.message" contains "only borrow or return"

PATCH {{inventory}}/copies/{{copy_id}}
Authorization: Bearer {{reader_token}}
{"status": "on_loan"}
HTTP 403

# Loans occupies the copy with the member's forwarded token
PATCH {{inventory}}/copies/{{copy_id}}
Authorization: Bearer {{reader_token}}
{"status": "on_loan", "expectedStatus": "available"}
HTTP 200
[Asserts]
jsonpath "$.status" == "on_loan"

# A second loan of the same copy loses the race
PATCH {{inventory}}/copies/{{copy_id}}
Authorization: Bearer {{reader_token}}
{"status": "on_loan", "expectedStatus": "available"}
HTTP 409
[Asserts]
jsonpath "$.message" contains "expected available"

GET {{inventory}}/books/{{book_id}}/availability
HTTP 200
[Asserts]
jsonpath "$.totalCopies" == 1
jsonpath "$.availableCopies" == 0

DELETE {{inventory}}/copies/{{copy_id}}
Authorization: Bearer {{admin_token}}
HTTP 409
[Asserts]
jsonpath "$.message" contains "is on loan"

DELETE {{inventory}}/locations/{{location_id}}
Authorization: Bearer {{admin_token}}
HTTP 409
[Asserts]
jsonpath "$.message" contains "shelved here"

PATCH {{inventory}}/copies/{{copy_id}}
Authorization: Bearer {{reader_token}}
{"status": "available", "expectedStatus": "on_loan"}
HTTP 200

PUT {{inventory}}/copies/{{copy_id}}
Authorization: Bearer {{admin_token}}
{"bookId": {{book_id}}, "barcode": "{{barcode}}"}
HTTP 200
[Asserts]
jsonpath "$.locationId" not exists

GET {{inventory}}/copies
[Query]
bookId: {{book_id}}
status: available
HTTP 200
[Asserts]
jsonpath "$" count == 1

GET {{inventory}}/copies/{{copy_id}}
HTTP 200
[Asserts]
jsonpath "$.status" == "available"

DELETE {{inventory}}/copies/{{copy_id}}
Authorization: Bearer {{admin_token}}
HTTP 204

GET {{inventory}}/copies/{{copy_id}}
HTTP 404
[Asserts]
jsonpath "$.message" contains "not found"

DELETE {{inventory}}/locations/{{location_id}}
Authorization: Bearer {{admin_token}}
HTTP 204

DELETE {{catalog}}/books/{{book_id}}
Authorization: Bearer {{admin_token}}
HTTP 204
