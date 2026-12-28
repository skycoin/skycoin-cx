package main

import "strings"

// bindingCallExpression is the Go call of a binding. It is callExpression but
// for time.Parse, which compares an offset or a zone name with the time zone
// of the computer. time.ParseInLocation with UTC gives every computer the
// same result.
func bindingCallExpression(bindings *packageBindings, function functionBinding, arguments []string) string {
	if bindings.BindingsImportPath == "time" && function.FunctionGoCall == "time.Parse" {
		return "time.ParseInLocation(" + strings.Join(arguments, ", ") + ", time.UTC)"
	}
	return callExpression(function, arguments)
}
