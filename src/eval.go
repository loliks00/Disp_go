package main

import (
	"fmt"
	"os"
	"strings"
)

func Eval(expr Expr, env Env) Expr {
	if GlobalSettings.ChecksOn {
		expr.Print()
	}
	switch exp := expr.(type) {
	case *Atom:

		if GlobalSettings.ChecksOn {
			fmt.Println("Atom evaling..")
		}
		if exp.Type == AtomTypeSymbol {
			cenv := &env
			for cenv != nil {
				if val, ok := cenv.Def[exp.Value]; ok {
					return Eval(val, env)
				} else {
					cenv = cenv.Prev
				}
			}
			return exp
		} else {
			return exp
		}
	case *List:
		if GlobalSettings.ChecksOn {
			fmt.Println("list evaling...")
		}
		list := *exp
		retlist := &List{}
		if len(list) == 0 {
			return &Atom{Type: AtomTypeNil}
		}

		if el0, ok := list[0].(*Atom); ok {
			if el0.Value == "fn" && el0.Type == AtomTypeSymbol {
				if GlobalSettings.ChecksOn {
					fmt.Println("list evaling:fn...")
				}
				if len(list) != 3 {
					return &Error{ErrorType_Eval, "FnInvalidArgs"}
				}
				args, okarg := list[1].(*List)
				body, okbody := list[2].(*List)
				if !okarg {
					return &Error{ErrorType_Eval, "FnInvalidFuncArgs"}
				} else if !okbody {
					return &Error{ErrorType_Eval, "FnInvalidFuncBody"}
				}
				return &Lambda{Args: args, Body: body, Buildin: ""}
			} else if el0.Value == "def" && el0.Type == AtomTypeSymbol {
				if GlobalSettings.ChecksOn {
					fmt.Println("list evaling:def...")
				}
				if len(list) != 3 {
					return &Error{ErrorType_Eval, "DefInvalidArgs"}
				}
				sym, ok := list[1].(*Atom)
				if !ok {
					return &Error{ErrorType_Eval, "DefInvalidFuncArgs"}
				}
				env.Def[sym.Value] = list[2]
				return &Atom{Type: AtomTypeNil, Value: "<nil>"}

			} else if el0.Value == "def-global" && el0.Type == AtomTypeSymbol {
				if GlobalSettings.ChecksOn {
					fmt.Println("list evaling:def...")
				}
				if len(list) != 3 {
					return &Error{ErrorType_Eval, "Def-GlobalInvalidArgs"}
				}
				sym, ok := list[1].(*Atom)
				if !ok {
					return &Error{ErrorType_Eval, "Def-GlobalInvalidFuncArgs"}
				}
				currentenv := &env
				for currentenv.Prev != nil {
					currentenv = currentenv.Prev
				}
				(*currentenv).Def[sym.Value] = list[2]
				return &Atom{Type: AtomTypeNil, Value: "<nil>"}
			} else if el0.Value == "undef" && el0.Type == AtomTypeSymbol {
				if GlobalSettings.ChecksOn {
					fmt.Println("list evaling:undef...")
				}
				if len(list) != 2 {
					return &Error{ErrorType_Eval, "UndefInvalidArgs"}
				}
				sym, ok := list[1].(*Atom)
				if !ok {
					return &Error{ErrorType_Eval, "UndefInvalidFuncArgs"}
				}
				currenv := &env
				for currenv != nil {
					_, ok := currenv.Def[sym.Value]
					if !ok {
						currenv = currenv.Prev
					} else {
						delete(currenv.Def, sym.Value)
					}
				}
			} else if el0.Value == "let" && el0.Type == AtomTypeSymbol {
				if len(list) < 2 {
					return &Error{ErrorType_Eval, "LetInvalidArgs"}
				}
				if declared, ok := list[1].(*List); ok {
					if len(*declared)%2 == 1 {
						return &Error{ErrorType_Eval, "LetInvalidDeclaration"}
					}
					newenv := Env{Prev: &env, Def: make(map[string]Expr)}
					for i := 0; i < len(*declared); i = i + 2 {
						if sym, ok := (*declared)[i].(*Atom); ok {
							if sym.Type != AtomTypeSymbol {
								return &Error{ErrorType_Eval, "LetInvalidArgs"}
							}
							newenv.Def[sym.Value] = (*declared)[i+1]
						} else {
							return &Error{ErrorType_Eval, "LetInvalidArgs"}
						}
					}

					rest := list[1:]
					evaled := Eval(&rest, newenv)
					switch val := evaled.(type) {
					case *Lambda:
						return val
					case *Atom:
						return val
					case *List:
						return (*val)[len((*val))-1]
					}
				}
			} else if el0.Value == "if" && el0.Type == AtomTypeSymbol {
				cond := false
				if at, ok := list[1].(*Atom); ok {
					if at.Type == AtomTypeBool && at.Value == "true" {
						cond = true
					} else if at.Type == AtomTypeBool && at.Value == "false" {
						cond = false
					} else {
						fmt.Println("Eval:'if' -> function takes bool or condition as first arg")
						return nil
					}
				} else {
					evalcond := Eval(list[1], env)
					if at, ok := evalcond.(*Atom); ok {
						if at.Type == AtomTypeBool && at.Value == "true" {
							cond = true
						} else if at.Type == AtomTypeBool && at.Value == "false" {
							cond = false
						} else {
							fmt.Println("Eval:'if' -> function takes bool or condition as first arg")
							return nil
						}
					}
				}
				newnenv := Env{Prev: &env, Def: make(map[string]Expr)}
				var evaled Expr
				if cond {
					evaled = Eval(list[2], newnenv)
				} else {
					evaled = Eval(list[3], newnenv)
				}
				if evalls, ok := evaled.(*List); ok {
					return (*evalls)[len(*evalls)-1]
				} else {
					return evaled
				}
			} else if el0.Value == "load" && el0.Type == AtomTypeSymbol {
				return Eval_Load(list, env)
			} else if el0.Value == "try" && el0.Type == AtomTypeSymbol {
				if len(list) != 4 {
					return &Error{ErrorType_Eval, "TryInvalidFuncArgs"}
				}
				if block1, ok := list[1].(*List); ok {

					tryerr := Eval(block1, env)
					switch tryls := tryerr.(type) {
					case *Error:
						if tryerrsym, ok := list[2].(*Atom); ok {
							if tryerrsym.Type == AtomTypeSymbol {
								newenv := &Env{Prev: &env, Def: make(map[string]Expr)}
								newenv.Def[tryerrsym.Value] = tryerr
								if block2, ok := list[3].(*List); ok {
									return Eval(block2, *newenv)
								}
							}
						}
					case *List:
						for _, x := range *tryls {
							if err, ok := x.(*Error); ok {
								return err
							}
						}
					default:
						return tryerr
					}
				}
				return &Error{ErrorType_Eval, "TryInvalidFuncArgs"}
			}
		}
		for _, el := range list {
			*retlist = append(*retlist, Eval(el, env))
		}
		list = *retlist
		if fn, ok := list[0].(*Lambda); ok {
			if GlobalSettings.ChecksOn {
				fmt.Println("calling apply")
			}
			slice := list[1:]
			return Apply(fn, &slice, env)
		}
		return retlist
	case *Lambda:
		if GlobalSettings.ChecksOn {
			fmt.Println("Eval: lambda evaling")
		}
		return exp
	case *Error:
		return exp
	}
	fmt.Println("Eval: error this function should not reach this msg!!!")
	return nil
}
func Eval_Load(list List, env Env) Expr {
	if len(list) != 2 {
		return &Error{ErrorType_Eval, "LoadInvalidFuncCall"}
	}
	pathAtom, ok := list[1].(*Atom)
	if !ok || pathAtom.Type != AtomTypeString {
		return &Error{ErrorType_Eval, "LoadInvalidType"}
	}
	relativefilePath := strings.TrimPrefix(strings.TrimSuffix(pathAtom.Value, "\""), "\"")
	pathinparts := strings.Split(relativefilePath, "/")
	for i, part := range pathinparts {
		if strings.Contains(part, "\\") {
			subparts := strings.Split(part, "\\")
			pathinparts = append(pathinparts[:i], append(subparts, pathinparts[i+1:]...)...)
		}
	}

	currentpath := GlobalSettings.CurrentPath
	currentpathinparts := strings.Split(currentpath, "/")
	for i, part := range currentpathinparts {
		if strings.Contains(part, "\\") {
			subparts := strings.Split(part, "\\")
			currentpathinparts = append(currentpathinparts[:i], append(subparts, currentpathinparts[i+1:]...)...)
		}
	}
	isinvalid := false
	havedots := false
	dotseneded := false
	dotnumber := 0

	for _, x := range pathinparts {
		if x == ".." {
			if dotseneded {
				isinvalid = true
				break
			} else {
				havedots = true
				dotnumber++
			}
		} else {
			dotseneded = true
		}
	}
	if isinvalid {
		return &Error{ErrorType_Eval, "LoadInvalidPathFormat"}
	}

	absPath := ""

	if havedots {
		temp := currentpathinparts[0 : len(currentpathinparts)-dotnumber-1]
		for _, x := range temp {
			absPath = absPath + x + string(os.PathSeparator)
		}
		absPath = absPath[0 : len(absPath)-1]
		for _, x := range pathinparts {
			if x != ".." {
				absPath = absPath + string(os.PathSeparator) + x
			} else {
				continue
			}
		}
	} else {
		temp := currentpathinparts[0 : len(currentpathinparts)-1]

		for _, x := range pathinparts {
			temp = append(temp, x)
		}

		for i, x := range temp {
			if i != len(temp)-1 {
				absPath = absPath + x + string(os.PathSeparator)
			} else {
				absPath = absPath + x
			}
		}
	}

	for _, file := range GlobalSettings.LoadedFilesPaths {
		if file == absPath {
			return &Atom{Type: AtomTypeNil, Value: "<nil>"}
		}
	}

	GlobalSettings.LoadedFilesPaths = append(GlobalSettings.LoadedFilesPaths, absPath)
	content, err := os.ReadFile(absPath)
	if err != nil {
		fmt.Printf("Error: Loading File '%s' failed", absPath)
		return &Error{ErrorType_Eval, "LoadInvalidFileNotLoad"}
	}

	index := 0
	line := 0
	openpar := 0
	tok := Scan(string(content), &line)
	parsedExpr := Parse(tok, &index, &openpar)
	GlobalSettings.CurrentPath = absPath
	_ = Eval(parsedExpr, env)
	GlobalSettings.CurrentPath = currentpath

	if GlobalSettings.ChecksOn {
		fmt.Println("Eval:'load' -> loaded file:", absPath)
	}

	return &Atom{Type: AtomTypeNil, Value: "<nil>"}
}
