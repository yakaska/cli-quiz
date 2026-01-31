package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {

	filePath := flag.String("file-name", "problems.csv", "Path to file with quiz problems")
	timeout := flag.Int("timeout", 5, "timeout of quiz in seconds")

	flag.Parse()

	problems := getProblems(*filePath)

	correctAnswers := make(chan int)

	fmt.Printf("Press Enter to start. You have %d seconds to complete the answers\n", *timeout)
	fmt.Scanln()

	timer := time.NewTimer(time.Duration(*timeout) * time.Second)

	go func() {
		var count int
		for _, v := range problems {
			fmt.Printf("%s = ", v.question)
			var input string
			fmt.Scanf("%s\n", &input)
			input = clearInput(input)
			if input == v.answer {
				count++
			}
		}
		correctAnswers <- count
	}()

	var correctCount int

	select {
	case <-timer.C:
		fmt.Println("Time is up buddy!")
	case count := <-correctAnswers:
		correctCount = count
		fmt.Println("You did it!")
	}

	fmt.Printf("Correct answers: %d of %d", correctCount, len(problems))
}

func clearInput(input string) string {
	input = strings.ToLower(input)
	input = strings.TrimSpace(input)
	return input
}

type problem struct {
	question string
	answer   string
}

func getProblems(fileName string) []problem {
	var problems []problem

	file, err := os.Open(fileName)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		rawProblem := strings.Split(line, ",")

		answer := clearInput(rawProblem[1])

		p := problem{
			question: rawProblem[0],
			answer:   answer,
		}

		problems = append(problems, p)
	}

	return problems
}
