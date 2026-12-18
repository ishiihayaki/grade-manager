package main

import (
	"bufio"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Student struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Points int    `json:"points"`
}

type StudentManager struct {
	Students map[int]Student
}

func NewStudentManager() *StudentManager {
	students := StudentManager{
		Students: make(map[int]Student),
	}
	return &students
}

func (m *StudentManager) AddStudent(s Student) error {
	if s.ID <= 0 {
		return fmt.Errorf("IDは正の整数にしてください")
	}
	if _, ok := m.Students[s.ID]; ok {
		return fmt.Errorf("既に登録されています")
	}
	if strings.TrimSpace(s.Name) == "" {
		return fmt.Errorf("名前を入力してください")
	}
	if s.Points < 0 || s.Points > 100 {
		return fmt.Errorf("点数は0~100点で入力してください")
	}
	m.Students[s.ID] = s
	return nil
}

func (m *StudentManager) FindStudent(id int) (Student, error) {
	if inf, ok := m.Students[id]; ok {
		return inf, nil
	} else {
		return Student{}, fmt.Errorf("該当する生徒が見つかりません")
	}
}

func (m *StudentManager) ListStudents() []Student {
	x := make([]Student, 0, len(m.Students))
	for _, v := range m.Students {
		x = append(x, v)
	}
	slices.SortFunc(x, func(a, b Student) int {
		return cmp.Compare(a.ID, b.ID)
	})
	return x
}

func (m *StudentManager) UpdateScore(id int, points int) error {
	if _, ok := m.Students[id]; !ok {
		return fmt.Errorf("該当する生徒が見つかりません")
	}
	if points < 0 || points > 100 {
		return fmt.Errorf("点数は0~100点で入力してください")
	}
	student_data := m.Students[id]
	student_data.Points = points
	m.Students[id] = student_data
	return nil
}

func (m *StudentManager) Statistics() (float64, int, int, error) {
	if len(m.Students) == 0 {
		return 0, 0, 0, fmt.Errorf("登録されている生徒はいません")
	}
	max := 0
	min := 100
	total := 0
	for _, s := range m.Students {
		total += s.Points
		if max < s.Points {
			max = s.Points
		}
		if min > s.Points {
			min = s.Points
		}
	}
	average := float64(total) / float64(len(m.Students))
	return average, max, min, nil
}

func readString(scanner *bufio.Scanner, prompt string) (string, error) {
	fmt.Printf("%s\n", prompt)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return "", err
		}
		return "", io.EOF
	}
	return scanner.Text(), nil
}

func readInt(scanner *bufio.Scanner, prompt string) (int, error) {
	str, err := readString(scanner, prompt)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(str))
}

func (m *StudentManager) Save(filename string) error {
	data, err := json.MarshalIndent(m.Students, "", "    ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func (m *StudentManager) Load(filename string) error {
	data, err := os.ReadFile(filename)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	var students map[int]Student
	err = json.Unmarshal(data, &students)
	if err != nil {
		return err
	}
	if students == nil {
		students = make(map[int]Student)
	}
	m.Students = students
	return nil
}

func main() {
	const filename = "students.json"
	manager := NewStudentManager()
	scanner := bufio.NewScanner(os.Stdin)
	load_err := manager.Load(filename)
	if load_err != nil {
		fmt.Println("データを読み込めませんでした", load_err)
		return
	}
	for {
		fmt.Println("学生成績管理")
		fmt.Println(
			"1. 学生登録",
			"2. 学生一覧",
			"3. 学生検索",
			"4. 成績変更",
			"5. 成績集計",
			"0. 終了",
		)
		n, err := readInt(scanner, "番号を入力してください:")
		if err == io.EOF {
			return
		}
		if scanner.Err() != nil {
			fmt.Println("読み取りエラー:", scanner.Err())
			return
		}
		if n < 0 || n > 5 || err != nil {
			fmt.Println("0~5の整数を入力してください")
			continue
		}
		switch n {
		case 0:
			return
		case 1:
			for {
				id, err1 := readInt(scanner, "登録する生徒のIDを入力してください")
				if scanner.Err() != nil {
					fmt.Println("読み取りエラー:", scanner.Err())
					return
				}
				if err1 == io.EOF {
					return
				}
				if err1 != nil {
					fmt.Println("整数を入力してください")
					continue
				}
				name, err2 := readString(scanner, "登録する生徒の名前を入力してください")
				if scanner.Err() != nil {
					fmt.Println("読み取りエラー:", scanner.Err())
					return
				}
				if err2 == io.EOF {
					return
				}
				points, err3 := readInt(scanner, "登録する生徒の点数を入力してください")
				if scanner.Err() != nil {
					fmt.Println("読み取りエラー:", scanner.Err())
					return
				}
				if err3 == io.EOF {
					return
				}
				if err3 != nil {
					fmt.Println("整数を入力してください")
					continue
				}
				student := Student{
					id,
					name,
					points,
				}
				err4 := manager.AddStudent(student)
				if err4 != nil {
					fmt.Println(err4)
					continue
				}
				break
			}
			err5 := manager.Save(filename)
			if err5 != nil {
				fmt.Println("データを保存できませんでした", err5)
				fmt.Println("変更内容はメモリ上にのみ反映されています")
			}
		case 2:
			students := manager.ListStudents()
			if len(students) == 0 {
				fmt.Println("登録されている生徒はいません")
			}
			for _, student := range students {
				fmt.Println(student)
			}
		case 3:
			for {
				id, err1 := readInt(scanner, "検索する生徒のIDを入力してください")
				if scanner.Err() != nil {
					fmt.Println("読み取りエラー:", scanner.Err())
					return
				}
				if err1 == io.EOF {
					return
				}
				if err1 != nil {
					fmt.Println("整数を入力してください")
					continue
				}
				student, err2 := manager.FindStudent(id)
				if err2 != nil {
					fmt.Println(err2)
					continue
				}
				fmt.Println(student)
				break

			}
		case 4:
			for {
				id, err1 := readInt(scanner, "検索する生徒のIDを入力してください")
				if scanner.Err() != nil {
					fmt.Println("読み取りエラー:", scanner.Err())
					return
				}
				if err1 == io.EOF {
					return
				}
				if err1 != nil {
					fmt.Println("整数を入力してください")
					continue
				}
				points, err2 := readInt(scanner, "新しい点数を入力してください")
				if scanner.Err() != nil {
					fmt.Println("読み取りエラー:", scanner.Err())
					return
				}
				if err2 == io.EOF {
					return
				}
				if err2 != nil {
					fmt.Println("整数を入力してください")
					continue
				}
				err3 := manager.UpdateScore(id, points)
				if err3 != nil {
					fmt.Println(err3)
					continue
				}
				break
			}
			err4 := manager.Save(filename)
			if err4 != nil {
				fmt.Println("データを保存できませんでした。", err4)
				fmt.Println("変更内容はメモリ上にのみ反映されています")
			}
		case 5:
			average, max, min, err := manager.Statistics()
			if err != nil {
				fmt.Println(err)
				continue
			}
			fmt.Printf("平均点は%.2f点です\n", average)
			fmt.Printf("最高点は%d点です\n", max)
			fmt.Printf("最低点は%d点です\n", min)
			break
		}
	}
}
