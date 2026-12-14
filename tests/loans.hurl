# Loans: borrowing, status transitions, editing and cleanup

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

POST {{inventory}}/copies
Authorization: Bearer {{admin_token}}
{"bookId":{{book_id}},"barcode":"test-{{newUuid}}"}
HTTP 201
[Captures]
copy_id: jsonpath "$.id"

GET {{loans}}/health
HTTP 200
[Asserts]
jsonpath "$.status" == "ok"

GET {{loans}}/docs/openapi.json
HTTP 200
[Asserts]
jsonpath "$.info.title" == "Loans service"

GET {{loans}}/loans
HTTP 401

GET {{loans}}/loans
Authorization: Bearer invalid
HTTP 401

POST {{loans}}/loans
Authorization: Bearer {{member_token}}
{"bookId":{{book_id}},"copyId":{{copy_id}}}
HTTP 400

POST {{loans}}/loans
Authorization: Bearer {{member_token}}
{"memberId":999999999,"bookId":{{book_id}},"copyId":{{copy_id}}}
HTTP 403

POST {{loans}}/loans
Authorization: Bearer {{member_token}}
{"memberId":{{member_id}},"bookId":999999999,"copyId":{{copy_id}}}
HTTP 400

POST {{loans}}/loans
Authorization: Bearer {{member_token}}
{"memberId":{{member_id}},"bookId":{{book_id}},"copyId":{{copy_id}}}
HTTP 201
[Captures]
loan_id: jsonpath "$.id"
[Asserts]
jsonpath "$.status" == "active"

GET {{inventory}}/copies/{{copy_id}}
HTTP 200
[Asserts]
jsonpath "$.status" == "on_loan"

POST {{loans}}/loans
Authorization: Bearer {{member_token}}
{"memberId":{{member_id}},"bookId":{{book_id}},"copyId":{{copy_id}}}
HTTP 409

GET {{loans}}/loans/{{loan_id}}
Authorization: Bearer {{member_token}}
HTTP 200
[Asserts]
jsonpath "$.memberId" == {{member_id}}

GET {{loans}}/loans
Authorization: Bearer {{member_token}}
[Query]
memberId: {{member_id}}
bookId: {{book_id}}
status: active
HTTP 200
[Asserts]
jsonpath "$" count == 1
jsonpath "$[0].id" == {{loan_id}}

PUT {{loans}}/loans/{{loan_id}}
Authorization: Bearer {{member_token}}
{"dueAt":"2000-01-01T12:00:00Z"}
HTTP 400

PUT {{loans}}/loans/{{loan_id}}
Authorization: Bearer {{member_token}}
{"dueAt":"2099-01-01T12:00:00Z"}
HTTP 200
[Asserts]
jsonpath "$.dueAt" == "2099-01-01T12:00:00Z"

PUT {{loans}}/loans/{{loan_id}}/note
Authorization: Bearer {{member_token}}
{"note":"Handle with care"}
HTTP 200
[Asserts]
jsonpath "$.note" == "Handle with care"

DELETE {{loans}}/loans/{{loan_id}}/note
Authorization: Bearer {{member_token}}
HTTP 204

GET {{loans}}/loans/{{loan_id}}
Authorization: Bearer {{member_token}}
HTTP 200
[Asserts]
jsonpath "$.note" == ""

GET {{loans}}/internal/loans/eligibility
Authorization: Bearer invalid
[Query]
memberId: {{member_id}}
bookId: {{book_id}}
HTTP 401

GET {{loans}}/internal/loans/eligibility
Authorization: Bearer {{member_token}}
[Query]
memberId: {{member_id}}
bookId: {{book_id}}
HTTP 200
[Asserts]
jsonpath "$.eligible" == false

DELETE {{loans}}/loans/{{loan_id}}
Authorization: Bearer {{member_token}}
HTTP 409

POST {{loans}}/loans/{{loan_id}}/return
Authorization: Bearer {{member_token}}
HTTP 200
[Asserts]
jsonpath "$.status" == "returned"

POST {{loans}}/loans/{{loan_id}}/return
Authorization: Bearer {{member_token}}
HTTP 409

GET {{inventory}}/copies/{{copy_id}}
HTTP 200
[Asserts]
jsonpath "$.status" == "available"

GET {{loans}}/internal/loans/eligibility
Authorization: Bearer {{member_token}}
[Query]
memberId: {{member_id}}
bookId: {{book_id}}
HTTP 200
[Asserts]
jsonpath "$.eligible" == true

DELETE {{loans}}/loans/{{loan_id}}
Authorization: Bearer {{member_token}}
HTTP 204

GET {{loans}}/loans/{{loan_id}}
Authorization: Bearer {{member_token}}
HTTP 404

POST {{loans}}/loans
Authorization: Bearer {{member_token}}
{"memberId":{{member_id}},"bookId":{{book_id}},"copyId":{{copy_id}}}
HTTP 201
[Captures]
loan_id: jsonpath "$.id"

PATCH {{loans}}/loans/{{loan_id}}
Authorization: Bearer {{member_token}}
HTTP 200
[Asserts]
jsonpath "$.status" == "returned"

DELETE {{loans}}/loans/{{loan_id}}
Authorization: Bearer {{member_token}}
HTTP 204

DELETE {{inventory}}/copies/{{copy_id}}
Authorization: Bearer {{admin_token}}
HTTP 204

DELETE {{catalog}}/books/{{book_id}}
Authorization: Bearer {{admin_token}}
HTTP 204

DELETE {{members}}/members/{{member_id}}
Authorization: Bearer {{admin_token}}
HTTP 204
