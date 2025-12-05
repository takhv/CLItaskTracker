# Task Tracker CLI
Простой консольный трекер задач на Golang с использованием библиотеки Cobra

## ТЗ
https://roadmap.sh/projects/task-tracker

## Установка
### Требования
* Go 1.16 или выше

### Сборка из исходников
```
# Клонирование репозитория
git clone https://github.com/takhv/CLItaskTracker.git
cd CLItaskTracker

# Сборка проекта
go build

# Для глобальной установки
go install
```

## Использование
```
# Добавление задачи
taskTracker add "your-task"

# Удаление задачи
taskTracker delete *id*

# Информация о командах
taskTracker help

# Список всех задач
taskTracker list

# Пометить задачу как выполненную 
taskTracker mark-done *id*

# Пометить задачу как выполняющуюся
taskTracker mark-in-progress *id*

# Изменить задачу
taskTracker update *id* "new-task"
```
