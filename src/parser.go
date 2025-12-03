package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

type TokenType int

const (
	TokenTypeLparen TokenType = iota
	TokenTypeRparen
	TokenTypeSymbol
	TokenTypeString
	TokenTypeNumber
	TokenTypeBool
	TokenTypeNil
	TokenTypeEOFT
)

func (t TokenType) ToStr() string {
	switch t {
	case TokenTypeLparen:
		return "Lparen"
	case TokenTypeRparen:
		return "Rparen"
	case TokenTypeString:
		return "String"
	case TokenTypeSymbol:
		return "Symbol"
	case TokenTypeNumber:
		return "Number"
	case TokenTypeBool:
		return "Bool"
	case TokenTypeEOFT:
		return "EOF"
	default:
		return "ERROR: UNDEFINED TOKENTYPE!!!"

	}
}
func TokenType_FromStr(str string) (TokenType, bool) {

	switch strings.TrimPrefix(strings.TrimSuffix(str, "\""), "\"") {
	case "Lparen":
		return TokenTypeLparen, false
	case "Rparen":
		return TokenTypeRparen, false
	case "String":
		return TokenTypeString, false
	case "Symbol":
		return TokenTypeSymbol, false
	case "Number":
		return TokenTypeNumber, false
	case "Bool":
		return TokenTypeBool, false
	case "EOF":
		return TokenTypeBool, false
	default:
		return 123, true
	}
}

type Token struct {
	Type  TokenType
	Value string
	Line  int
}

/*takes input and tokenized it to tokens*/
func Scan(str string, line *int) []Token {
	tokenPattern := regexp.MustCompile(`[()]|"([^"\\]|\\.)*"|\d+\.?\d+|\d+|[a-z\!\#-\'\*-\/\:-\@\^-\` + "`" + `\~\|\d]+|\n`)
	str_ := tokenPattern.FindAllString(str, -1)
	tokens := []Token{}
	OpenPar := 0
	for i := 0; i < len(str_); i++ {
		if str_[i] == "(" {
			if str_[i] == "(" && i+1 < len(str_) && str_[i+1] == "rem" {
				i += 2
				for i < len(str_) && str_[i] != ")" {
					i++
				}
			} else {
				tokens = append(tokens, Token{Type: TokenTypeLparen, Value: str_[i], Line: *line})
				OpenPar++
			}
		} else if str_[i] == ")" {
			if OpenPar <= 0 {
				fmt.Printf("Error: missing too much ')' on line:%d", *line)
			}
			tokens = append(tokens, Token{Type: TokenTypeRparen, Value: str_[i], Line: *line})
		} else if str_[i] == "true" || str_[i] == "false" {
			tokens = append(tokens, Token{Type: TokenTypeBool, Value: str_[i], Line: *line})
		} else if str_[i] == "nil" {
			tokens = append(tokens, Token{Type: TokenTypeNil, Value: str_[i], Line: *line})
		} else if regexp.MustCompile(`"([^"\\]|\\.)*"`).MatchString(str_[i]) {
			tokens = append(tokens, Token{Type: TokenTypeString, Value: str_[i], Line: *line})
		} else if regexp.MustCompile(`-?\d+\.?\d+|\d+`).MatchString(str_[i]) {
			tokens = append(tokens, Token{Type: TokenTypeNumber, Value: str_[i], Line: *line})
		} else if regexp.MustCompile(`[ !\#-Z^-~]+`).MatchString(str_[i]) {
			tokens = append(tokens, Token{Type: TokenTypeSymbol, Value: str_[i], Line: *line})
		} else if str_[i] == "\n" {
			*line++
		} else {
			fmt.Printf("\nERROR:Invalid Token '%s' on line:%d", str_[i], *line)
		}
	}
	//tokens = append(tokens, Token{Type: TokenTypeSymbol, Value: "E", Line: *line})
	return tokens
}

/*func parse tokens to atoms or lists (arg1: tokens , arg2:index (pass 0) used for recursion*/
func Parse(tok []Token, index *int, Openpar *int) *List {
	output := &List{}
	for ; *index < len(tok); *index++ {
		switch tok[*index].Type {
		case TokenTypeLparen:
			if *index >= len(tok) {
				fmt.Printf("\nERROR: Unclosed parenthesis at end of input")
				os.Exit(1)
			}
			*index++
			*Openpar++
			if tok[*index].Type == TokenTypeRparen {
				*output = append(*output, &Atom{Type: AtomTypeNil, Value: "<nil>"})
			} else {
				nested := Parse(tok, index, Openpar)
				*output = append(*output, nested)
			}
		case TokenTypeRparen:
			if *Openpar <= 0 {
				fmt.Println("Error: to many right parenthesis. line: %d , column: %d", tok[*index].Line)
			}
			*Openpar--
			return output
		case TokenTypeString:
			*output = append(*output, &Atom{Type: AtomTypeString, Value: tok[*index].Value})
		case TokenTypeSymbol:
			*output = append(*output, &Atom{Type: AtomTypeSymbol, Value: tok[*index].Value})
		case TokenTypeBool:
			*output = append(*output, &Atom{Type: AtomTypeBool, Value: tok[*index].Value})
		case TokenTypeNumber:
			*output = append(*output, &Atom{Type: AtomTypeNumber, Value: tok[*index].Value})
		case TokenTypeNil:
			*output = append(*output, &Atom{Type: AtomTypeNil, Value: "<nil>"})
		default:
			fmt.Printf("\nERROR: Invalid Token on line:%d", tok[*index].Line)
			os.Exit(1)
			return nil
		}
	}
	return output
}
