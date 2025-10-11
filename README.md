# Point of Sale - GraphQL

Ini adalah backend untuk aplikasi Point of Sale (POS) yang dibangun menggunakan Go, GraphQL, dan PostgreSQL.

## Tentang Proyek

Proyek ini bertujuan untuk menyediakan API yang kuat dan efisien untuk sistem POS modern. Ini mencakup fungsionalitas inti seperti manajemen pengguna, otentikasi, manajemen produk, pemrosesan pesanan, dan transaksi. Penggunaan GraphQL memungkinkan klien untuk meminta data yang mereka butuhkan secara tepat, mengurangi lalu lintas jaringan dan meningkatkan kinerja.

## Fitur

- **Autentikasi & Otorisasi:** Manajemen pengguna dengan peran (misalnya, admin, pedagang, kasir) menggunakan JWT.
- **Manajemen Merchant:** Memungkinkan pemilik bisnis untuk mengelola toko mereka.
- **Manajemen Kasir:** Memungkinkan pedjagang untuk mengelola kasir mereka.
- **Manajemen Inventaris:** Mengelola kategori dan produk, termasuk detail seperti harga, stok, dan gambar.
- **Pemrosesan Pesanan:** Membuat dan mengelola pesanan dengan beberapa item.
- **Manajemen Transaksi:** Mencatat transaksi untuk setiap pesanan.

## Cara Penggunaan

Berikut adalah langkah-langkah untuk menjalankan proyek ini secara lokal.

1.  **Kloning Repositori**

    ```sh
    git clone https://github.com/MamangRust/pointofsale-graphql.git
    cd pointofsale-graphql
    ```

2.  **Instalasi Dependensi**

    ```sh
    go mod tidy
    ```

3.  **Konfigurasi Lingkungan**
    Buat file `.env` di root proyek dan salin konten dari `.env.example` (jika ada) atau gunakan variabel di bawah ini. Sesuaikan nilai-nilainya agar sesuai dengan pengaturan lokal Anda, terutama untuk koneksi database.

    ```env
    DB_DRIVER=postgres
    DB_HOST=localhost
    DB_PORT=5432
    DB_USERNAME=postgres
    DB_PASSWORD=password
    DB_NAME=point_of_sale_example
    SECRET_KEY=your_super_secret_key
    ```

4.  **Migrasi Database**
    Jalankan perintah ini untuk menyiapkan skema database Anda. Pastikan Docker atau instance PostgreSQL lokal Anda berjalan.

    ```sh
    make migrate
    ```

5.  **Jalankan Server**
    Gunakan perintah ini untuk memulai server GraphQL.
    ```sh
    make run-server
    ```
    Server akan berjalan di `http://localhost:8080` (atau port yang dikonfigurasi).

## Arsitektur

Arsitektur proyek mengikuti pendekatan berlapis untuk memisahkan berbagai kepentingan, membuatnya modular dan dapat dipelihara.

```mermaid
graph TD
    A[Klien GraphQL] --> B{Server GraphQL};
    B --> C[Resolver];
    C --> D[Layanan];
    D --> E[Repositori];
    E --> F[(Database)];

    subgraph "Lapisan Grafik"
        B
        C
    end

    subgraph "Lapisan Logika Bisnis"
        D
    end

    subgraph "Lapisan Akses Data"
        E
    end

    style F fill:#f9f,stroke:#333,stroke-width:2px
```

- **Server GraphQL:** Menerima permintaan GraphQL dan mengirimkannya ke resolver yang sesuai.
- **Resolver:** Mengurai kueri/mutasi GraphQL dan memanggil fungsi layanan yang relevan.
- **Layanan:** Berisi logika bisnis inti aplikasi.
- **Repositori:** Bertanggung jawab untuk berinteraksi dengan database, mengabstraksi kueri SQL.
- **Database:** Penyimpanan data persisten (PostgreSQL).

## Diagram ERD

Diagram Hubungan Entitas (ERD) di bawah ini mengilustrasikan skema database.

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
