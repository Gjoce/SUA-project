# Reviews: eligibility from Loans, rating validation and moderation reports

POST {{members}}/auth/register
{"name":"Test Member","email":"matej-{{newUuid}}@example.test","password":"test-pass-123"}
HTTP 201
[Captures]
member_id: jsonpath "$.id"

POST {{members}}/auth/register
{"name":"Test Reporter","email":"reporter-{{newUuid}}@example.test","password":"test-pass-123"}
HTTP 201
[Captures]
reporter_id: jsonpath "$.id"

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

GET {{reviews}}/health
HTTP 200
[Asserts]
jsonpath "$.status" == "ok"

GET {{reviews}}/docs/openapi.json
HTTP 200
[Asserts]
jsonpath "$.info.title" == "Reviews service"

POST {{reviews}}/reviews
{"memberId":{{member_id}},"bookId":{{book_id}},"rating":6,"comment":"Invalid"}
HTTP 400

POST {{loans}}/loans
{"memberId":{{member_id}},"bookId":{{book_id}},"copyId":{{copy_id}}}
HTTP 201
[Captures]
loan_id: jsonpath "$.id"

POST {{reviews}}/reviews
{"memberId":{{member_id}},"bookId":{{book_id}},"rating":5,"comment":"Too early"}
HTTP 409
[Asserts]
jsonpath "$.message" contains "returned loan"

POST {{loans}}/loans/{{loan_id}}/return
HTTP 200

POST {{reviews}}/reviews
{"memberId":{{reporter_id}},"bookId":{{book_id}},"rating":5,"comment":"Never borrowed"}
HTTP 409

POST {{reviews}}/reviews
{"memberId":{{member_id}},"bookId":{{book_id}},"rating":5,"comment":"Good book"}
HTTP 201
[Captures]
review_id: jsonpath "$.id"
[Asserts]
jsonpath "$.memberId" == {{member_id}}

POST {{reviews}}/reviews
{"memberId":{{member_id}},"bookId":{{book_id}},"rating":4,"comment":"Duplicate"}
HTTP 409

GET {{reviews}}/books/{{book_id}}/reviews
HTTP 200
[Asserts]
jsonpath "$" count == 1
jsonpath "$[0].rating" == 5

GET {{reviews}}/reviews/{{review_id}}
HTTP 200
[Asserts]
jsonpath "$.comment" == "Good book"

PUT {{reviews}}/reviews/{{review_id}}
{"rating":4,"comment":"Revised review"}
HTTP 200
[Asserts]
jsonpath "$.rating" == 4

POST {{reviews}}/reviews/{{review_id}}/reports
{"memberId":{{member_id}},"reason":"Own review"}
HTTP 403

POST {{reviews}}/reviews/{{review_id}}/reports
{"memberId":{{reporter_id}},"reason":"Please check the comment"}
HTTP 201
[Captures]
report_id: jsonpath "$.id"

PUT {{reviews}}/reviews/{{review_id}}/reports/{{report_id}}
{"memberId":{{member_id}},"reason":"Someone else's report"}
HTTP 403

PUT {{reviews}}/reviews/{{review_id}}/reports/{{report_id}}
{"memberId":{{reporter_id}},"reason":"Updated reason"}
HTTP 200
[Asserts]
jsonpath "$.reason" == "Updated reason"

DELETE {{reviews}}/reviews/{{review_id}}/reports/{{report_id}}
HTTP 204

DELETE {{reviews}}/reviews/{{review_id}}/reports/{{report_id}}
HTTP 404

POST {{reviews}}/reviews/{{review_id}}/reports
{"memberId":{{reporter_id}},"reason":"Remove with the review"}
HTTP 201

DELETE {{reviews}}/reviews/{{review_id}}
HTTP 204

GET {{reviews}}/reviews/{{review_id}}
HTTP 404

DELETE {{loans}}/loans/{{loan_id}}
HTTP 204

DELETE {{inventory}}/copies/{{copy_id}}
HTTP 204

DELETE {{catalog}}/books/{{book_id}}
HTTP 204

DELETE {{members}}/members/{{member_id}}
HTTP 204

DELETE {{members}}/members/{{reporter_id}}
HTTP 204
