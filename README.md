# test-flash-sale

This repository follows **Uwais** project structure version `v4`. For more information, visit [GitHub](https://github.com/dalikewara/uwais) or the [Docs](https://dalikewara.com/docs/uwais).

## Getting Started

### Prerequisites

Since this is a docker-based application, the only thing you need is Docker itself. Make sure you have this stuff installed:

- Docker (you can use Docker-Desktop)
- Docker Compose

### How To Run

Once you have the prerequisites above, clone this repo. Then, `cd` to the root folder and run this command:

```bash
docker compose -f docker-compose.yml --project-directory . up -d --force-recreate --build
```

Or, if you are using a unix-like system & have `make` installed, simply run:

```bash
make docker-up
```

This will automatically:

- Start PostgreSQL
- Start the application
- Connect the application to the database
- Create database tables

The API will be available at:

```text
http://localhost:8080
```

## How To Test

To test this application, you can use `curl`, Postman, or any HTTP client. Here is the API specification:

### Get Coupon Details

- Endpoint: `GET /api/coupons/:coupon_name`
- Response `200`:

```json
{
  "status": true,
  "message": "Success",
  "data": {
    "name": "PROMO_SUPER",
    "amount": 100,
    "remaining_amount": 0,
    "claimed_by": [
      "user_12345"
    ]
  }
}
```

> `400` if data not found

- curl:

```bash
curl --request GET --url http://localhost:8080/api/coupons/PROMO_SUPER
```

### Create Coupons

- Endpoint: `POST /api/coupons`
- Request payload:

```json
{
  "name": "PROMO_SUPER",
  "amount": 100
}
```

- Response `201`:

```json
{
  "status": true,
  "message": "Success",
  "data": null
}
```

> `409` on conflict (coupon already exists)

- curl:

```bash
curl --request POST \
  --url http://localhost:8080/api/coupons \
  --header 'content-type: application/json' \
  --data '{
  "name": "PROMO_SUPER",
  "amount": 100
}'
```

### Claim Coupons

- Endpoint: `POST /api/coupons/claim`
- Request payload: `JSON`

```json
{
  "user_id": "user_12345",
  "coupon_name": "PROMO_SUPER"
}
```

- Response `200`:

```json
{
  "status": true,
  "message": "Success",
  "data": null
}
```

> `400` if no stock or data not found, `409` on conflict (coupon already claimed)

- curl:

```bash
curl --request POST \
  --url http://localhost:8080/api/coupons/claim \
  --header 'content-type: application/json' \
  --data '{
  "user_id": "user_12345",
  "coupon_name": "PROMO_SUPER"
}'
```

## Database Design

The system uses two separate tables:

### `coupons`

This table stores the coupon master data. Here is the specification:

- columns:
  - id: `int` | `PRIMARY KEY` | `NOT NULL`.
  - name: `string` | `UNIQUE` | `NOT NULL`. Name is `UNIQUE` to prevent duplicate coupon names.
  - amount: `int` | `NOT NULL`. To store the total coupon stock.
  - remaining_amount: `int` | `NOT NULL`. To store the remaining stock. Why not just use the amount column? Because usually we need to keep the initial stock value for reporting or information.
  - created_at & updated_at: `TIMESTAMP` | `NOT NULL`. Standard dates for audit trail.

### `coupon_claims`

This table stores the coupon claim history. Here is the specification:

- columns:
  - id: `int` | `PRIMARY KEY` | `NOT NULL`.
  - user_id: `string` | `NOT NULL`. The user ID that claimed the coupon.
  - coupon_name: `string` | `NOT NULL`. The coupon name that was claimed.
  - created_at & updated_at: `TIMESTAMP` | `NOT NULL`. Standard dates for audit trail.
- unique combination/constraint:
  - `UNIQUE (user_id, coupon_name)`: This is to handle these scenarios:
    - A user can only claim a specific coupon once.
    - Race conditions (handled at the database level for safety).

## Concurrency & Locking Strategy

To safely handle flash sale scenarios (e.g., 50 concurrent requests for 5 coupons), the claim process uses:

- Database Transactions
- Row-level locking (`SELECT ... FOR UPDATE`)
- Atomic stock decrement

### Claim Flow (Atomic)

- Start transaction
- Lock coupon row using `SELECT ... FOR UPDATE`
- Check remaining stock
- Insert claim record (unique constraint enforced)
- Decrement coupon stock
- Commit transaction

This ensures:

- No overselling
- No duplicate claims
- Strict data consistency under high concurrency

### Go Concurrency

I didn't implement concurrency at the language level (goroutines, sync.WaitGroup, in-memory mutex, etc.) because I think it's better to handle race conditions at the database level. Managing locks in-memory is hard and doesn't guarantee data consistency. Also, I think it would be overengineering for this test scenario.

## Project Structure Explanation

### 📄 main.go

In this file, you initialize dependencies, injections, and anything required to start and run your application. This is the
starting or entry point of your application.

### 📁 domain

The Domain represents your primary business model or entity. Define your main object models or properties for your business here,
including database models, DTOs (Data Transfer Objects), etc. Keep this package as straightforward as possible. Avoid including any code that is
not directly related to the model itself.

### 📁 common

In this place, you can implement various functions to assist you in performing common tasks—consider them as helpers. Common functions
can be directly called from anywhere.

### 📁 features

A Feature encapsulates your main business feature, logic, or service. Here, you include everything necessary to ensure the proper functioning of the feature.
Please prioritize Feature-Driven Design, ensuring that features should be easily adapted and seamlessly integrated and imported into different projects.

A standard Feature may comprise the following parts: `repository`, `use case`, and `service`. But, these are OPTIONAL, so feel free to adopt your
own style as long as it aligns with the core concept.

> `repository`
>
> Handles communication with external data resources like databases, cloud services, or external services. Keep your repositories as simple as possible,
> avoid adding excessive logic. If necessary, separate operations into smaller methods. Changes outside the `repository` SHOULD NOT affect the repository itself (except
> changes for business domain/model/entity). For config variables, database frameworks, or external clients, pass or inject them as dependencies.

> `use case`
>
> Contains the main feature logic. Changes outside the `use case` SHOULD NOT affect the use case itself (except changes for business domain/model/entity and repository).
> For config variables, external clients, or repositories, pass or inject them as dependencies.

> `service`
>
> Hosts feature handlers like HTTP handlers, gRPC handlers, cron jobs, or anything serving between the client and your feature or application.
> Changes outside the `service` SHOULD NOT affect the service itself (except changes for business domain/model/entity, repository and use case).
> For config variables, external clients, or use cases, pass or inject them as dependencies.

#### Feature Dependencies (OPTIONAL)

If your feature relies on other modules or external packages, you must define them to ensure a smooth import process. Failure to do so may result in missing package errors. To handle this, place a `dependency.json` file inside your feature directory. You can link dependencies from the `domain`, `common`, and `features` directories. Note: Dependencies from other directories are not supported. You can also use the `externals` field to list third-party libraries that should be installed automatically. Example:

```json
{
  "domains": [
    "user.go",
    "product.go"
  ],
  "features": [
    "user",
    "product"
  ],
  "commons": [
    "validator.go",
    "formatter.go"
  ],
  "externals": [
    "put the external package you want to add or install here (can be a name or a url, depend on the language or package manager)"
  ]
}
```

## Make It Your Own

Feel free to create your own style to suit your requirements, as long as you still follow the main architecture concept.
For example, in the project root, you can create folders such as `migration` to store your database migrations, `tmp` for
temporary files, or even `infra` to house infrastructure configurations or scripts to facilitate the deployment of your project on a server or VM.

## Seamless Integration

By using this project structure, you can easily import or move your business logic to another project. There are also commands available to help with this; simply run the `uwais` command.
