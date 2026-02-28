package main

import (
	"bytes"
	"crypto/rand"
	"encoding/base32"
	"flag"
	"fmt"
	"github.com/inkeliz/pbparser"
	"go/format"
	"io"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"text/template"
)

var (
	input, output string
)

func init() {
	flag.StringVar(&input, "i", "", "input dir")
	flag.StringVar(&output, "o", "", "output dir")
}

type Validation struct {
	Field           string
	Func            map[string]string
	Error           string
	IsEnum          bool
	IsInnerMessage  bool
	IsRepeat        bool
	IsOptional      bool
	OptionalDefault string
	VarName         string
}

type Fix struct {
	Field string
	Func  map[string]string
}

type Results struct {
	Results  []Result
	NoImport bool
	Name     string
}

type Result struct {
	Name       string
	Validation []Validation
	Fix        []Fix
}

func main() {
	flag.Parse()
	if input == "" || output == "" {
		panic("error input/output")
	}

	var includeDir []byte
	if runtime.GOOS == "windows" {
		includeDir, _ = exec.Command("where.exe", "protoc").CombinedOutput()
	} else {
		includeDir, _ = exec.Command("which", "protoc").CombinedOutput()
	}

	var inputDir string
	inputDir, _ = filepath.Abs(input)

	impProvider := pbImportProvider{
		dir: []string{filepath.Dir(inputDir)},
	}
	
	paths := bytes.Split(includeDir, []byte("\n"))
	for _, p := range paths {
		impProvider.dir = append(impProvider.dir, filepath.Join(filepath.Dir(string(p)), "../include"))
	}

	m, err := filepath.Glob(input)
	if err != nil {
		panic(err)
	}

	wait := sync.WaitGroup{}
	wait.Add(len(m))
	for _, v := range m {
		go func(v string) {
			defer wait.Done()

			r := parseProto(v, &impProvider)
			if r == nil {
				return
			}
			r.CreateFile()
		}(v)
	}
	wait.Wait()
}

func parseProto(v string, importProvider pbparser.ImportModuleProvider) *Results {
	file, err := os.Open(v)
	if err != nil {
		panic(err)
	}

	pb, err := pbparser.Parse(file, importProvider)
	if err != nil {
		fmt.Println(err)
	}

	if len(pb.Messages) == 0 {
		return nil
	}

	data := &Results{
		Results:  make([]Result, 0, 1024),
		NoImport: false,
		Name:     strings.TrimSuffix(filepath.Base(v), ".proto"),
	}

	for _, v := range pb.Messages {
		result := Result{
			Name: v.Name,
			Validation: make([]Validation, 0),
		}

		for _, f := range v.Fields {
			if strings.Contains(f.Name, "_") {
				nextUp := false
				name := []rune(f.Name)
				for i, k := range name {
					if nextUp {
						name[i] = rune(strings.ToUpper(string(k))[0])
						nextUp = false
					}
					if k == '_' {
						nextUp = true
					}
				}
				f.Name = strings.Replace(string(name), "_", "", -1)
			}

			validation := Validation{
				Field: f.Name,
			}
			fix := Fix{
				Field: f.Name,
			}

			if f.Type.Category() == pbparser.NamedDataTypeCategory {
				for _, enum := range pb.Enums {
					if enum.QualifiedName == f.Type.Name() {
						fmt.Println("xxxxxxxxxxx")
						validation.IsEnum = true
						break
					}
				}
				for _, message := range pb.Messages {
					if message.Name == f.Type.Name() {
						validation.IsInnerMessage = true
					}
				}
			}

			for _, opt := range f.Options {
				switch opt.Name {
				case "valid":
					validation.Func = parseOption(strings.NewReader(opt.Value))
				case "fix":
					fix.Func = parseOption(strings.NewReader(opt.Value))
				case "error":
					validation.Error = opt.Value
				case "optional":
					if f.Type.Category() != pbparser.ScalarDataTypeCategory && !validation.IsInnerMessage {
						panic(fmt.Errorf("impossible to set optional %s", f.Type.Category()))
					}
					validation.IsOptional = true
					switch f.Type.Name() {
					case "bytes":
						validation.OptionalDefault = `nil`
					case "string":
						validation.OptionalDefault = `""`
					case "bool":
						validation.OptionalDefault = `false`
					default:
						validation.OptionalDefault = `0`
					}
				}
			}

			if f.Label == "repeated" {
				validation.IsRepeat = true
				if validation.IsOptional {
					panic("invalid optional on repeat")
				}
			}

			if len(validation.Func) > 0 || validation.IsInnerMessage {
				result.Validation = append(result.Validation, validation)
			}
			if len(fix.Func) > 0 {
				result.Fix = append(result.Fix, fix)
			}
		}
		data.Results = append(data.Results, result)
	}

	if len(data.Results) <= 0 {
		return nil
	}

	return data
}

