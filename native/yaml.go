package native

import (
	"fmt"
	"strings"

	"github.com/ivanmolinarebolledo/mirash/eval"
	"gopkg.in/yaml.v3"
)

// goToYamlVal converts a Go interface{} (from yaml.Unmarshal) to a Mirash Json value.
// YAML values map to the same ADT as JSON (JsonNull, JsonBool, JsonNum, JsonStr, JsonArr, JsonObj).
func goToYamlVal(v interface{}) eval.Value {
	if v == nil {
		return valJsonNull
	}
	switch val := v.(type) {
	case bool:
		return jsonBool(val)
	case int:
		return jsonNum(float64(val))
	case int64:
		return jsonNum(float64(val))
	case float64:
		return jsonNum(val)
	case string:
		return jsonStr(val)
	case []interface{}:
		elems := make([]eval.Value, len(val))
		for i, e := range val {
			elems[i] = goToYamlVal(e)
		}
		return jsonArr(elems)
	case map[string]interface{}:
		pairs := make([]eval.Value, 0, len(val))
		for k, v := range val {
			pair := BuildList([]eval.Value{&eval.StrVal{S: k}, goToYamlVal(v)})
			pairs = append(pairs, pair)
		}
		return jsonObj(pairs)
	default:
		return jsonStr(fmt.Sprintf("%v", val))
	}
}

// yamlValToGo converts a Mirash Json value to a Go interface{} for YAML marshaling.
func yamlValToGo(v eval.Value) interface{} {
	cv, ok := v.(*eval.ConVal)
	if !ok {
		return nil
	}
	switch cv.Name {
	case "JsonNull":
		return nil
	case "JsonBool":
		if len(cv.Args) > 0 {
			if bc, ok := cv.Args[0].(*eval.ConVal); ok {
				return bc.Name == "True"
			}
		}
		return false
	case "JsonNum":
		if len(cv.Args) > 0 {
			if nv, ok := cv.Args[0].(*eval.NumVal); ok {
				return nv.N
			}
		}
		return 0
	case "JsonStr":
		if len(cv.Args) > 0 {
			return AsStr(cv.Args[0])
		}
		return ""
	case "JsonArr":
		if len(cv.Args) > 0 {
			elems := CollectList(cv.Args[0])
			result := make([]interface{}, len(elems))
			for i, e := range elems {
				result[i] = yamlValToGo(e)
			}
			return result
		}
		return []interface{}{}
	case "JsonObj":
		if len(cv.Args) > 0 {
			pairs := CollectList(cv.Args[0])
			result := make(map[string]interface{}, len(pairs))
			for _, p := range pairs {
				pElems := CollectList(p)
				if len(pElems) >= 2 {
					result[AsStr(pElems[0])] = yamlValToGo(pElems[1])
				}
			}
			return result
		}
		return map[string]interface{}{}
	default:
		return nil
	}
}

// RegisterYaml registers the Core.Data.Yaml native module.
func RegisterYaml(env *eval.Env) {
	// Reuse the Json ADT constructors
	RegCon(env, "JsonNull", 0)
	RegCon(env, "JsonBool", 1)
	RegCon(env, "JsonNum", 1)
	RegCon(env, "JsonStr", 1)
	RegCon(env, "JsonArr", 1)
	RegCon(env, "JsonObj", 1)

	// yamlOfStr : String -> Json
	Reg(env, "yamlOfStr", 1, func(args []eval.Value) (eval.Value, error) {
		s := AsStr(args[0])
		var raw interface{}
		if err := yaml.Unmarshal([]byte(s), &raw); err != nil {
			return nil, fmt.Errorf("yamlOfStr: %w", err)
		}
		return goToYamlVal(raw), nil
	})

	// yamlGet : String -> Json -> Json
	Reg(env, "yamlGet", 2, func(args []eval.Value) (eval.Value, error) {
		key := AsStr(args[0])
		cv, ok := args[1].(*eval.ConVal)
		if !ok || cv.Name != "JsonObj" || len(cv.Args) == 0 {
			return valJsonNull, nil
		}
		return lookupJsonPair(key, cv.Args[0]), nil
	})

	// yamlGetStr : String -> Json -> String
	Reg(env, "yamlGetStr", 2, func(args []eval.Value) (eval.Value, error) {
		key := AsStr(args[0])
		cv, ok := args[1].(*eval.ConVal)
		if !ok || cv.Name != "JsonObj" || len(cv.Args) == 0 {
			return &eval.StrVal{S: ""}, nil
		}
		val := lookupJsonPair(key, cv.Args[0])
		if sv, ok := val.(*eval.ConVal); ok && sv.Name == "JsonStr" && len(sv.Args) > 0 {
			return sv.Args[0], nil
		}
		return &eval.StrVal{S: ""}, nil
	})

	// yamlGetNum : String -> Json -> Num
	Reg(env, "yamlGetNum", 2, func(args []eval.Value) (eval.Value, error) {
		key := AsStr(args[0])
		cv, ok := args[1].(*eval.ConVal)
		if !ok || cv.Name != "JsonObj" || len(cv.Args) == 0 {
			return &eval.NumVal{N: 0}, nil
		}
		val := lookupJsonPair(key, cv.Args[0])
		if nv, ok := val.(*eval.ConVal); ok && nv.Name == "JsonNum" && len(nv.Args) > 0 {
			return nv.Args[0], nil
		}
		return &eval.NumVal{N: 0}, nil
	})

	// yamlGetArr : String -> Json -> [Json]
	Reg(env, "yamlGetArr", 2, func(args []eval.Value) (eval.Value, error) {
		key := AsStr(args[0])
		cv, ok := args[1].(*eval.ConVal)
		if !ok || cv.Name != "JsonObj" || len(cv.Args) == 0 {
			return ValNil, nil
		}
		val := lookupJsonPair(key, cv.Args[0])
		if av, ok := val.(*eval.ConVal); ok && av.Name == "JsonArr" && len(av.Args) > 0 {
			return av.Args[0], nil
		}
		return ValNil, nil
	})

	// yamlIndex : Num -> Json -> Json
	Reg(env, "yamlIndex", 2, func(args []eval.Value) (eval.Value, error) {
		idx := int(AsNum(args[0]))
		cv, ok := args[1].(*eval.ConVal)
		if !ok || cv.Name != "JsonArr" || len(cv.Args) == 0 {
			return valJsonNull, nil
		}
		elems := CollectList(cv.Args[0])
		if idx < 0 || idx >= len(elems) {
			return valJsonNull, nil
		}
		return elems[idx], nil
	})

	// showYaml : Json -> String
	Reg(env, "showYaml", 1, func(args []eval.Value) (eval.Value, error) {
		goVal := yamlValToGo(args[0])
		out, err := yaml.Marshal(goVal)
		if err != nil {
			return nil, fmt.Errorf("showYaml: %w", err)
		}
		return &eval.StrVal{S: strings.TrimRight(string(out), "\n")}, nil
	})
}
