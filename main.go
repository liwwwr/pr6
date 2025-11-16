package main

import (
	"fmt"
	"strings"
)

type Student struct {
	FIO    string
	Grades []int
}

func (s *Student) CalculateAverage() float64 {
	if len(s.Grades) == 0 {
		return 0.0
	}
	sum := 0
	for _, grade := range s.Grades {
		sum += grade
	}
	return float64(sum) / float64(len(s.Grades))
}

func (s *Student) DisplayInfo() {
	average := s.CalculateAverage()
	fmt.Printf("ФИО: %s | Оценки: %v | Средний балл: %.2f\n",
		s.FIO, s.Grades, average)
}

func (s *Student) HasLowAverage(threshold float64) bool {
	return s.CalculateAverage() < threshold
}

type Journal struct {
	students map[string]*Student
}

func NewJournal() *Journal {
	return &Journal{
		students: make(map[string]*Student),
	}
}

func (j *Journal) AddStudent() {
	var fioParts []string

	fmt.Println("Введите ФИО студента построчно (фамилия, имя, отчество): ")
	for i := 0; i < 3; i++ {
		var name string
		fmt.Scan(&name)
		fioParts = append(fioParts, name)
	}

	fio := strings.Join(fioParts, " ")

	if _, exists := j.students[fio]; exists {
		fmt.Println("Студент с таким ФИО уже существует.")
		return
	}

	fmt.Print("Сколько оценок у студента? ")
	var count int
	fmt.Scan(&count)

	if count <= 0 {
		fmt.Println("Количество оценок должно быть больше 0.")
		return
	}

	var grades []int
	fmt.Print("Введите оценки (целые числа от 1 до 5): ")
	for i := 0; i < count; i++ {
		var grade int
		fmt.Scan(&grade)
		if grade < 1 || grade > 5 {
			fmt.Println("Оценка должна быть от 1 до 5. Попробуйте снова.")
			i--
			continue
		}
		grades = append(grades, grade)
	}

	j.students[fio] = &Student{
		FIO:    fio,
		Grades: grades,
	}
	fmt.Printf("Студент %s добавлен.\n", fio)
}

func (j *Journal) DisplayAllStudents() {
	if len(j.students) == 0 {
		fmt.Println("Журнал пуст.")
		return
	}

	fmt.Println("\nСписок всех студентов:")
	for _, student := range j.students {
		student.DisplayInfo()
	}
}

func (j *Journal) DisplayStudentsWithLowAverage(threshold float64) {
	fmt.Printf("\nСтуденты со средним баллом ниже %.1f:\n", threshold)
	found := false
	for _, student := range j.students {
		if student.HasLowAverage(threshold) {
			student.DisplayInfo()
			found = true
		}
	}
	if !found {
		fmt.Println("Таких студентов нет.")
	}
}

func main() {
	journal := NewJournal()

	for {
		fmt.Println("\n--- Журнал группы ---")
		fmt.Println("1. Добавить студента")
		fmt.Println("2. Показать всех студентов")
		fmt.Println("3. Показать студентов со средним баллом ниже 4.0")
		fmt.Println("4. Выйти")
		fmt.Print("Выберите действие (1-4): ")

		var choice int
		fmt.Scan(&choice)

		switch choice {
		case 1:
			journal.AddStudent()
		case 2:
			journal.DisplayAllStudents()
		case 3:
			journal.DisplayStudentsWithLowAverage(4.0)
		case 4:
			fmt.Println("Выход.")
			return
		default:
			fmt.Println("Неверный выбор. Попробуйте снова.")
		}
	}
}
