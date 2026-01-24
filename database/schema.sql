CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- 1. ENUMs
CREATE TYPE user_role AS ENUM ('customer', 'admin');
CREATE TYPE order_status AS ENUM ('pending', 'paid', 'shipped', 'completed', 'cancelled');
CREATE TYPE media_type AS ENUM ('image', 'video');
CREATE TYPE payment_status AS ENUM ('unpaid', 'pending', 'paid', 'failed', 'refunded');
CREATE TYPE payment_provider AS ENUM ('bank_transfer', 'credit_card', 'gopay', 'ovo', 'virtual_account');

-- 2. USERS
CREATE TABLE users (
                       id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
                       firebase_uid VARCHAR(128) UNIQUE NOT NULL,
                       email VARCHAR(255) UNIQUE NOT NULL,
                       name VARCHAR(100),
                       phone VARCHAR(20),
                       avatar_url TEXT,
                       role user_role DEFAULT 'customer',
                       created_at TIMESTAMPTZ DEFAULT NOW(),
                       updated_at TIMESTAMPTZ DEFAULT NOW(),
                       deleted_at TIMESTAMPTZ
);
CREATE INDEX idx_users_firebase_uid ON users(firebase_uid);

-- 3. PRODUCTS
CREATE TABLE products (
                          id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
                          slug VARCHAR(255) UNIQUE NOT NULL,
                          name VARCHAR(255) NOT NULL,
                          description TEXT,
                          price DECIMAL(15, 2) NOT NULL DEFAULT 0.00,
                          stock_quantity INT NOT NULL DEFAULT 0,
                          created_at TIMESTAMPTZ DEFAULT NOW(),
                          updated_at TIMESTAMPTZ DEFAULT NOW(),
                          deleted_at TIMESTAMPTZ
);
CREATE INDEX idx_products_slug ON products(slug);

-- 4. CATEGORIES
CREATE TABLE categories (
                            id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
                            parent_id UUID REFERENCES categories(id) ON DELETE SET NULL,
                            name VARCHAR(100) NOT NULL,
                            slug VARCHAR(150) UNIQUE NOT NULL,
                            icon_url TEXT,
                            created_at TIMESTAMPTZ DEFAULT NOW(),
                            updated_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_categories_parent ON categories(parent_id);

-- 5. PRODUCT CATEGORIES (PIVOT)
CREATE TABLE product_categories (
                                    product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
                                    category_id UUID NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
                                    assigned_at TIMESTAMPTZ DEFAULT NOW(),
                                    PRIMARY KEY (product_id, category_id)
);

-- 6. PRODUCT MEDIA
CREATE TABLE product_media (
                               id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
                               product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
                               url TEXT NOT NULL,
                               type media_type DEFAULT 'image',
                               is_primary BOOLEAN DEFAULT FALSE,
                               created_at TIMESTAMPTZ DEFAULT NOW()
);

-- 7. CART ITEMS
CREATE TABLE cart_items (
                            id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
                            user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                            product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
                            quantity INT NOT NULL DEFAULT 1 CHECK (quantity > 0),
                            created_at TIMESTAMPTZ DEFAULT NOW(),
                            updated_at TIMESTAMPTZ DEFAULT NOW(),
                            UNIQUE (user_id, product_id)
);

-- 8. ORDERS
CREATE TABLE orders (
                        id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
                        user_id UUID NOT NULL REFERENCES users(id),
                        status order_status DEFAULT 'pending',
                        total_amount DECIMAL(15, 2) NOT NULL,
                        shipping_address TEXT,
                        created_at TIMESTAMPTZ DEFAULT NOW(),
                        updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- 9. ORDER ITEMS
CREATE TABLE order_items (
                             id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
                             order_id UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
                             product_id UUID NOT NULL REFERENCES products(id),
                             quantity INT NOT NULL CHECK (quantity > 0),
                             price_at_purchase DECIMAL(15, 2) NOT NULL,
                             created_at TIMESTAMPTZ DEFAULT NOW()
);

-- 10. PAYMENTS
CREATE TABLE payments (
                          id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
                          order_id UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
                          amount DECIMAL(15, 2) NOT NULL,
                          provider payment_provider NOT NULL,
                          status payment_status DEFAULT 'pending',
                          payment_gateway_id VARCHAR(255),
                          gateway_response JSONB,
                          paid_at TIMESTAMPTZ,
                          created_at TIMESTAMPTZ DEFAULT NOW(),
                          updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- 11. ORDER HISTORIES
CREATE TABLE order_histories (
                                 id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
                                 order_id UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
                                 status order_status NOT NULL,
                                 notes TEXT,
                                 created_by UUID REFERENCES users(id),
                                 created_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_order_histories_order ON order_histories(order_id);