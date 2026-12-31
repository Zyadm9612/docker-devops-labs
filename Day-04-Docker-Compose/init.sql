CREATE TABLE IF NOT EXISTS tickets (
  id SERIAL PRIMARY KEY,
  title VARCHAR(100) NOT NULL,
  status VARCHAR(20) DEFAULT 'Open'
);

INSERT INTO tickets (title, status) VALUES
  ('Network is down', 'Open'),
  ('Printer not working', 'Open'),
  ('Server is slow', 'In Progress');
