package parser

import "example.com/query-executer/token"

type TokenSource interface {
	NextToken() (token.Token, error)
}
