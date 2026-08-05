# gRPC User Management & Reputation API

This is a Go server which exposes a gRPC API. Conceptually, the system resembles a social network, which allows users to create, update, and delete their own account, as well as upvote or downvote the other users.

The voting system allows users to rate the other "profiles" once a minute:
  - One can either **upvote** or **downvote** another user. 
  - Users cannot vote for themselves. 
  - Users can revoke their votes. 
  
Every account has a rating connected to it, and said rating is public information.

### User Roles

There are 3 types of users, distinguished based on their role:
  - The default ``user`` role, which gives the owner control over their account. 
  - The ``moderator`` role.
  - The ``admin`` role.  Admins have full control over every user regardless of the user's ``role``. For example, they are allowed to update and delete any account.

## 1. Prerequisites

- Docker Desktop to run the project
- Some software to make API calls, e.g. Postman.

## 2. Documentation

### 2.1 Configurations
The application can be ran in different configurations based on the environment file in ``configs/``.  
The environment variables ``POSTGRES_HOST``, ``POSTGRES_DBNAME`` and ``SECRET`` must be specified, otherwise the application will not proceed past the initialisation step.  
``SECRET`` will be used for mostly all authorization in the API as it will serve as a signature for ``JSON Web Tokens``. **The application user is expected to set it to something secure.**

For every other field, the default values (if not specified otherwise) are:
- ``POSTGRES_PORT: 5432`` - ``postgres`` default.
- ``POSTGRES_USER: postgres`` - ``postgres`` default.
- ``POSTGRES_PASSWORD: password`` _(because there must be a non-nil password)_ - it is recommended to change it.
- ``POSTGRES_SSLMODE: disabled``.
- ``POSTGRES_TIMEZONE: UTC`` - ``postgres`` default.

Redis can be used to cache the public information about users, for which the following environment variables should be set: 
- ``REDIS_HOST`` - the application will not use cache if left empty. If the application is ran containerized, ``REDIS_HOST`` should be set to ``redis``.
- ``REDIS_PORT`` - PORT to be paired with HOST, ``default = 6379``. 
- ``REDIS_PASSWORD`` - will default to ``password`` if not set, which is not secure. It is recommended to change it.

<!-- *_If trust mode was used, like in dev stages, there could be no password at all_ -->

### 2.2 User Creation
A ``User`` account is created using an email address, after which an ``id`` is assigned to the said account. Most of the API calls must carry an ``id`` with or in them.
A user can be created by issuing a ``POST`` request on the ``/users`` path:
#### POST

**Want** JSON: ``{"email": "value", "password": "value", "first_name": "value", "last_name": "value"}``  
**Input requirements**:
- ``"email"``: ``string`` - must be non-empty, must adhere to RFC 5322.
- ``"password"``: ``string`` - required, see [2.2.1]() for requirements.
- ``"first_name"``, ``"last_name"``: ``string`` - must be non-empty; only latin letters, no longer than 16 symbols.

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
- ``201``: successfully created a user. Field ``"id"`` will specify the ``id`` ``uint`` of the newly-made user.
Example response: ``{"id": 1}``
- ``400``: invalid input values, field ``"message"`` ``string`` will specify the details.  
Example response: ``{"message": "email: not a valid email address"}``.
- ``409``: a conflict in the system if there is a user with the same email address already. Field ``"message"`` ``string`` will specify the ``id`` of the conflicting record.  
Example response: ``{"message": "user user@example.com already exists: id=1"}``.
- ``500``: something went wrong on the back-end.


#### 2.2.1 Password requirements

