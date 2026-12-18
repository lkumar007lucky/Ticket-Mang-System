DELETE FROM departments WHERE name IN
 ('Information Technology','Human Resources','Finance','Operations','Sales','Administration')
 AND id NOT IN (SELECT department_id FROM users WHERE department_id IS NOT NULL);
