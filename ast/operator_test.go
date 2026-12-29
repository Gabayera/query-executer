package ast_test

import (
	"testing"

	"example.com/query-executer/ast"
)

func TestUnaryOperatorKinds(t *testing.T) {
	var unset ast.UnaryOperator
	if unset != ast.UnaryInvalid {
		t.Errorf("zero value = %v, want UnaryInvalid", unset)
	}
	symbols := map[ast.UnaryOperator]string{ast.UnaryInvalid: "invalid"}
	for _, entry := range []struct {
		op     ast.UnaryOperator
		symbol string
	}{
		{ast.UnaryPlus, "+"},
		{ast.UnaryMinus, "-"},
		{ast.UnaryNot, "NOT"},
	} {
		if previous, exists := symbols[entry.op]; exists {
			t.Errorf("unary %s shares its kind with %s", entry.symbol, previous)
		}
		symbols[entry.op] = entry.symbol
	}
}

func TestBinaryOperatorKinds(t *testing.T) {
	var unset ast.BinaryOperator
	if unset != ast.BinaryInvalid {
		t.Errorf("zero value = %v, want BinaryInvalid", unset)
	}
	symbols := map[ast.BinaryOperator]string{ast.BinaryInvalid: "invalid"}
	for _, entry := range []struct {
		op     ast.BinaryOperator
		symbol string
	}{
		{ast.BinaryAdd, "+"},
		{ast.BinarySubtract, "-"},
		{ast.BinaryMultiply, "*"},
		{ast.BinaryDivide, "/"},
		{ast.BinaryEqual, "="},
		{ast.BinaryNotEqual, "<>"},
		{ast.BinaryLess, "<"},
		{ast.BinaryLessEqual, "<="},
		{ast.BinaryGreater, ">"},
		{ast.BinaryGreaterEqual, ">="},
		{ast.BinaryAnd, "AND"},
		{ast.BinaryOr, "OR"},
	} {
		if previous, exists := symbols[entry.op]; exists {
			t.Errorf("binary %s shares its kind with %s", entry.symbol, previous)
		}
		symbols[entry.op] = entry.symbol
	}
}
