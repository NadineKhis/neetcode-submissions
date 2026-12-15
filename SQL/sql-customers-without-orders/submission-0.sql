-- Write your query below

SELECT name FROM customers
FULL JOIN orders ON orders.customer_id = customers.id
WHERE orders.customer_id is NULL