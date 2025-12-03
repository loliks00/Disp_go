package main

import (
	"fmt"
	"math"
	"os/exec"
	"strconv"
	"strings"
)

func Apply(fn *Lambda, args *List, env Env) Expr {
	if fn.Buildin != "" {
		switch fn.Buildin {
		case "+":
			sum := 0.0
			fnargs := *args
			for _, arg := range fnargs {
				if ar, ok := arg.(*Atom); ok {
					if ar.Type != AtomTypeNumber {
						return &Error{Type: ErrorType_Type, Value: "PlusInvalidType"}
					} else {
						val, ok := strconv.ParseFloat(ar.Value, 64)
						if ok != nil {
							return &Error{Type: ErrorType_Apply, Value: "PlusInvalidTypeConversion"}
						}
						sum = sum + val
					}
				} else {
					return &Error{Type: ErrorType_Form, Value: "PlusInvalidFrom"}
				}
			}
			return &Atom{Value: strconv.FormatFloat(sum, 'f', -1, 64), Type: AtomTypeNumber}
		case "-":
			sum := 0.0
			fnargs := *args
			for i, arg := range fnargs {
				if ar, ok := arg.(*Atom); ok {
					if ar.Type != AtomTypeNumber {
						return &Error{Type: ErrorType_Type, Value: "MinusInvalidType"}
					} else {
						val, ok := strconv.ParseFloat(ar.Value, 64)
						if ok != nil {
							return &Error{Type: ErrorType_Apply, Value: "MinusInvalidTypeConversion"}
						}
						if i == 0 {
							sum = val
						} else {
							sum = sum - val
						}
					}
				} else {
					return &Error{Type: ErrorType_Form, Value: "MinusInvalidFrom"}
				}
			}
			return &Atom{Value: strconv.FormatFloat(sum, 'f', -1, 64), Type: AtomTypeNumber}
		case "*":
			sum := 0.0
			fnargs := *args
			for i, arg := range fnargs {
				if ar, ok := arg.(*Atom); ok {
					if ar.Type != AtomTypeNumber {
						return &Error{Type: ErrorType_Type, Value: "MultiplyInvalidType"}
					} else {
						val, ok := strconv.ParseFloat(ar.Value, 64)
						if ok != nil {
							return &Error{Type: ErrorType_Apply, Value: "MultiplyInvalidTypeConversion"}
						}
						if i == 0 {
							sum = val
						} else {
							sum = sum * val
						}
					}
				} else {
					return &Error{Type: ErrorType_Form, Value: "MultiplyInvalidFrom"}
				}
			}
			return &Atom{Value: strconv.FormatFloat(sum, 'f', -1, 64), Type: AtomTypeNumber}
		case "/":
			sum := 0.0
			fnargs := *args
			for i, arg := range fnargs {
				if ar, ok := arg.(*Atom); ok {
					if ar.Type != AtomTypeNumber {
						return &Error{Type: ErrorType_Type, Value: "DivideInvalidType"}
					} else {
						val, ok := strconv.ParseFloat(ar.Value, 64)
						if ok != nil {
							return &Error{Type: ErrorType_Apply, Value: "DivideInvalidTypeConversion"}
						}
						if i == 0 {
							sum = val
						} else {
							sum = sum / val
						}
					}
				} else {
					return &Error{Type: ErrorType_Form, Value: "DivideInvalidFrom"}
				}
			}
			return &Atom{Value: strconv.FormatFloat(sum, 'f', -1, 64), Type: AtomTypeNumber}
		case ">":
			if len(*args) < 2 {
				return &Error{Type: ErrorType_Apply, Value: "GrthInvalidFuncCall"}
			}
			temp := 0.0
			for _, el := range *args {
				if at, ok := el.(*Atom); ok {
					if at.Type != AtomTypeNumber {
						return &Error{Type: ErrorType_Type, Value: "GrthInvalidType"}
					}
					if temp == 0.0 {
						temp2, converr := strconv.ParseFloat(at.Value, 64)
						if converr != nil {
							return &Error{Type: ErrorType_Apply, Value: "GrthInvalidTypeConversion"}
						}
						temp = temp2
					} else {
						temp2, converr := strconv.ParseFloat(at.Value, 64)
						if converr != nil {
							return &Error{Type: ErrorType_Apply, Value: "GrthInvalidTypeConversion"}
						}
						if !(temp > temp2) {
							return &Atom{Type: AtomTypeBool, Value: "false"}
						}
						temp = temp2
					}
				} else {
					return &Error{Type: ErrorType_Form, Value: "GrthInvalidFrom"}
				}
			}
			return &Atom{Type: AtomTypeBool, Value: "true"}
		case "<":
			if len(*args) < 2 {
				return &Error{Type: ErrorType_Apply, Value: "LessInvalidFuncCall"}
			}
			temp := 0.0
			for _, el := range *args {
				if at, ok := el.(*Atom); ok {
					if at.Type != AtomTypeNumber {
						return &Error{Type: ErrorType_Type, Value: "LessInvalidType"}
					}
					if temp == 0.0 {
						temp2, converr := strconv.ParseFloat(at.Value, 64)
						if converr != nil {
							return &Error{Type: ErrorType_Apply, Value: "LessInvalidTypeConversion"}
						}
						temp = temp2
					} else {
						temp2, converr := strconv.ParseFloat(at.Value, 64)
						if converr != nil {
							return &Error{Type: ErrorType_Apply, Value: "LessInvalidTypeConversion"}
						}
						if !(temp < temp2) {
							return &Atom{Type: AtomTypeBool, Value: "false"}
						}
						temp = temp2
					}
				} else {
					return &Error{Type: ErrorType_Form, Value: "LessInvalidForm"}
				}
			}
			return &Atom{Type: AtomTypeBool, Value: "true"}
		case "==":
			if len(*args) < 2 {
				return &Error{Type: ErrorType_Apply, Value: "EqInvalidFuncCall"}
			}
			temp := &Atom{}
			for i, el := range *args {
				if at, ok := el.(*Atom); ok {
					if i == 0 {
						temp = at
						continue
					}
					if temp.Type == at.Type {
						if temp.Value != at.Value {
							return &Atom{Type: AtomTypeBool, Value: "false"}
						}
					} else {
						return &Error{Type: ErrorType_Type, Value: "EqInvalidType"}
					}
				} else {
					return &Error{Type: ErrorType_Form, Value: "EqInvalidForm"}
				}
			}
			return &Atom{Type: AtomTypeBool, Value: "true"}
		case "!=":
			if len(*args) < 2 {
				return &Error{Type: ErrorType_Apply, Value: "NotEqInvalidFuncCall"}
			}
			temp := &Atom{}
			for i, el := range *args {
				if at, ok := el.(*Atom); ok {
					if i == 0 {
						temp = at
						continue
					}
					if temp.Type == at.Type {
						if temp.Value == at.Value {
							return &Atom{Type: AtomTypeBool, Value: "false"}
						}
					} else {
						return &Error{Type: ErrorType_Type, Value: "NotEqInvalidType"}
					}
				} else {
					return &Error{Type: ErrorType_Form, Value: "NotEqInvalidForm"}
				}
			}
			return &Atom{Type: AtomTypeBool, Value: "true"}
		case "not":
			if len(*args) != 1 {
				return &Error{Type: ErrorType_Apply, Value: "NotInvalidFuncCall"}
			}
			if at, ok := (*args)[0].(*Atom); ok {
				if at.Type == AtomTypeBool {
					val, conver := strconv.ParseBool(at.Value)
					if conver != nil {
						return &Error{Type: ErrorType_Apply, Value: "NotInvalidTypeConversion"}
					}
					val = !val
					return &Atom{Type: AtomTypeBool, Value: strconv.FormatBool(val)}
				} else {
					return &Error{Type: ErrorType_Type, Value: "NotInvalidType"}
				}
			} else {
				return &Error{Type: ErrorType_Form, Value: "NotInvalidForm"}
			}
		case "and":
			if len(*args) < 2 {
				return &Error{Type: ErrorType_Apply, Value: "AndInvalidFuncCall"}
			}
			for _, el := range *args {
				if at, ok := el.(*Atom); ok {
					if at.Type != AtomTypeBool {
						return &Error{Type: ErrorType_Type, Value: "AndInvalidType"}
					}
					boolean, converr := strconv.ParseBool(at.Value)
					if converr != nil {
						return &Error{Type: ErrorType_Apply, Value: "AndInvalidTypeConversion"}
					}
					fmt.Println(boolean)
					if !(boolean && true) {
						return &Atom{Type: AtomTypeBool, Value: "false"}
					}
				} else {
					return &Error{Type: ErrorType_Form, Value: "AndInvalidForm"}
				}
			}
			return &Atom{Type: AtomTypeBool, Value: "true"}
		case "or":
			if len(*args) < 2 {
				return &Error{Type: ErrorType_Apply, Value: "OrInvalidFuncCall"}
			}
			for _, el := range *args {
				if at, ok := el.(*Atom); ok {
					if at.Type != AtomTypeBool {
						return &Error{Type: ErrorType_Type, Value: "OrInvalidType"}
					}
					boolean, converr := strconv.ParseBool(at.Value)
					if converr != nil {
						return &Error{Type: ErrorType_Apply, Value: "OrInvalidTypeConversion"}
					}
					if boolean {
						return &Atom{Type: AtomTypeBool, Value: "true"}
					}
				}
			}
			return &Atom{Type: AtomTypeBool, Value: "false"}
		case "xor":
			isTrue := false
			if len(*args) < 2 {
				return &Error{Type: ErrorType_Apply, Value: "XorInvalidFuncCall"}
			}
			for _, el := range *args {
				if at, ok := el.(*Atom); ok {
					if at.Type != AtomTypeBool {
						return &Error{Type: ErrorType_Type, Value: "XorInvalidType"}
					}
					boolean, converr := strconv.ParseBool(at.Value)
					if converr != nil {
						return &Error{Type: ErrorType_Apply, Value: "XorInvalidTypeConversion"}
					}
					if boolean {
						if isTrue {
							return &Atom{Type: AtomTypeBool, Value: "false"}
						}
						isTrue = true
					}
				}
			}
			return &Atom{Type: AtomTypeBool, Value: "true"}
		case "head":
			if len(*args) != 1 {
				return &Error{Type: ErrorType_Apply, Value: "HeadInvalidFuncCall"}
			}
			ls := *args
			el1 := ls[0]
			if list, ok := el1.(*List); ok {
				return (*list)[0]
			} else {
				return &Error{Type: ErrorType_Form, Value: "HeadInvalidForm"}
			}
		case "tail":
			if len(*args) != 1 {
				return &Error{Type: ErrorType_Apply, Value: "TailInvalidFuncCall"}
			}
			ls := *args
			el1 := ls[0]
			if list, ok := el1.(*List); ok {
				res := (*list)[1:]
				return &res
			} else {
				return &Error{Type: ErrorType_Form, Value: "TailInvalidForm"}
			}
		case "len":
			length := 0
			if len(*args) != 1 {
				return &Error{Type: ErrorType_Apply, Value: "LenInvalidFuncCall"}
			}
			if list, ok := (*args)[0].(*List); ok {
				length = len(*list)
			} else if _, ok := (*args)[0].(*Atom); ok {
				length = 1
			} else {
				return &Error{Type: ErrorType_Form, Value: "LenInvalidForm"}
			}
			return &Atom{Type: AtomTypeNumber, Value: strconv.FormatFloat(float64(length), 'f', -1, 64)}
		case "list":
			list := List{}
			for _, x := range *args {
				list = append(list, x)
			}
			return &list
		case "throw":
			if len(*args) != 1 {
				return &Error{Type: ErrorType_Apply, Value: "ThrowInvalidFuncCall"}
			}
			atom, ok := (*args)[0].(*Atom)
			if ok {
				if *&atom.Type == AtomTypeString {
					return &Error{Type: ErrorType_Custom, Value: atom.Value}
				} else {
					return &Error{Type: ErrorType_Type, Value: "ThrowInvalidType"}
				}
			} else {
				return &Error{Type: ErrorType_Form, Value: "ThrowInvalidForm"}
			}
		case "error-val":
			if len(*args) != 1 {
				return nil
			}
			if er, ok := (*args)[0].(*Error); ok {
				return &Atom{AtomTypeString, er.Value}
			}
		case "error-type":
			if len(*args) != 1 {
				return nil
			}
			if er, ok := (*args)[0].(*Error); ok {
				return &Atom{AtomTypeString, "\"" + er.Type.ToStr() + "\""}
			}
		case "apply":
			if len(*args) != 2 {
				return &Error{Type: ErrorType_Apply, Value: "ApplyInvalidFuncCall"}
			}
			if fun, ok := (*args)[0].(*Lambda); ok {
				if ls, ok := (*args)[1].(*List); ok {
					return Apply(fun, ls, env)
				} else {
					return &Error{Type: ErrorType_Form, Value: "ApplyInvalidForm"}
				}
			} else {
				return &Error{Type: ErrorType_Form, Value: "ApplyInvalidForm"}
			}
		case "map":
			if len(*args) != 2 {
				return &Error{Type: ErrorType_Apply, Value: "MapInvalidFuncCall"}
			}
			if fun, ok := (*args)[0].(*Lambda); ok {
				if ls, ok := (*args)[1].(*List); ok {
					retls := &List{}
					for _, x := range *ls {
						if at, ok := x.(*Atom); ok {
							*retls = append((*retls), Apply(fun, &List{at}, env))
						} else if _, ok := x.(*List); ok {
							return &Error{Type: ErrorType_Form, Value: "MapInvalidForm"}
						}
					}
					return retls
				} else {
					return &Error{Type: ErrorType_Form, Value: "MapInvalidForm"}
				}
			} else {
				return &Error{Type: ErrorType_Form, Value: "MapInvalidForm"}
			}
		case "append":
			if len(*args) < 2 {
				return &Error{Type: ErrorType_Apply, Value: "AppendInvalidFuncCall"}
			}
			retlist := &List{}
			for _, el := range *args {
				if at, ok := el.(*Atom); ok {
					*retlist = append(*retlist, at)
				} else if ls, ok := el.(*List); ok {
					for _, lsel := range *ls {
						*retlist = append(*retlist, lsel)
					}
				} else {
					return &Error{Type: ErrorType_Form, Value: "AppendInvalidForm"}
				}
			}
			return retlist
		case "range":
			if len(*args) != 2 {
				return &Error{Type: ErrorType_Apply, Value: "RangeInvalidFuncCall"}
			}
			at1, ok1 := (*args)[0].(*Atom)
			at2, ok2 := (*args)[1].(*Atom)
			if ok1 && ok2 {
				if (at1.Type == AtomTypeNumber) && (at2.Type == AtomTypeNumber) {
					val1, converr1 := strconv.ParseFloat(at1.Value, 64)
					val2, converr2 := strconv.ParseFloat(at2.Value, 64)
					val1 = math.Round(val1)
					val2 = math.Round(val2)
					if val1 == val2 {
						return &Error{Type: ErrorType_Apply, Value: "RangeInvalidFuncCall"}
					}
					if (converr1 != nil) && (converr2 != nil) {
						return &Error{Type: ErrorType_Apply, Value: "RangeInvalidTypeConversion"}
					} else {
						i := 0.0
						ls := List{}
						if val1 > val2 {
							i = val1
						}
						ls = append(ls, (*args)[0])
						for {
							if val1 > val2 {
								i--
							} else {
								i++
							}

							ls = append(ls, &Atom{Type: AtomTypeNumber, Value: strconv.FormatFloat(i, 'f', -1, 64)})
							if i == val2 {
								return &ls
							}
						}
					}
				} else {
					return &Error{Type: ErrorType_Apply, Value: "RangeInvalidFuncCall"}
				}
			} else {
				return &Error{Type: ErrorType_Form, Value: "RangeInvalidForm"}
			}
		case "filter":
			if len(*args) < 2 {
				return &Error{Type: ErrorType_Apply, Value: "FilterInvalidFuncCall"}
			}
			if lam, ok := (*args)[0].(*Lambda); ok {
				if len(*(lam.Args)) != 1 {
					return &Error{Type: ErrorType_Apply, Value: "FilterInvalidFuncCall"}
				}
				retlist := List{}
				for _, arg := range *args {
					if ls, ok := arg.(*List); ok {
						for _, el := range *ls {

							if at, ok := el.(*Atom); ok {
								temp := Apply(lam, &List{at}, env)
								if val, ok := temp.(*Atom); ok {
									if val.Type != AtomTypeBool {
										return &Error{Type: ErrorType_Type, Value: "FilterInvalidType"}
									} else {
										if val.Value == "true" {
											retlist = append(retlist, at)
										}
									}
								}
							} else if sls, ok := el.(*List); ok {
								temp := Apply(lam, sls, env)
								if val, ok := temp.(*Atom); ok {
									if val.Type != AtomTypeBool {
										return &Error{Type: ErrorType_Type, Value: "FilterInvalidType"}
									} else {
										if val.Value == "true" {
											retlist = append(retlist, at)
										}
									}
								}
							} else {
								return &Error{Type: ErrorType_Form, Value: "FilterInvalidForm"}
							}
						}
					} else if at, ok := arg.(*Atom); ok {
						temp := Apply(lam, &List{at}, env)
						if val, ok := temp.(*Atom); ok {
							if val.Type != AtomTypeBool {
								return &Error{Type: ErrorType_Type, Value: "FilterInvalidType"}
							} else {
								if val.Value == "true" {
									retlist = append(retlist, at)
								}
							}
						}
					}
				}
				return &retlist
			} else {
				return &Error{Type: ErrorType_Apply, Value: "FilterInvalidFuncCall"}
			}
		case "type":
			if len(*args) != 1 {
				return &Error{Type: ErrorType_Apply, Value: "TypeInvalidFuncCall"}
			}
			switch val := (*args)[0].(type) {
			case *Lambda:
				return &Atom{Type: AtomTypeString, Value: "\"function\""}
			case *Atom:
				switch val.Type {
				case AtomTypeBool:
					return &Atom{Type: AtomTypeString, Value: "\"boolean\""}
				case AtomTypeNil:
					return &Atom{Type: AtomTypeString, Value: "\"nil\""}
				case AtomTypeNumber:
					return &Atom{Type: AtomTypeString, Value: "\"number\""}
				case AtomTypeString:
					return &Atom{Type: AtomTypeString, Value: "\"string\""}
				case AtomTypeSymbol:
					return &Atom{Type: AtomTypeString, Value: "\"symbol\""}
				}
			case *List:
				return &Atom{Type: AtomTypeString, Value: "\"list\""}
			case *Error:
				return &Atom{Type: AtomTypeString, Value: "\"error\""}
			}
		case "run":
			if len(*args) < 1 {
				return &Error{Type: ErrorType_Apply, Value: "RunInvalidFuncCall"}
			}
			cmdargs := []string{}
			for _, el := range *args {
				if at, ok := el.(*Atom); ok {
					if at.Type == AtomTypeString {
						cmdargs = append(cmdargs, strings.TrimPrefix(strings.TrimSuffix(at.Value, "\""), "\""))
					} else {
						return &Error{Type: ErrorType_Type, Value: "RunInvalidType"}
					}
				} else {
					return &Error{Type: ErrorType_Form, Value: "RunInvalidForm"}
				}
			}
			cmd := exec.Command(cmdargs[0], cmdargs[1:]...)
			out, err := cmd.Output()
			if err != nil {
				return &Error{Type: ErrorType_Apply, Value: "RunUnknowError"}
			}
			return &Atom{Type: AtomTypeString, Value: "\"" + string(out) + "\""}
		case "print":
			for _, arg := range *args {
				arg.Print()
			}
			return &Atom{Type: AtomTypeNil, Value: "<nil>"}
		case "getline":
			if len(*args) != 1 {
				return &Error{Type: ErrorType_Apply, Value: "GetlineInvalidFuncCall"}
			}
			if at, ok := (*args)[0].(*Atom); ok {
				if at.Type != AtomTypeString {
					return &Error{Type: ErrorType_Type, Value: "GetlineInvalidType"}
				}
				var str string
				fmt.Scan(&str)
				switch at.Value {
				case "\"str\"":
					return &Atom{Type: AtomTypeString, Value: str}
				case "\"num\"":
					_, converr := strconv.ParseFloat(str, 64)
					if converr != nil {
						return &Error{Type: ErrorType_Apply, Value: "GetlineInvalidTypeConversion"}
					}
					return &Atom{Type: AtomTypeString, Value: str}
				}
			}
		}
	} else {
		return applyLambda(fn, args, env)
	}
	return nil
}

