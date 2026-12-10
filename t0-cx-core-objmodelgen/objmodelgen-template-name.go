package main

// objmodelgenTemplateName names one template of objmodelgenTemplates.
type objmodelgenTemplateName string

// The templates of objmodelgenTemplates, one for each generated file.
const (
	objmodelgenTemplateGid  objmodelgenTemplateName = "gid"
	objmodelgenTemplateMng  objmodelgenTemplateName = "mng"
	objmodelgenTemplateTest objmodelgenTemplateName = "test"
)
