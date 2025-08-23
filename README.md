# Installation

## Prerequisites

-   [Go](https://go.dev/) (1.20+ recommended)
-   [PostgreSQL](https://www.postgresql.org/) running locally or remotely
-   [just](https://github.com/casey/just) (optional, for easier commands)

## Setup

1.  Create database:

    ```bash
    createdb -h <host> -p <port> -U <user> <database name>
    ```

2.  Create tables:

    ```bash
    psql -h <host> -p <port> -U <user> -d <database name> -f ./src/db/\_schema.sql
    ```

3.  Ensure Kafka is running and create topic:

    ```bash
    kafka-topics.sh --create --topic <topic> --bootstrap-server <broker>:<port>
    ```

4.  (Optionally) Run the faker  
    Uncomment `main` in `faker.go`, build and run it to produce test orders into Kafka, then comment it again before building the main service.

5.  Configure environment variables  
    Rename `.env.example` to `.env` and fill in values:

    ```
    # Service
    CACHE_SIZE=
    ```

    ```
    # Postgres

    DB_HOST=
    DB_PORT=
    DB_USER=
    DB_PASSWORD=
    DB_NAME=
    ```

    ```
    # Kafka

    KAFKA_TOPIC=
    KAFKA_BROKER=
    KAFKA_GROUP_ID=
    ```

    ```
    # Site

    SITE_ADDR=
    ```

6.  Build and run:

    ```bash
    go build .
    ./main
    ```

    Or, if you have `just` installed:

    ```bash
    just run
    ```