func applyLambda(fn *Lambda, args *List, env Env) Expr {
	if GlobalSettings.ChecksOn {
		fmt.Println("Lambda Applying...")
	}
	if fn == nil || args == nil {
		return &Error{Type: ErrorType_Apply, Value: "FnInvalidFuncCall"}
	}

	fnArgs := *args
	defArgs := *fn.Args

	if len(fnArgs) != len(defArgs) {
		return &Error{Type: ErrorType_Apply, Value: "FnInvalidFuncCall"}
	}

	newEnv := Env{
		Def:  make(map[string]Expr),
		Prev: &env,
	}

	for i, el := range defArgs {
		sym, ok := el.(*Atom)
		if !ok || sym.Type != AtomTypeSymbol {
			return &Error{Type: ErrorType_Type, Value: "FnInvalidFuncType"}
		}
		newEnv.Def[sym.Value] = fnArgs[i]
	}

	if fn.Body == nil {
		return &Error{Type: ErrorType_Apply, Value: "FnInvalidFuncCall"}
	}

	bodyList := *fn.Body
	if len(bodyList) == 0 {
		return &Error{Type: ErrorType_Apply, Value: "FnInvalidFuncCall"}
	}
	result := Eval(&bodyList, newEnv)
	switch res := result.(type) {
	case *List:
		x := *res
		return x[len(x)-1]
	case *Atom:
		return res
	case *Lambda:
		return res
	case *Error:
		return res
	}
	fmt.Println("Apply: funcion apply lambda should not reach this..")
	return nil
}
