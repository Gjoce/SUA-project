# Inventory: copies, locations, availability; Inventory -> Catalog call; atomic status change

POST {{catalog}}/books
{"title": "Dune", "author": "Frank Herbert"}
HTTP 201
[Captures]
book_id: jsonpath "$.id"

# --- locations ---

POST {{inventory}}/locations
{"name": "Shelf {{newUuid}}", "description": "Ground floor"}
HTTP 201
[Captures]
location_id: jsonpath "$.id"
location_name: jsonpath "$.name"

PUT {{inventory}}/locations/{{location_id}}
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
{"bookId": 999999999}
HTTP 404
[Asserts]
jsonpath "$.message" contains "not in the catalog"

POST {{inventory}}/copies
{"bookId": {{book_id}}, "barcode": "BC-{{newUuid}}", "locationId": {{location_id}}}
HTTP 201
[Captures]
copy_id: jsonpath "$.id"
barcode: jsonpath "$.barcode"
[Asserts]
jsonpath "$.status" == "available"
jsonpath "$.location" == "{{location_name}}"

POST {{inventory}}/copies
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

# Loans occupies the copy
PATCH {{inventory}}/copies/{{copy_id}}
{"status": "on_loan", "expectedStatus": "available"}
HTTP 200
[Asserts]
jsonpath "$.status" == "on_loan"

# A second loan of the same copy loses the race
PATCH {{inventory}}/copies/{{copy_id}}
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
HTTP 409
[Asserts]
jsonpath "$.message" contains "is on loan"

DELETE {{inventory}}/locations/{{location_id}}
HTTP 409
[Asserts]
jsonpath "$.message" contains "shelved here"

PATCH {{inventory}}/copies/{{copy_id}}
{"status": "available", "expectedStatus": "on_loan"}
HTTP 200

PUT {{inventory}}/copies/{{copy_id}}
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
HTTP 204

GET {{inventory}}/copies/{{copy_id}}
HTTP 404
[Asserts]
jsonpath "$.message" contains "not found"

DELETE {{inventory}}/locations/{{location_id}}
HTTP 204

DELETE {{catalog}}/books/{{book_id}}
HTTP 204
