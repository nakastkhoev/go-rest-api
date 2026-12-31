package taskstore

import "time"


type Task struct {

	Id		int			`json:"id"`
	Text	string		`json:"text"` 
	Tags	[]string	`json:"tags"`
	Due		time.Time	`json:"due"` 
}

func New() *TaskStore // возвр-ет указатель на структуру 

func (ts *TaskStore) CreateTask(text string, tags []string, due time.Time) int 

func (ts *TaskStore) GetTask(id int) (Task, error)

func (ts *TaskStore) DeleteTask(id int) error

func (ts *TaskStore) DeleteAllTasks() error

func (ts *TaskStore) GetAllTasks() []Task

func (ts *TaskStore) GetTasksByTag(tag string) []Task

func (ts *TaskStore) GetTasksByDueDate(year int, month time.Month, day int) []Task


