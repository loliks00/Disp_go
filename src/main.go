package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
)

var GlobalSettings = struct {
	ChecksOn         bool
	ReplMode         bool
	LoadedFilesPaths []string
	CurrentPath      string
}{
	ChecksOn: false,
	ReplMode: true,
}

type Env struct {
	Prev *Env
	Def  map[string]Expr
}

type ErrorType int

const (
	ErrorType_Custom ErrorType = iota
	ErrorType_Eval
	ErrorType_Apply
	ErrorType_Type
	ErrorType_Form
)

func (e *ErrorType) ToStr() string {
	switch *e {
	case ErrorType_Custom:
		return "CustomError"
	case ErrorType_Eval:
		return "EvalError"
	case ErrorType_Type:
		return "TypeError"
	case ErrorType_Apply:
		return "ApplyError"
	default:
		return "UnknownErrorType"
	}
}

type Error struct {
	Type  ErrorType
	Value string
}

func (e *Error) Print() {
	fmt.Print("Error Type: ")
	fmt.Print(e.Type.ToStr())
	fmt.Print(" ,Value: ", e.Value)
}

type AtomType int

const (
	AtomTypeNumber AtomType = iota
	AtomTypeString
	AtomTypeSymbol
	AtomTypeBool
	AtomTypeNil
)

func (a *AtomType) ToStr() string {
	switch *a {
	case AtomTypeBool:
		return "Bool"
	case AtomTypeNumber:
		return "Number"
	case AtomTypeString:
		return "String"
	case AtomTypeSymbol:
		return "Symbol"
	case AtomTypeNil:
		return "Nil"
	default:
		return "Unknown Atom type"
	}
}

type Lambda struct {
	Args    *List
	Body    *List
	Buildin string
}

func (l *Lambda) Print() {
	fmt.Print("<fn>")
}

type Atom struct {
	Type  AtomType
	Value string
}

func (a *Atom) Print() {
	fmt.Print(a.Value)
}

type List []Expr

func (l *List) Print() {
	fmt.Print("( ")
	xx := *l
	for _, x := range xx {
		x.Print()
		fmt.Print(" ")
	}
	fmt.Print(")")
}

type Expr interface {
	Print()
}

func main() {
	env0 := map[string]Expr{
		"+":          &Lambda{Buildin: "+"},
		"-":          &Lambda{Buildin: "-"},
		"*":          &Lambda{Buildin: "*"},
		"/":          &Lambda{Buildin: "/"},
		">":          &Lambda{Buildin: ">"},
		"<":          &Lambda{Buildin: "<"},
		"==":         &Lambda{Buildin: "=="},
		"!=":         &Lambda{Buildin: "!="},
		"not":        &Lambda{Buildin: "not"},
		"and":        &Lambda{Buildin: "and"},
		"or":         &Lambda{Buildin: "or"},
		"xor":        &Lambda{Buildin: "xor"},
		"tail":       &Lambda{Buildin: "tail"},
		"head":       &Lambda{Buildin: "head"},
		"list":       &Lambda{Buildin: "list"},
		"len":        &Lambda{Buildin: "len"},
		"apply":      &Lambda{Buildin: "apply"},
		"map":        &Lambda{Buildin: "map"},
		"append":     &Lambda{Buildin: "append"},
		"range":      &Lambda{Buildin: "range"},
		"filter":     &Lambda{Buildin: "filter"},
		"type":       &Lambda{Buildin: "type"},
		"throw":      &Lambda{Buildin: "throw"},
		"error-type": &Lambda{Buildin: "error-type"},
		"error-val":  &Lambda{Buildin: "error-val"},
		"run":        &Lambda{Buildin: "run"},
		"print":      &Lambda{Buildin: "print"},
		"getline":    &Lambda{Buildin: "getline"},
		//"throw": &Lambda{Buildin: "throw"},
	}
	env0["disp-val-osname"] = &Atom{Type: AtomTypeString, Value: runtime.GOOS}
	env0["disp-val-archname"] = &Atom{Type: AtomTypeString, Value: runtime.GOARCH}
	env := Env{Def: env0, Prev: nil}
	args := os.Args[1:]
	filename := ""

	for i, x := range args {
		if x == "-check" {
			GlobalSettings.ChecksOn = true
		} else if filename != "" && regexp.MustCompile(`.+\.disp`).MatchString(x) {
			fmt.Println("Error File was included earlier")
			os.Exit(1)
		} else if regexp.MustCompile(`.+\.disp`).MatchString(x) {
			GlobalSettings.ReplMode = false
			filename = x
		} else if x == "-run" {
			if len(args) < i+1 {
				fmt.Println("wrong number of args!!!")
				os.Exit(1)
			}
			code := args[i+1]
			line := 0
			index := 0
			oppar := 0
			tok := Scan(code, &line)
			ast := Parse(tok, &index, &oppar)
			_ = Eval(ast, env)
			os.Exit(0)
		}
	} //regexp.MustCompile(`.+\.disp`).MatchString(x):

	if GlobalSettings.ReplMode {
		GlobalSettings.CurrentPath = os.Args[0]
		Repl(env)
	} else {
		file, err := os.ReadFile(filename)
		if err != nil {
			fmt.Println("File not found!!")
			os.Exit(1)
		} else {
			absPath, err := filepath.Abs(filename)
			if err != nil {
				fmt.Println("File not found!!")
				os.Exit(1)
			}
			line := 0
			index := 0
			OpenPar := 0
			GlobalSettings.LoadedFilesPaths = append(GlobalSettings.LoadedFilesPaths, absPath)
			GlobalSettings.CurrentPath = GlobalSettings.LoadedFilesPaths[0]
			tok := Scan(string(file), &line)
			ast := Parse(tok, &index, &OpenPar)
			_ = Eval(ast, env)

		}
	}
}
