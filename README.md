# Topic 3

So far, this is an API which allows creation and deletion of an account for everyone.  
**An account is linked to an email address, which has to be stated during the registration. Every other interaction requiring authorization expects an email linked to the user.**  
It has no further features yet, except that an account has a first name and last name.  
See _Documentation_ to learn how to use it and make sure you have got everything required for proper functionality in _Prerequisites_.

## 1. Prerequisites

- Docker Desktop to make it work
- Postman to easily interact with it

## 2. Documentation

### 2.1 Preface
A user can control the application by interacting with the environment file. 
It is located in ``/3.1/configs``.  
Fields are self-explanatory, but it is worth noting that ``POSTGRES_HOST`` and ``POSTGRES_DBNAME`` must be specified, otherwise the application will not proceed further than initialisation stage.  
For every other field, the default values (if not specified otherwise) are:
- ``POSTGRES_PORT: 5432`` - also default for postgres
- ``POSTGRES_USER: postgres`` - also default for postgres
- ``POSTGRES_PASSWORD: password`` _(because there must be non-nil password)_*
- ``POSTGRES_SSLMODE: disabled``
- ``POSTGRES_TIMEZONE: UTC`` - also default for postgres

*_If trust mode was used, like in dev stages, there could be no password and no username at all_

#### 2.1.1 Password requirements

``"password"``: must be at least 8 symbols long, no longer than 32. Must contain:
- At least one lowercase latin letter
- At least one uppercase latin letter
- At least one digit
- At least one special character (``!#$%&()*./:;?@_-``)
- No characters outside the categories above.

#### 2.1.2 Authorization
This API requires Basic Auth for some methods. Username is user's email address.
**Status codes**:
- ``401``: incorrect password
- ``404``: user not found
- ``500``: something went wrong on the back-end.

_Both 500 and every other further status code might be a status code sent not by the authorization handler,
but by the actual handler for user's request_.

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
curl --location --request POST 'localhost:8080/users'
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
curl --location --request GET 'localhost:8080/users'
```

**Status codes and return values**:
- ``200``: OK. An array with struct entries ``id uint, first_name string, last_name string`` will be outputted to the user.
Example response:
```
{
  [  
     {
      "id": 1, "first_name": "John", "last_name": "Doe"
     },
     { 
       "id": 2, "first_name": "Jane", "last_name": "Smith"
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
curl --location --request GET 'localhost:8080/users/1'
```

**Status codes and return values**:
- ``200``: OK. Fields ``id uint, first_name string, last_name string`` of the respective user will be returned.  
Example response: ``{"id": 1, "first_name": "John", "last_name": "Doe"}``
- ``400``: if ``id`` parameter does not meet the requirements described above.  
Example response: ``{"message": "id must be of type uint"}``
- ``404``: no user associated with ``id`` was found.
- ``500``: something went wrong on the back-end.

#### PATCH
**Requires [Basic Auth](#212-authorization)**  
**Want** JSON: ``{"password": "value", "first_name": "value", "last_name": "value"}``  
**Input requirements**:  
Every value should not be left empty only if the user is willing to change that value. This request will return an error if every value is left empty.
- ``"password"``: ``string`` **[Requirements](#211-password-requirements)**
- ``"first_name", "last_name"``: ``string`` only latin letters, no longer than 16 symbols

Example request:
```
curl --location --request PATCH 'localhost:8080/users' 
--header 'Content-Type: application/json' 
--header 'Authorization: Basic dXNlckBleGFtcGxlLmNvbTpQYTU1d29yZCE=' 
--data '{
"first_name": "",
"last_name": "Oswald",
"password": "NewPa55!"
}'
```

**Status codes and return values**:
- ``200``: updates were successfully applied. field ``"message"`` ``string`` will specify the changes made
Example response: ``{"message": "updated user 1: first_name: Harvey --> Dan"}``
- ``400``: invalid input values, field ``"message"`` ``string`` will specify the details.  
Example response: ``{"message": "all fields cannot be empty"}``
- ``500``: something went wrong on the back-end.

#### DELETE
**Requires [Basic Auth](#212-authorization)**    
No input is expected. User related to the email used for authorization will be deleted.

Example request:
```
curl --location --request DELETE 'localhost:8080/users'
--header 'Authorization: Basic dXNlckBleGFtcGxlLmNvbTpQYTU1d29yZCE=' 
```

**Status codes and return values**:
- ``200``: user was deleted
- ``500``: something went wrong on the back-end.
