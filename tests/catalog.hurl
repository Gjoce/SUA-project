# Catalog: books and genres

# --- genres ---

POST {{catalog}}/genres
{"name": "Fantasy {{newUuid}}"}
HTTP 201
[Captures]
genre_id: jsonpath "$.id"
genre_name: jsonpath "$.name"

POST {{catalog}}/genres
{"name": "{{genre_name}}"}
HTTP 409
[Asserts]
jsonpath "$.message" contains "already exists"

PUT {{catalog}}/genres/{{genre_id}}
{"name": "Epic {{genre_name}}"}
HTTP 200
[Captures]
genre_name: jsonpath "$.name"

GET {{catalog}}/genres
HTTP 200
[Asserts]
jsonpath "$[*].name" contains "{{genre_name}}"

# --- books ---

POST {{catalog}}/books
{"title": "", "author": "Nobody"}
HTTP 400

POST {{catalog}}/books
{"title": "Missing genre", "author": "Nobody", "genreId": 999999999}
HTTP 400
[Asserts]
jsonpath "$.message" contains "does not exist"

POST {{catalog}}/books
{"title": "The Hobbit", "author": "J. R. R. Tolkien", "isbn": "978-0261103344", "publishedYear": 1937, "genreId": {{genre_id}}}
HTTP 201
[Captures]
book_id: jsonpath "$.id"
[Asserts]
jsonpath "$.genre" == "{{genre_name}}"

GET {{catalog}}/books/{{book_id}}
HTTP 200
[Asserts]
jsonpath "$.title" == "The Hobbit"
jsonpath "$.publishedYear" == 1937

GET {{catalog}}/books
[Query]
query: tolkien
genreId: {{genre_id}}
HTTP 200
[Asserts]
jsonpath "$" count == 1

PUT {{catalog}}/books/{{book_id}}
{"title": "The Hobbit, or There and Back Again", "author": "J. R. R. Tolkien", "genreId": {{genre_id}}}
HTTP 200
[Asserts]
jsonpath "$.title" == "The Hobbit, or There and Back Again"
jsonpath "$.isbn" not exists

# Genre is still used by the book
DELETE {{catalog}}/genres/{{genre_id}}
HTTP 409
[Asserts]
jsonpath "$.message" contains "is used by"

DELETE {{catalog}}/books/{{book_id}}
HTTP 204

GET {{catalog}}/books/{{book_id}}
HTTP 404
[Asserts]
jsonpath "$.message" contains "not found"

DELETE {{catalog}}/genres/{{genre_id}}
HTTP 204
