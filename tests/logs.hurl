# Logs: services publish to RabbitMQ, the logs service imports, lists and deletes them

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
reader_id: jsonpath "$.id"

POST {{members}}/auth/login
{"email": "{{reader_email}}", "password": "secret123"}
HTTP 200
[Captures]
reader_token: jsonpath "$.accessToken"

# --- access ---

POST {{logs}}/logs
HTTP 401

POST {{logs}}/logs
Authorization: Bearer {{reader_token}}
HTTP 403

# --- start from an empty database ---

POST {{logs}}/logs
Authorization: Bearer {{admin_token}}
[Options]
delay: 1000
HTTP 200

DELETE {{logs}}/logs
Authorization: Bearer {{admin_token}}
HTTP 204

# --- one correlation ID across Catalog and Inventory ---

# A service creates a correlation ID when the caller sends none
GET {{catalog}}/books
HTTP 200
[Asserts]
header "X-Correlation-ID" exists

POST {{catalog}}/books
Authorization: Bearer {{admin_token}}
X-Correlation-ID: {{newUuid}}
{"title": "Logging in practice", "author": "Ana Novak"}
HTTP 201
[Captures]
book_id: jsonpath "$.id"
correlation_id: header "X-Correlation-ID"

# Inventory asks Catalog for the book and passes the same correlation ID on
POST {{inventory}}/copies
Authorization: Bearer {{admin_token}}
X-Correlation-ID: {{correlation_id}}
{"bookId": {{book_id}}}
HTTP 201
[Captures]
copy_id: jsonpath "$.id"
[Asserts]
header "X-Correlation-ID" == "{{correlation_id}}"

GET {{catalog}}/books/999999999
X-Correlation-ID: {{correlation_id}}
HTTP 404

# --- correlation across Loans, Reservations, Reviews and their dependencies ---

POST {{loans}}/loans
Authorization: Bearer {{reader_token}}
X-Correlation-ID: {{newUuid}}
{"memberId": {{reader_id}}, "bookId": {{book_id}}, "copyId": {{copy_id}}}
HTTP 201
[Captures]
loan_id: jsonpath "$.id"
loan_correlation_id: header "X-Correlation-ID"

POST {{reservations}}/reservations
Authorization: Bearer {{reader_token}}
X-Correlation-ID: {{loan_correlation_id}}
{"memberId": {{reader_id}}, "bookId": {{book_id}}}
HTTP 201
[Captures]
reservation_id: jsonpath "$.id"
[Asserts]
header "X-Correlation-ID" == "{{loan_correlation_id}}"

POST {{loans}}/loans/{{loan_id}}/return
Authorization: Bearer {{reader_token}}
X-Correlation-ID: {{loan_correlation_id}}
HTTP 200

POST {{reviews}}/reviews
Authorization: Bearer {{reader_token}}
X-Correlation-ID: {{loan_correlation_id}}
{"memberId": {{reader_id}}, "bookId": {{book_id}}, "rating": 5, "comment": "Logged review"}
HTTP 201
[Captures]
review_id: jsonpath "$.id"
[Asserts]
header "X-Correlation-ID" == "{{loan_correlation_id}}"

# --- import from RabbitMQ ---

POST {{logs}}/logs
Authorization: Bearer {{admin_token}}
[Options]
delay: 1500
HTTP 200
[Asserts]
jsonpath "$.imported" >= 4

GET {{logs}}/logs/2000-01-01/2100-12-31
Authorization: Bearer {{admin_token}}
HTTP 200
[Asserts]
jsonpath "$[?(@.correlationId == '{{correlation_id}}')]" count >= 4
jsonpath "$[?(@.correlationId == '{{correlation_id}}')].service" contains "catalog"
jsonpath "$[?(@.correlationId == '{{correlation_id}}')].service" contains "inventory"
jsonpath "$[?(@.correlationId == '{{correlation_id}}' && @.service == 'inventory')].message" startsWith "POST /copies 201"
jsonpath "$[?(@.correlationId == '{{correlation_id}}' && @.service == 'catalog')].message" nth 1 startsWith "GET /books/{{book_id}} 200"
jsonpath "$[?(@.correlationId == '{{correlation_id}}' && @.level == 'WARN')].message" contains "not found: book 999999999"
jsonpath "$[?(@.correlationId == '{{loan_correlation_id}}')].service" contains "members"
jsonpath "$[?(@.correlationId == '{{loan_correlation_id}}')].service" contains "catalog"
jsonpath "$[?(@.correlationId == '{{loan_correlation_id}}')].service" contains "inventory"
jsonpath "$[?(@.correlationId == '{{loan_correlation_id}}' && @.service == 'loans')].message" nth 2 startsWith "GET /internal/loans/eligibility 200"
jsonpath "$[?(@.correlationId == '{{loan_correlation_id}}' && @.service == 'reservations')].message" startsWith "POST /reservations 201"
jsonpath "$[?(@.correlationId == '{{loan_correlation_id}}' && @.service == 'reviews')].message" startsWith "POST /reviews 201"
jsonpath "$[0].timestamp" exists
jsonpath "$[0].url" exists

GET {{logs}}/logs/2026-12-15/2026-12-14
Authorization: Bearer {{admin_token}}
HTTP 400

GET {{logs}}/logs/not-a-date/2026-12-14
Authorization: Bearer {{admin_token}}
HTTP 400

# --- delete ---

DELETE {{logs}}/logs
Authorization: Bearer {{reader_token}}
HTTP 403

DELETE {{logs}}/logs
Authorization: Bearer {{admin_token}}
HTTP 204

GET {{logs}}/logs/2000-01-01/2100-12-31
Authorization: Bearer {{admin_token}}
HTTP 200
[Asserts]
jsonpath "$" count == 0

# --- cleanup ---

DELETE {{reviews}}/reviews/{{review_id}}
Authorization: Bearer {{reader_token}}
HTTP 204

DELETE {{reservations}}/reservations/{{reservation_id}}
Authorization: Bearer {{reader_token}}
HTTP 204

DELETE {{loans}}/loans/{{loan_id}}
Authorization: Bearer {{reader_token}}
HTTP 204

DELETE {{inventory}}/copies/{{copy_id}}
Authorization: Bearer {{admin_token}}
HTTP 204

DELETE {{catalog}}/books/{{book_id}}
Authorization: Bearer {{admin_token}}
HTTP 204
