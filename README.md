# API_questions_and_answers

REST API для работы с вопросами и ответами.
Реализован на Go с использованием GORM и PostgreSQL. Миграции базы через Goose. 

Методы API:
Вопросы (Questions):
GET /questions/ — список всех вопросов
POST /questions/ — создать новый вопрос
GET /questions/{id} — получить вопрос и все ответы на него
DELETE /questions/{id} — удалить вопрос (вместе с ответами)


Ответы (Answers):
POST /questions/{id}/answers/ — добавить ответ к вопросу
GET /answers/{id} — получить конкретный ответ
DELETE /answers/{id} — удалить ответ


Запуск в Docker

В корневой папке выполнить:
docker-compose up --build

После запуска сервер будет доступен по адресу:
http://localhost:8080
