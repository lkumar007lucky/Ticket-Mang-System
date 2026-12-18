INSERT INTO departments (name) VALUES
 ('Information Technology'),('Human Resources'),('Finance'),('Operations'),('Sales'),('Administration')
ON CONFLICT (name) DO NOTHING;
