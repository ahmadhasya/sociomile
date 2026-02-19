# Sociomile

Project Sociomile using goravel golang.

# Requirements

- Go Ver. 1.24 or higher (https://go.dev/doc/install)
- MySQL Ver. 8 or higher (https://www.mysql.com/downloads/)

# Installation

1. Clone this repository project with GIT.

```
git clone git@github.com:ahmadhasya/sociomile.git
```

2. Copy file `.env.example` to the same directory as `.env`.

3. Setup the `.env` file. There's configurations needed. Set database environment based on your mysql database server.

```
APP_URL=http://localhost
APP_HOST=127.0.0.1
APP_PORT=8000

DB_HOST=127.0.0.1
DB_PORT=3306
DB_DATABASE=sociomile
DB_USERNAME=root
DB_PASSWORD=
```

3. Run these commands to generate goravel key and jwt token secret.

```
./artisan key:generate
./artisan jwt:secret
```

4. Seed database to insert data starter like tenants and users and then start goravel service using this command.

```
./artisan db:seed
go run .
```

6. The server should be started on `http://localhost:8000`

# Additional Information

## Authentication

This project use JWT auth for authentication and checked in middleware that stored in `app/http/middleware`.

## Routes

Route that can be accessed by user.

Login route

```
[POST] /api/login
```

Get self information based on Bearer Token passed from headers

```
[GET] /api/self
```

Get self information based on Bearer Token passed from headers

```
[GET] /api/channel/webhook
```

List agents

```
[GET] /api/agents
```

List conversations

```
[GET] /api/conversations
```

Detail conversation

```
[GET] /api/conversations/{conversation_id}
```

Assign conversation to self

```
[PATCH] /api/conversations/{conversation_id}/assign
```

Send message to conversation

```
[POST] /api/conversations/{conversation_id}/messages
```

Escalate conversation to ticket

```
[POST] /api/conversations/{conversation_id}/escalate
```

Set status ticket

```
[PATCH] /api/conversations/{conversation_id}/status
```

List tickets

```
[GET] /api/tickets
```

Detail ticket

```
[GET] /api/tickets/{ticket_id}
```

## Goravel Project Directory

There's important project directory for this goravel project. If you had experience use PHP Laravel project, this could be easy for you.

Routes stored in `routes` folder to lists route that can be accessed and call method inside controller. Controller stored in `app/http/controllers`. To check something like user data before controller called, there's middleware that stored in `app/http/middleware`. Middleware that existed is used to check if user authenticated use the role option like admin or agent. Inside controller, there are logics to instert into database. Database structures are stored in `app/models` for ORM (Object Relational Mapping) and in `database/migrations` to initialize database structure. To insert data starter, there is seeder that stored in `database/seeders`.

## Data Isolation

User, Conversation, and Ticket has TenantsID. So if user logged in and communicate with database, the datas will not be mixed.

