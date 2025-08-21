-- Initial database setup for ShoppingKH
-- This file runs when the PostgreSQL container is first created

-- Create extensions if needed
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Create database if it doesn't exist (this is handled by POSTGRES_DB env var)
-- But we can add any additional setup here

-- Set timezone
SET timezone = 'Asia/Phnom_Penh';

-- Create a sample user for testing (optional)
-- INSERT INTO users (id, first_name, last_name, username, role, phone_number, created_at)
-- VALUES (1, 'Admin', 'User', 'admin', 'admin', '+85512345678', NOW())
-- ON CONFLICT (id) DO NOTHING;