func parseOption(r *strings.Reader) map[string]string {
	var (
		funcMap                   = make(map[string]string)
		code                      = make([]byte, 5)
		isIgnore, isString, isEnd bool
		text                      strings.Builder
	)

	for {
		v, _, err := r.ReadRune()
		if err != nil {
			isEnd = true
		}

		switch {
		case (!isIgnore && v == ',') || isEnd:
			rand.Read(code)
			f := strings.TrimSpace(text.String())
			fname := f[:strings.Index(f, "(")]
			funcMap[base32.StdEncoding.EncodeToString(code)+"_"+fname] = f
			text.Reset()
		case v == '"':
			isString = !isString
			text.WriteRune(v)
		case v == '(':
			isIgnore = true
			text.WriteRune(v)
		case !isString && v == ')':
			isIgnore = false
			text.WriteRune(v)
		default:
			text.WriteRune(v)
		}

		if isEnd {
			break
		}
	}

	return funcMap
}

func (r *Results) CreateFile() {
	var found int
	for _, d := range r.Results {
		found += len(d.Fix)
		found += len(d.Validation)
	}

	if found == 0 {
		r.NoImport = true
	}

	template, err := template.New("file").Funcs(map[string]interface{}{
		"ToLower": strings.ToLower,
		"Title":   strings.Title,
		"ToUpper": strings.ToUpper,
	}).Parse(`package common

import (
    "fmt"
    {{if eq .NoImport false}}
	"github.com/inkeliz/protovalid"
    {{end}}
)

{{range $d := .Results}}

var ({{range $v := .Validation}}{{range $code, $f := $v.Func}}
	_{{Title $d.Name}}_{{$code}} = protovalid.{{$f}}{{end}}{{end}}
{{range $v := .Fix}}{{range $code, $f := $v.Func}}
	_{{Title $d.Name}}_{{$code}} = protovalid.{{$f}}{{end}}{{end}}
)

func (x *{{Title $d.Name}}) Validate() error {
	if x == nil {
		return fmt.Errorf("impossible to validate null value")
	}
	{{range $v := .Validation}}

		{{if $v.IsRepeat}}
			for _, _{{Title $v.Field}} := range x.{{Title $v.Field}} { 
		{{else}}
        	_{{Title $v.Field}} := {{if $v.IsEnum}}protovalid.Enum(x.{{Title $v.Field}}){{else}}x.{{Title $v.Field}}{{end}}
		{{end}}

			{{range $code, $f := $v.Func}}
				if {{if $v.IsOptional}}x.{{Title $v.Field}} != {{$v.OptionalDefault}} && {{end}} !_{{Title $d.Name}}_{{$code}}.Valid(_{{Title $v.Field}}) {
					return {{$v.Error}}
				}
			{{end}}
			{{if $v.IsInnerMessage}}
				{{if $v.IsOptional}}
					if _{{Title $v.Field}} != nil {
				{{end}}
				if err := protovalid.Validate(_{{Title $v.Field}}); err != nil {
					return err
				}
				{{if $v.IsOptional}}
					}
				{{end}}
			{{end}}

		{{if $v.IsRepeat}}
			}
		{{end}}

	{{end}}
return nil
}

func (x *{{Title $d.Name}}) Fix() {
	{{range $v := .Fix}}{{range $code, $f := $v.Func}}x.{{Title $v.Field}} = _{{Title $d.Name}}_{{$code}}.Fix(x.{{Title $v.Field}})
{{end}}{{end}}	}
{{end}}
`)

	f := bytes.NewBuffer(nil)
	if err := template.Execute(f, r); err != nil {
		panic(err)
	}

	outFormatted, err := format.Source(f.Bytes())
	if err != nil {
		panic(err)
	}

	if err = ioutil.WriteFile(filepath.Join(output, r.Name+".valid.go"), outFormatted, 0755); err != nil {
		panic(err)
	}
}

type pbImportProvider struct {
	dir []string
}

func (p *pbImportProvider) Provide(module string) (r io.Reader, err error) {
	var raw []byte
	for _, dir := range p.dir {
		raw, err = ioutil.ReadFile(filepath.Join(dir, module))
		if err == nil {
			r = strings.NewReader(string(raw[:]))
			break
		}
	}

	if r == nil {
		return strings.NewReader(""), nil
	}

	return r, nil
}
