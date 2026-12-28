package declarationextractor

type StructField struct {
	StartOffset     int    // offset with in the file starting from [name]
	SizeBytes       int    // length of entire declaration i.e. '[name] [type]'
	LineSourceIndex int    // line number of declaration
	StructFieldName string // name of variable being declared
}