``"password"``: must be at least 8 symbols long, no longer than 32. Must contain:
- At least one lowercase latin letter
- At least one uppercase latin letter
- At least one digit
- At least one special character (``!#$%&()*./:;?@_-``)
- No characters outside the categories above.

### 2.3 API

Single supported path: ``/users``. Status code ``401`` (Unauthorized) might appear if some requests are not made correctly.

#### 2.3.1 Authorization
The primary source for access is the ``users/login`` endpoint, which requires ``Basic Auth``.  
Username is user's email address.
**Status codes**:
- ``401``: incorrect password
- ``404``: user not found
- ``500``: something went wrong on the back-end.

If nothing goes wrong, a ``JWT`` with a 24-hour lifespan will be returned along a ``200 (OK)`` status code. If something goes wrong, expect a ``500`` status code.  
The obtained token can then be used to authorize the user to any protected endpoint.    

#### 2.3.2 CRUD

**Each request requiring authorization must have a ``"Authorization: Bearer <your_jwt_token>"`` header with ``JWT``, otherwise a ``400`` status code will be returned.**

#### GET ``/users``
This GET request supports pagination, and by default the ``page`` and ``limit`` parameters are set to ``/users?page=1&limit=10``.  
``page`` has to be a ``uint > 1`` and ``limit`` must be a ``uint`` in the interval ``[1,50]``.  
Example request:
```
curl --location --request GET "http://localhost:8080/users"
```

**Status codes and return values**:
- ``200``: OK. An array with struct entries ``id uint, first_name string, last_name string, role string, rating`` is returned.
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
The URL parameter must be a ``uint id`` (> 1) of an _existing_ user.

Example request:
```
curl --location --request GET "http://localhost:8080/users/1"
```

**Status codes and return values**:
- ``200``: OK. Fields ``id uint, first_name string, last_name string, role string, rating int (-1 || 0 || 1)`` of the respective user will be returned.  
Example response: ``{"id": 1, "first_name": "John", "last_name": "Doe", "role": "admin", "rating": 0}``
- ``400``: the ``id`` parameter does not meet the requirements described above.  
Example response: ``{"message": "id must be of type uint"}``
- ``404``: no user associated with the provided ``id`` was found.
- ``500``: something went wrong on the back-end.

#### PATCH
**Requires [Authorization](#231-authorization); Depends on the [role](#user-roles) of the issuer.**  
**Want** JSON: ``{"id": value, "password": "value", "first_name": "value", "last_name": "value", "role": ""}``  
**Input requirements**:  
The effects of this request depend on the provided values. If a value is provided, then the connected property (``first_name``, ``last_name``, ``role``, or ``password``) will be changed to the provided value. For example, if only the (new) role has been provided and all other fields were left empty, then only the role change will be handled.
- ``"id"``: ``uint``
- ``"password"``: ``string`` - must adhere to [requirements](#221-password-requirements) in any case (middleware).
- ``"first_name", "last_name"``: ``string`` - only latin letters, no longer than 16 symbols.
- ``"role"``: ``string`` - must be ``"user" || "moderator" || "admin"``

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
- ``200``: updates were successfully applied. Field ``"message"`` ``string`` will specify the changes made.
Example response: ``{"message": "updated user 1: first_name: Harvey --> Dan"}``
- ``400``: invalid input values, field ``"message"`` ``string`` will specify the details.  
Example response: ``{"message": "all fields cannot be empty"}``
- ``401``: insufficient privileges to perform the update.
- ``404``: user not found.
- ``500``: something went wrong on the back-end.

#### DELETE
**Requires [Authorization](#231-authorization); Depends on the [role](#user-roles) of the issuer.**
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
- ``200``: user with the provided ``id`` has been succesfully deleted.
- ``400``: invalid or missing ``jwt``, ``id`` is invalid, or incorrect request body.
- ``401``: insufficient privileges.
- ``404``: user not found.
- ``500``: something went wrong on the back-end.

#### Voting

All voting is done on the ``users/:id/vote`` Path. Two methods are supported: ``PUT`` and ``DELETE``.  
A ``uint id`` (> 1) of an existing user is expected as the url parameter.  

##### PUT
**Requires [Authorization](#231-authorization);**  
**Want** JSON: ``{"vote": int = -1 || 1}``  

Example request:
```
curl --location --request PUT "http://localhost:8080/users/1/vote"
--header "Authorization: Bearer <your_jwt_token>"
--header 'Content-Type: application/json'
--data '{"vote": 1}'
```

**Status codes and return values**:
- ``202``: Accepted; success.
- ``400``: `jwt`` is missing or invalid, ``id`` is invalid, incorrect request body, or an invalid ``vote`` value was provided.
- ``403``: a user is trying to vote for themself, which is not allowed.  
  Example response: ``{"message": "you cannot withdraw votes for your profile"}``
- ``404``: no user associated with ``id`` was found.
- ``409``: rate limited. 1 minute must pass between subsequent votes from the same user.
- ``500``: something went wrong on the back-end.

##### DELETE
**Requires [Authorization](#231-authorization);** no request body expected.  

Example request:
```
curl --location --request DELETE "http://localhost:8080/users/1/vote"
--header "Authorization: Bearer <your_jwt_token>"
```

**Status codes and return values**:
- ``200``: OK. Vote successfully revoked.
- ``400``: ``jwt`` missing or invalid, or ``id`` is invalid
- ``403``: the user is trying to revoke a vote from their own profile, which is not allowed.  
  Example response: ``{"message": "you cannot withdraw votes for your profile"}``
- ``404``: you have no existing votes for the profile associated with ``id``.
- ``500``: something went wrong on the back-end.
