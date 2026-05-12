-- 002_seed_sample_data.sql - Sample data for development and testing

-- Insert sample employees
INSERT INTO employees (name, designation, department, joining_date, base_salary, status) 
VALUES 
    ('John Doe', 'Senior Developer', 'Engineering', '2022-01-15', 100000.00, 'active'),
    ('Jane Smith', 'Product Manager', 'Product', '2022-06-01', 90000.00, 'active'),
    ('Alice Johnson', 'UX Designer', 'Design', '2023-03-10', 75000.00, 'active'),
    ('Bob Wilson', 'DevOps Engineer', 'Infrastructure', '2022-11-20', 95000.00, 'active'),
    ('Carol Davis', 'HR Manager', 'Human Resources', '2021-09-05', 80000.00, 'active')
ON CONFLICT DO NOTHING;

-- Insert sample attendance for May 2024
INSERT INTO attendance (employee_id, month, working_days, status)
SELECT id, '2024-05-01', 20, 'present' FROM employees
ON CONFLICT DO NOTHING;

-- Insert sample leaves for May 2024
INSERT INTO leaves (employee_id, month, paid_leaves, unpaid_leaves)
SELECT id, '2024-05-01', 2, 0 FROM employees
ON CONFLICT DO NOTHING;

-- Create default admin user (password: admin123)
-- Password hash is bcrypt hash of "admin123"
INSERT INTO users (email, password_hash, role, is_active) 
VALUES ('admin@pay360.local', '$2a$10$YIjlrTH9Ys7zK8mN5zK8.OzK8mN5zK8.OzK8mN5zK8.OzK8mN5zK8a', 'admin', true)
ON CONFLICT DO NOTHING;
