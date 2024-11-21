# Topic 4

This is an API which allows users to create, update, review and delete accounts.  
Every user is assigned a role ``user``, which allows the owner of an account to interact with their account.  
``admin``'s and ``moderator``'s are present in the system, and only ``admin``'s are unlimited in their capabilities thus far.  
More precisely, admins are allowed to do the same to every user regardless of their ``role`` the same as they can with their own account.  
**``User`` is created using an email address, then assigned an ``id``. This ``id`` is key to most other interactions with the API afterward.**   
Users can vote for other users once a minute. One can either **upvote** or **downvote** another user. Users cannot vote for themselves. Users can revoke their votes. These votes show up for every profile and
are public information.  
Public information about users is cached and should not take much time to load if it was accessed in the previous minute. It is cached using Redis, but it is not required for proper operation. See more in [2.1](#21-preface)  
See _Documentation_ to learn how to use the API and make sure you have got everything required for proper functionality in _Prerequisites_.  
Also, there's gRPC.

## 1. Prerequisites

- Docker Desktop to make it work
- Postman to easily interact with it

## 2. Documentation

### 2.1 Preface
A user can control the application by interacting with the environment file. 
It is located in ``3/configs``.  
Fields are self-explanatory, but it is worth noting that ``POSTGRES_HOST``, ``POSTGRES_DBNAME`` and ``SECRET`` must be specified, otherwise the application will not proceed further than initialisation stage.  
For every other field, the default values (if not specified otherwise) are:
- ``POSTGRES_PORT: 5432`` - also default for postgres
- ``POSTGRES_USER: postgres`` - also default for postgres
- ``POSTGRES_PASSWORD: password`` _(because there must be non-nil password)_*; It is recommended to change it.
- ``POSTGRES_SSLMODE: disabled``
- ``POSTGRES_TIMEZONE: UTC`` - also default for postgres

Since Redis is used, these fields are also important: 
- ``REDIS_HOST`` - can be set, the application will not use cache if left empty. For operation in Docker, it should be set to ``redis``.
- ``REDIS_PORT`` - PORT to be paired with HOST, ``default = 6379`` 
- ``REDIS_PASSWORD`` - will default to ``password`` if not set, which is not secure. It is recommended to change it.

``SECRET`` is an important field, because it will be used for mostly all authorization in the API as it will serve as a signature for ``JSON Web Tokens``.  
**A user is expected to set it to something secure.**

*_If trust mode was used, like in dev stages, there could be no password at all_

#### 2.1.1 Password requirements

``"password"``: must be at least 8 symbols long, no longer than 32. Must contain:
- At least one lowercase latin letter
- At least one uppercase latin letter
- At least one digit
- At least one special character (``!#$%&()*./:;?@_-``)
- No characters outside the categories above.

#### 2.1.2 Authorization
The primary source for access is endpoint ``users/login``, which requires ``Basic Auth``:  
Username is user's email address.
**Status codes**:
- ``401``: incorrect password
- ``404``: user not found
- ``500``: something went wrong on the back-end.

``users/login``, if nothing goes wrong, will return a ``JWT`` with a 24-hour lifespan with ``200 (OK)`` status code. If something goes wrong, expect a ``500`` status code.  
This token must then be used to authorize the user to any protected endpoint.  
An example of how a token might look like: ``eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6ImpvaG5kb2UiLCJyb2xlIjoiYWRtaW4iLCJleHAiOjE2Mzg0MjIwMDAsImlhdCI6MTYzODQxODQwMH0._NJL5NjJKM4uVCaTZDE5ZoXzG8R1HekgNi7AdJP4LQA``  
**Each request requiring authorization must have a ``"Authorization: Bearer <your_jwt_token>"`` header with ``JWT``, otherwise a ``400`` status code will be returned.**

### 2.2 API

Single supported path: ``/users``. Status code ``401`` (Unauthorized) might appear if some requests are not made correctly.

``CRUD`` operations supported at this path:

#### POST

**Want** JSON: ``{"email": "value", "password": "value", "first_name": "value", "last_name": "value"}``  
**Input requirements**:
- ``"email"``: ``string`` must not be empty, must adhere to RFC 5322
- ``"password"``: ``string`` required, see [2.1.1](#211-password-requirements) for requirements.
- ``"first_name"``, ``"last_name"``: ``string`` must not be empty, only latin letters, no longer than 16 symbols

Example request:
```
curl --location --request POST "http://localhost:8080/users"
--header 'Content-Type: application/json'
--data '{
 "email": "user@example.com",
 "password": "Pa55word!",
 "first_name": "John",
 "last_name": "Doe"
}'
```

**Status codes and return values**:
- ``201``: successfully created a user. field ``"id"`` will specify the ``id`` ``uint`` of the newly-made user.
Example response: ``{"id": 1}``
- ``400``: invalid input values, field ``"message"`` ``string`` will specify the details.  
Example response: ``{"message": "email: not a valid email address"}``
- ``409``: a conflict in the system if there is a user with the same email address already. Field ``"message"`` ``string`` will specify the ``id`` of the conflicting record.  
Example response: ``{"message": "user user@example.com already exists: id=1"}``
- ``500``: something went wrong on the back-end.

#### GET
This GET request supports pagination, so accepts query parameters page and limit, where ``/users?page=1&limit=10``
are actually the default values, so they will be set to this if none are provided to overwrite them.  
``page`` has to be a ``uint > 1`` and ``limit`` must be ``uint`` in the interval ``[1,50]``.  
Example request:
```
curl --location --request GET "http://localhost:8080/users"
```

**Status codes and return values**:
- ``200``: OK. An array with struct entries ``id uint, first_name string, last_name string, role string, rating`` will be outputted to the user.
Example response:
```
{
  [  
     {
      "id": 1, "first_name": "John", "last_name": "Doe", "role": "user", "rating": 1
     },
     { 
       "id": 2, "first_name": "Jane", "last_name": "Smith", "role": "moderator", "rating": -1
     }
  ]
}
```
- ``400``: query parameters which are not ignored (``page, limit``) do not meet the format specified in the documentation.  
Example response: ``{"message": "page param must be greater than zero"}``
- ``500``: something went wrong on the back-end.

#### GET ``/users/:id``
This get request expects a ``uint > 1`` id of an existing user.

Example request:
```
curl --location --request GET "http://localhost:8080/users/1"
```

**Status codes and return values**:
- ``200``: OK. Fields ``id uint, first_name string, last_name string, role string, rating int (-1 || 1)`` of the respective user will be returned.  
Example response: ``{"id": 1, "first_name": "John", "last_name": "Doe", "role": "admin", "rating": 0}``
- ``400``: if ``id`` parameter does not meet the requirements described above.  
Example response: ``{"message": "id must be of type uint"}``
- ``404``: no user associated with ``id`` was found.
- ``500``: something went wrong on the back-end.

#### PATCH
**Requires [Authorization](#212-authorization); Make sure to read about the limitations for different roles [Intro](#topic-4)**  
**Want** JSON: ``{"id": value, "password": "value", "first_name": "value", "last_name": "value", "role": ""}``  
**Input requirements**:  
Every value should not be left empty only if the user is willing to change that value. This request will return an error if every value is left empty.
- ``"id"``: ``uint``
- ``"password"``: ``string`` **[Requirements](#211-password-requirements)**
- ``"first_name", "last_name"``: ``string`` only latin letters, no longer than 16 symbols
- ``"role"``: ``string`` should be equal to either of these: ``user || moderator || admin``

Example request:
```
curl --location --request PATCH "http://localhost:8080/users" 
--header 'Content-Type: application/json' 
--header "Authorization: Bearer <your_jwt_token>" 
--data '{
"id": 1,
"last_name": "Oswald",
"password": "NewPa55!"
}'
```

**Status codes and return values**:
- ``200``: updates were successfully applied. field ``"message"`` ``string`` will specify the changes made
Example response: ``{"message": "updated user 1: first_name: Harvey --> Dan"}``
- ``400``: invalid input values, field ``"message"`` ``string`` will specify the details.  
Example response: ``{"message": "all fields cannot be empty"}``
- ``401``: insufficient privileges to perform an update.
- ``404``: user not found
- ``500``: something went wrong on the back-end.

#### DELETE
**Requires [Authorization](#212-authorization); Make sure to read about the limitations for different roles [Intro](#topic-4)**  
**Want** JSON: ``{"id": value}``  
**Input requirements**:  
``id: uint``

Example request:
```
curl --location --request DELETE "http://localhost:8080/users"
--header "Authorization: Bearer <your_jwt_token>" 
--header 'Content-Type: application/json'
--data '{"id": 1}'
```

**Status codes and return values**:
- ``200``: user was deleted
- ``400``: ``jwt`` missing or invalid, ``id`` is invalid, or incorrect request body
- ``401``: insufficient privileges
- ``404``: user not found
- ``500``: something went wrong on the back-end.

#### Voting

All voting is done on the ``users/:id/vote`` Path. Two methods are supported: ``PUT`` and ``DELETE``.  
A ``uint > 1`` id of an existing user is expected as parameter.  

##### PUT
**Requires [Authorization](#212-authorization);**  
**Want** JSON: ``{"vote": -1 || 1}``, so a vote must be ``-1`` or ``1``.  

Example request:
```
curl --location --request PUT "http://localhost:8080/users/1/vote"
--header "Authorization: Bearer <your_jwt_token>"
--header 'Content-Type: application/json'
--data '{"vote": 1}'
```

**Status codes and return values**:
- ``202``: Accepted. Success
- ``400``: `jwt`` missing or invalid, ``id`` is invalid, incorrect request body, or ``vote`` value is invalid
- ``403``: User is trying to vote for himself, which is not allowed.  
  Example response: ``{"message": "you cannot withdraw votes for your profile"}``
- ``404``: no user associated with ``id`` was found.
- ``409``: rate limited. 1 minute must pass between subsequent votes from the same user.
- ``500``: something went wrong on the back-end.

##### DELETE
**Requires [Authorization](#212-authorization);** No request body expected.  

Example request:
```
curl --location --request DELETE "http://localhost:8080/users/1/vote"
--header "Authorization: Bearer <your_jwt_token>"
```

**Status codes and return values**:
- ``200``: OK. Vote successfully revoked.
- ``400``: ``jwt`` missing or invalid, ``id`` is invalid
- ``403``: User is trying to revoke a vote for himself, which is not allowed.  
  Example response: ``{"message": "you cannot withdraw votes for your profile"}``
- ``404``: none of your votes are associated with ``id``.
- ``500``: something went wrong on the back-end.
