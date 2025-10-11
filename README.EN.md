# Point of Sale - GraphQL

This is the backend for a Point of Sale (POS) application built using Go, GraphQL, and PostgreSQL.

## About The Project

This project aims to provide a robust and efficient API for a modern POS system. It covers core functionalities like user management, authentication, product management, order processing, and transactions. The use of GraphQL allows clients to request exactly the data they need, reducing network traffic and improving performance.

## Features

- **Authentication & Authorization:** User management with roles (e.g., admin, merchant, cashier) using JWT.
- **Merchant Management:** Allows business owners to manage their stores.
- **Cashier Management:** Enables merchants to manage their cashiers.
- **Inventory Management:** Manages categories and products, including details like price, stock, and images.
- **Order Processing:** Creates and manages orders with multiple items.
- **Transaction Management:** Records transactions for each order.

## Getting Started

Here are the steps to get the project running locally.

1.  **Clone the Repository**

    ```sh
    git clone https://github.com/MamangRust/pointofsale-graphql.git
    cd pointofsale-graphql
    ```

2.  **Install Dependencies**

    ```sh
    go mod tidy
    ```

3.  **Environment Configuration**
    Create a `.env` file in the project root and copy the contents from `.env.example` (if it exists) or use the variables below. Adjust the values to match your local setup, especially for the database connection.

    ```env
    DB_DRIVER=postgres
    DB_HOST=localhost
    DB_PORT=5432
    DB_USERNAME=postgres
    DB_PASSWORD=password
    DB_NAME=point_of_sale_example
    SECRET_KEY=your_super_secret_key
    ```

4.  **Database Migration**
    Run this command to set up your database schema. Make sure your Docker or local PostgreSQL instance is running.

    ```sh
    make migrate
    ```

5.  **Run the Server**
    Use this command to start the GraphQL server.
    ```sh
    make run-server
    ```
    The server will be running at `http://localhost:8080` (or the configured port).

## Architecture

The project architecture follows a layered approach to separate concerns, making it modular and maintainable.

```mermaid
graph TD
    A[GraphQL Client] --> B{GraphQL Server};
    B --> C[Resolvers];
    C --> D[Services];
    D --> E[Repositories];
    E --> F[(Database)];

    subgraph "Graph Layer"
        B
        C
    end

    subgraph "Business Logic Layer"
        D
    end

    subgraph "Data Access Layer"
        E
    end

    style F fill:#f9f,stroke:#333,stroke-width:2px
```

- **GraphQL Server:** Receives GraphQL requests and dispatches them to the appropriate resolvers.
- **Resolvers:** Parse GraphQL queries/mutations and call the relevant service functions.
- **Services:** Contain the core business logic of the application.
- **Repositories:** Are responsible for interacting with the database, abstracting away the SQL queries.
- **Database:** The persistent data store (PostgreSQL).

## ERD Diagram

The Entity-Relationship Diagram (ERD) below illustrates the database schema.

```mermaid
erDiagram
    USERS {
        INT user_id PK
        VARCHAR firstname
        VARCHAR lastname
        VARCHAR email
        VARCHAR password
    }

    ROLES {
        INT role_id PK
        VARCHAR role_name
    }

    USER_ROLES {
        INT user_role_id PK
        INT user_id FK
        INT role_id FK
    }

    REFRESH_TOKENS {
        INT refresh_token_id PK
        INT user_id FK
        VARCHAR token
    }

    MERCHANTS {
        INT merchant_id PK
        INT user_id FK
        VARCHAR name
        TEXT address
    }

    CASHIERS {
        INT cashier_id PK
        INT merchant_id FK
        INT user_id FK
        VARCHAR name
    }

    CATEGORIES {
        INT category_id PK
        VARCHAR name
        VARCHAR slug_category
    }

    PRODUCTS {
        INT product_id PK
        INT merchant_id FK
        INT category_id FK
        VARCHAR name
        INT price
        INT count_in_stock
    }

    ORDERS {
        INT order_id PK
        INT merchant_id FK
        INT cashier_id FK
        BIGINT total_price
    }

    ORDER_ITEMS {
        INT order_item_id PK
        INT order_id FK
        INT product_id FK
        INT quantity
        INT price
    }

    TRANSACTIONS {
        INT transaction_id PK
        INT order_id FK
        INT merchant_id FK
        VARCHAR payment_method
        INT amount
    }

    USERS ||--o{ USER_ROLES : "has"
    ROLES ||--o{ USER_ROLES : "has"
    USERS ||--o{ REFRESH_TOKENS : "has"
    USERS ||--|| MERCHANTS : "owns"
    MERCHANTS ||--o{ CASHIERS : "employs"
    USERS ||--o{ CASHIERS : "is"
    MERCHANTS ||--o{ PRODUCTS : "sells"
    CATEGORIES ||--o{ PRODUCTS : "contains"
    MERCHANTS ||--o{ ORDERS : "generates"
    CASHIERS ||--o{ ORDERS : "creates"
    ORDERS ||--o{ ORDER_ITEMS : "includes"
    PRODUCTS ||--o{ ORDER_ITEMS : "appears in"
    ORDERS ||--|| TRANSACTIONS : "results in"
    MERCHANTS ||--o{ TRANSACTIONS : "processes"
```
