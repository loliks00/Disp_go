package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func WelcomeScreen() {
	str := "              .=-.-.  ,-,--.     _ __    \n" +
		"  _,..---._  /==/_ /,-.'-  _\\ .-`.' ,`.  \n" +
		"/==/,   -  \\|==|, |/==/_ ,_.'/==/, -   \\ \n" +
		"|==|   _   _\\==|  |\\==\\  \\  |==| _ .=. |\n" +
		"|==|  .=.   |==|- | \\==\\ -\\ |==| , '=',|\n" +
		"|==|,|   | -|==| ,| _\\==\\ ,\\|==|-  '..' \n" +
		"|==|  '='   /==|- |/==/\\/ _ |==|,  |  \n" +
		"|==|-,   _`//==/. /\\==\\ - , /==/ - |\n" +
		"`-.`.____.' `--`-`  `--`---'`--`---'  \n"
	fmt.Print(str)
	fmt.Println("\n Disp by Adam Matuszewski.  type exit or quit to exit ")
	fmt.Println("                            type man to get simple crash curse about lang\n")
}

func ManualScreen() {
	fmt.Println(` ( ) <- S expresion `)
	fmt.Println(` (fn x y z) <- func call to fn with x y z as args`)
	fmt.Println(` (fn (arg1 arg2) (expresions)) <- anonymus function `)
	fmt.Println(` + ,-,/,*,% <- artmethic operators`)
	fmt.Println(` ==,>,<,!=,!,&&,||,^^ <- Logic operators`)
	fmt.Println(` print <- function that prints something`)
	fmt.Println(` (rem comment) <- this is how you make comment`)

}

func Repl(env Env) {
	WelcomeScreen()
	buff := bufio.NewScanner(os.Stdin)
	line := 0
	for true {
		fmt.Print("\nλdisp> ")
		if !buff.Scan() {
			break
		}
		input := strings.TrimSpace(buff.Text())
		if input == "exit" || input == "quit" {
			break
		}
		if input == "man" {
			ManualScreen()
			continue
		}

		scaned := Scan(input, &line)
		index := 0
		openpar := 0
		parsed := Parse(scaned, &index, &openpar)
		if openpar != 0 {
			fmt.Println("Error: Not closed parenthesis")
			continue
		}
		if parsed == nil {
			fmt.Println("Error: Invalid input")
			continue
		}
		ptok := *parsed
		for _, x := range ptok {
			evaled := Eval(x, env)
			fmt.Print("\nResult: ")

			evaled.Print()

		}
	}
}
