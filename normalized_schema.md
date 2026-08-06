```mermaid
erDiagram
    CUSTOMERS ||--o{ ORDERS : places
    LOCATIONS ||--o{ ORDERS : shipped_to
    ORDERS ||--o{ ORDER_ITEMS : contains
    PRODUCTS ||--o{ ORDER_ITEMS : includes

    CUSTOMERS {
        string customer_id PK
        string customer_name
    }

    LOCATIONS {
        int location_id PK
        string state
        string city
    }

    PRODUCTS {
        int product_id PK
        string product_name
        decimal unit_price
    }

    ORDERS {
        int order_id PK
        date order_date
        string customer_id FK
        int location_id FK
    }

    ORDER_ITEMS {
        int order_id PK, FK
        int product_id PK, FK
        int quantity
    }
```