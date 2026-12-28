package main

import (
	"bytes"
	"fmt"
	"go/format"
	"maps"
	"path/filepath"
	"text/template"
)

// objmodelgenRunObjects is the table of the object types of a run.
var objmodelgenRunObjects = []objmodelgenRunObject{
	{"HashState", "t1-cx-core-cipherstate", "cipherstate", 64},
	{"CommandRun", "t1-cx-library-osprocstate", "osprocstate", 16},
}

// objmodelgenRunFiles returns every generated file of the run objects by path.
func objmodelgenRunFiles(root string) (map[objmodelgenFilePathText][]byte, error) {
	tmpl, err := template.New("objmodelgenrun").Parse(objmodelgenRunTemplates)
	if err != nil {
		return nil, err
	}
	files := map[objmodelgenFilePathText][]byte{}
	for _, objectDefinition := range objmodelgenRunObjects {
		for suffix, templateName := range map[string]objmodelgenTemplateName{"_gid.go": objmodelgenTemplateGid, "_mng.go": objmodelgenTemplateMng, "_mng_test.go": objmodelgenTemplateTest} {
			var buf bytes.Buffer
			buf.WriteString(objmodelgenHeader)
			// text/template finds a field of a struct by its name.
			if err := tmpl.ExecuteTemplate(&buf, string(templateName), objectDefinition); err != nil {
				return nil, err
			}
			source, err := format.Source(buf.Bytes())
			if err != nil {
				return nil, fmt.Errorf("%s %s: %w\n%s", objectDefinition.ObjectTypeName, templateName, err, buf.Bytes())
			}
			fileName := string(objmodelgenFileName(objectDefinition.ObjectTypeName)) + suffix
			files[objmodelgenFilePathText(filepath.Join(root, objectDefinition.ObjectDirectory, fileName))] = source
		}
	}
	return files, nil
}

// objmodelgenFilesOf returns every generated file by path, the managers of
// package ast in dir and those of the run objects below root.
func objmodelgenFilesOf(dir string, root string) (map[objmodelgenFilePathText][]byte, error) {
	files, err := objmodelgenFiles(dir)
	if err != nil {
		return nil, err
	}
	runFiles, err := objmodelgenRunFiles(root)
	if err != nil {
		return nil, err
	}
	maps.Copy(files, runFiles)
	return files, nil
}
