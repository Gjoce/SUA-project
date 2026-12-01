# Loans: borrowing, status transitions, editing and cleanup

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

POST {{inventory}}/copies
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

POST {{loans}}/loans
{"bookId":{{book_id}},"copyId":{{copy_id}}}
HTTP 400

POST {{loans}}/loans
{"memberId":999999999,"bookId":{{book_id}},"copyId":{{copy_id}}}
HTTP 404

POST {{loans}}/loans
{"memberId":{{member_id}},"bookId":999999999,"copyId":{{copy_id}}}
HTTP 400

POST {{loans}}/loans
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
{"memberId":{{member_id}},"bookId":{{book_id}},"copyId":{{copy_id}}}
HTTP 409

GET {{loans}}/loans/{{loan_id}}
HTTP 200
[Asserts]
jsonpath "$.memberId" == {{member_id}}

GET {{loans}}/loans
[Query]
memberId: {{member_id}}
bookId: {{book_id}}
status: active
HTTP 200
[Asserts]
jsonpath "$" count == 1
jsonpath "$[0].id" == {{loan_id}}

PUT {{loans}}/loans/{{loan_id}}
{"dueAt":"2000-01-01T12:00:00Z"}
HTTP 400

PUT {{loans}}/loans/{{loan_id}}
{"dueAt":"2099-01-01T12:00:00Z"}
HTTP 200
[Asserts]
jsonpath "$.dueAt" == "2099-01-01T12:00:00Z"

PUT {{loans}}/loans/{{loan_id}}/note
{"note":"Handle with care"}
HTTP 200
[Asserts]
jsonpath "$.note" == "Handle with care"

DELETE {{loans}}/loans/{{loan_id}}/note
HTTP 204

GET {{loans}}/loans/{{loan_id}}
HTTP 200
[Asserts]
jsonpath "$.note" == ""

GET {{loans}}/internal/loans/eligibility
X-Service-Token: incorrect
[Query]
memberId: {{member_id}}
bookId: {{book_id}}
HTTP 401

GET {{loans}}/internal/loans/eligibility
X-Service-Token: {{service_token}}
[Query]
memberId: {{member_id}}
bookId: {{book_id}}
HTTP 200
[Asserts]
jsonpath "$.eligible" == false

DELETE {{loans}}/loans/{{loan_id}}
HTTP 409

POST {{loans}}/loans/{{loan_id}}/return
HTTP 200
[Asserts]
jsonpath "$.status" == "returned"

POST {{loans}}/loans/{{loan_id}}/return
HTTP 409

GET {{inventory}}/copies/{{copy_id}}
HTTP 200
[Asserts]
jsonpath "$.status" == "available"

GET {{loans}}/internal/loans/eligibility
X-Service-Token: {{service_token}}
[Query]
memberId: {{member_id}}
bookId: {{book_id}}
HTTP 200
[Asserts]
jsonpath "$.eligible" == true

DELETE {{loans}}/loans/{{loan_id}}
HTTP 204

GET {{loans}}/loans/{{loan_id}}
HTTP 404

POST {{loans}}/loans
{"memberId":{{member_id}},"bookId":{{book_id}},"copyId":{{copy_id}}}
HTTP 201
[Captures]
loan_id: jsonpath "$.id"

PATCH {{loans}}/loans/{{loan_id}}
HTTP 200
[Asserts]
jsonpath "$.status" == "returned"

DELETE {{loans}}/loans/{{loan_id}}
HTTP 204

DELETE {{inventory}}/copies/{{copy_id}}
HTTP 204

DELETE {{catalog}}/books/{{book_id}}
HTTP 204

DELETE {{members}}/members/{{member_id}}
HTTP 204
