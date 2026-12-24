// 本文件实现 gooq 行模型生成：普通结构体带 json/orm 标签，写入记录使用 Property[T]。

package gen

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/gogf/gf/v2/text/gstr"

	"github.com/lanceadd/gooq/cmd/gooq-gen/internal/mlog"
	"github.com/lanceadd/gooq/db"
)

const dirPathModel = "model"

func generateModel(ctx context.Context, database *db.DB, specs []tableSpec, dirPath string) {
	for _, spec := range specs {
		generateModelSingle(ctx, database, spec, dirPath)
	}
}

func generateModelSingle(ctx context.Context, database *db.DB, spec tableSpec, dirPath string) {
	columns, err := database.TableFields(ctx, spec.Physical)
	if err != nil {
		mlog.Fatalf(`fetching tables fields failed for table "%s": %+v`, spec.Physical, err)
	}
	fileName := formatFileName(spec.Logical, "")
	modelContent, recordContent, err := generateModelContent(spec.Logical, dirPath, columns)
	if err != nil {
		mlog.Fatalf(`generating gooq model content failed for table "%s": %+v`, spec.Logical, err)
	}
	writeGenerated(filepath.Join(dirPath, fileName+".model"+generatedFileSuffix), modelContent)
	writeGenerated(filepath.Join(dirPath, fileName+".record"+generatedFileSuffix), recordContent)
}

func generateModelContent(tableName, dirPath string, columns []db.Column) (string, string, error) {
	baseName := formatFieldName(tableName, FieldNameCaseCamel)
	usedNames := map[string]string{}
	fields := make([]ModelField, 0, len(columns))
	for _, field := range columns {
		goName, err := goFieldName(field.Name, nil, usedNames)
		if err != nil {
			return "", "", err
		}
		fields = append(fields, ModelField{
			Column:   field.Name,
			GoName:   goName,
			Nullable: field.Nullable && !field.Primary,
		})
	}
	conflicts := recordConflicts(fields)
	for _, field := range fields {
		if decl, ok := conflicts[field.GoName]; ok {
			return "", "", fmt.Errorf("gooq: column %q conflicts with %s", field.Column, decl)
		}
	}
	var (
		modelImports  []string
		recordImports []string
		hasStdTime    bool
		hasUUID       bool
	)
	for i, field := range columns {
		goType := tableFieldTypes(field, &hasStdTime, &hasUUID)
		fieldType := goType
		if fields[i].Nullable {
			fieldType = "*" + goType
		}
		jsonName := modelJSONName(field.Name)
		fields[i].GoType = goType
		fields[i].FieldType = fieldType
		fields[i].JSONName = jsonName
		fields[i].Tag = fmt.Sprintf("`json:%q orm:%q`", jsonName, field.Name)
	}
	if hasStdTime {
		modelImports = append(modelImports, "time")
		recordImports = append(recordImports, "time")
	}
	if hasUUID {
		modelImports = append(modelImports, "github.com/google/uuid")
		recordImports = append(recordImports, "github.com/google/uuid")
	}
	recordImports = append(recordImports, gooqImportPath)
	data := ModelData{
		Package:    filepath.Base(dirPath),
		GooqImport: gooqImportPath,
		TableName:  tableName,
		ModelType:  baseName + "Model",
		RecordType: baseName + "Record",
		Fields:     fields,
	}
	data.Imports = modelImports
	modelContent, err := renderTemplate(tplFileModel, data)
	if err != nil {
		return "", "", err
	}
	data.Imports = recordImports
	recordContent, err := renderTemplate(tplFileRecord, data)
	if err != nil {
		return "", "", err
	}
	return modelContent, recordContent, nil
}

func modelJSONName(column string) string {
	if isAllUpper(column) {
		column = strings.ToLower(column)
	}
	return gstr.CaseCamelLower(column)
}
