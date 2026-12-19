package main

import (
	"go/types"
	"sort"
	"strconv"
	"strings"
)

// functionValueBindingOf binds a Go func input as a CX function value, which
// the handler wraps in a Go func that calls the CX function back
// (skycoin-cx#895). Its inputs and outputs must be numbers or bools, which
// cross as bytes of the CX frame. CX cannot hold a Go func, so a func output
// such as an iter.Seq is not bound, and nor is a func of two or more results.
func functionValueBindingOf(signature *types.Signature, output bool, forms bindingTypeForms) (valueBinding, string) {
	if output {
		return valueBinding{}, "a function output has no CX type, CX cannot hold a Go function"
	}
	if signature.Results().Len() > 1 {
		return valueBinding{}, "a function value of more than one result is not bound yet"
	}
	if signature.Variadic() {
		return valueBinding{}, "a variadic function has no CX type"
	}
	binding := valueBinding{ValueForm: valueFormFunction, ValueSizeBytes: 8}
	for _, side := range []struct {
		tuple  *types.Tuple
		values *[]valueBinding
	}{{signature.Params(), &binding.ValueFunctionInputs}, {signature.Results(), &binding.ValueFunctionOutputs}} {
		for index := 0; index < side.tuple.Len(); index++ {
			boundValue, reason := valueBindingOf(side.tuple.At(index).Type(), false, forms)
			if reason != "" || boundValue.ValueForm != valueFormScalar {
				return valueBinding{}, "a function value takes and gives only numbers and bools"
			}
			*side.values = append(*side.values, boundValue)
		}
	}
	cxInputs, goInputs := functionValueTypes(binding.ValueFunctionInputs)
	cxOutputs, goOutputs := functionValueTypes(binding.ValueFunctionOutputs)
	binding.ValueCXType = "func (" + cxInputs + ") (" + cxOutputs + ")"
	binding.ValueGoType = "func(" + goInputs + ")"
	switch len(binding.ValueFunctionOutputs) {
	case 0:
	case 1:
		binding.ValueGoType += " " + goOutputs
	default:
		binding.ValueGoType += " (" + goOutputs + ")"
	}
	binding.ValueSampleKind = binding.ValueGoType
	if _, found := functionValueSamples[binding.ValueSampleKind]; !found {
		return valueBinding{}, "a function value of type " + binding.ValueGoType + " has no test sample in functionValueSamples"
	}
	return binding, ""
}

// functionValueTypes returns the CX and the Go types of values, separated by
// commas.
func functionValueTypes(values []valueBinding) (string, string) {
	cxTypes := make([]string, len(values))
	goTypes := make([]string, len(values))
	for index, boundValue := range values {
		cxTypes[index] = boundValue.ValueCXType
		goTypes[index] = boundValue.ValueGoType
	}
	return strings.Join(cxTypes, ", "), strings.Join(goTypes, ", ")
}

// functionValueClosure is the Go func the handler passes for the function
// value input variableName, which calls the CX function back. A result reads
// as zero after a runtime error.
func functionValueClosure(boundValue valueBinding, variableName string) string {
	var text strings.Builder
	parameters := make([]string, len(boundValue.ValueFunctionInputs))
	arguments := make([]string, len(boundValue.ValueFunctionInputs))
	for index, input := range boundValue.ValueFunctionInputs {
		parameterName := "parameter" + strconv.Itoa(index)
		parameters[index] = parameterName + " " + input.ValueGoType
		arguments[index] = ", functionValueArgument(valuetypes." + input.ValueAccessor + "Write, " + strconv.Itoa(input.ValueSizeBytes) + ", " + conversion(input.ValueAccessorGoType, input.ValueGoType, parameterName) + ")"
	}
	_, goOutputs := functionValueTypes(boundValue.ValueFunctionOutputs)
	if len(boundValue.ValueFunctionOutputs) > 1 {
		goOutputs = "(" + goOutputs + ")"
	}
	text.WriteString("func(" + strings.Join(parameters, ", ") + ") " + goOutputs + " {\n")
	call := "functionValueCall(prgrm, " + variableName + strings.Join(arguments, "") + ")"
	if len(boundValue.ValueFunctionOutputs) == 0 {
		text.WriteString("\t\t" + call + "\n\t}")
		return text.String()
	}
	text.WriteString("\t\tresults := " + call + "\n")
	results := make([]string, len(boundValue.ValueFunctionOutputs))
	for index, functionOutput := range boundValue.ValueFunctionOutputs {
		results[index] = conversion(functionOutput.ValueGoType, functionOutput.ValueAccessorGoType, "valuetypes."+functionOutput.ValueAccessor+"Read(results.functionValueResult(), 0)")
	}
	text.WriteString("\t\treturn " + strings.Join(results, ", ") + "\n\t}")
	return text.String()
}

// functionValueSample is the function the test passes for a function value
// of one Go type, defined in the CX test and in the Go oracle.
type functionValueSample struct {
	SampleName       string
	SampleCXFunction string
	SampleGoFunction string
}

// functionValueSamples are the sample functions by Go type, the sample kind
// of a function value.
var functionValueSamples = map[string]functionValueSample{
	"func(rune) bool": {"sampleRuneBelowLowercase", "(r i32) (out bool) {\n\tout = r < 97\n}", "(r rune) bool {\n\treturn r < 97\n}"},
	"func(rune) rune": {"sampleRuneIncrement", "(r i32) (out i32) {\n\tout = r + 1\n}", "(r rune) rune {\n\treturn r + 1\n}"},
	"func(int) bool":  {"sampleIndexAtLeastTwo", "(i i32) (out bool) {\n\tout = i >= 2\n}", "(i int) bool {\n\treturn i >= 2\n}"},
	"func(int) int":   {"sampleIndexCompareTwo", "(i i32) (out i32) {\n\tout = 2 - i\n}", "(i int) int {\n\treturn 2 - i\n}"},
}

// functionValueSamplesText defines the sample functions that the function
// value inputs of bindings take, in CX when cx is set and in Go otherwise.
func functionValueSamplesText(bindings *packageBindings, cx bool) string {
	var kinds []string
	for _, function := range bindings.BindingsFunctions {
		for _, boundValue := range function.FunctionInputs {
			if boundValue.ValueForm == valueFormFunction && !stringListed(kinds, boundValue.ValueSampleKind) {
				kinds = append(kinds, boundValue.ValueSampleKind)
			}
		}
	}
	sort.Strings(kinds)
	var text strings.Builder
	for _, kind := range kinds {
		sample := functionValueSamples[kind]
		body := sample.SampleGoFunction
		if cx {
			body = sample.SampleCXFunction
		}
		text.WriteString("\nfunc " + sample.SampleName + body + "\n")
	}
	return text.String()
}

// functionValueTaken reports whether a function of bindings takes a function
// value, whose handler writes and reads its values with valuetypes.
func functionValueTaken(bindings *packageBindings) bool {
	for _, function := range bindings.BindingsFunctions {
		for _, boundValue := range function.FunctionInputs {
			if boundValue.ValueForm == valueFormFunction {
				return true
			}
		}
	}
	return false
}
