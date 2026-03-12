package native

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/ivanmolinarebolledo/mirash/eval"
)

var valJsonNull = &eval.ConVal{Name: "JsonNull", Arity: 0}

func jsonBool(b bool) eval.Value {
	name := "False"
	if b {
		name = "True"
	}
	return &eval.ConVal{Name: "JsonBool", Args: []eval.Value{&eval.ConVal{Name: name, Arity: 0}}, Arity: 1}
}

func jsonNum(n float64) eval.Value {
	return &eval.ConVal{Name: "JsonNum", Args: []eval.Value{&eval.NumVal{N: n}}, Arity: 1}
}

func jsonStr(s string) eval.Value {
	return &eval.ConVal{Name: "JsonStr", Args: []eval.Value{&eval.StrVal{S: s}}, Arity: 1}
}

func jsonArr(elems []eval.Value) eval.Value {
	return &eval.ConVal{Name: "JsonArr", Args: []eval.Value{BuildList(elems)}, Arity: 1}
}

func jsonObj(pairs []eval.Value) eval.Value {
	return &eval.ConVal{Name: "JsonObj", Args: []eval.Value{BuildList(pairs)}, Arity: 1}
}

// goToJson converts a Go interface{} (from encoding/json) to a Mirash Json value.
func goToJson(v interface{}) eval.Value {
	if v == nil {
		return valJsonNull
	}
	switch val := v.(type) {
	case bool:
		return jsonBool(val)
	case float64:
		return jsonNum(val)
	case string:
		return jsonStr(val)
	case []interface{}:
		elems := make([]eval.Value, len(val))
		for i, e := range val {
			elems[i] = goToJson(e)
		}
		return jsonArr(elems)
	case map[string]interface{}:
		pairs := make([]eval.Value, 0, len(val))
		for k, v := range val {
			pair := BuildList([]eval.Value{&eval.StrVal{S: k}, goToJson(v)})
			pairs = append(pairs, pair)
		}
		return jsonObj(pairs)
	default:
		return valJsonNull
	}
}

// showJsonVal serializes a Mirash Json value to a JSON string.
func showJsonVal(v eval.Value) string {
	// Handle raw values (e.g. from jsonGetNum, jsonGetStr)
	switch raw := v.(type) {
	case *eval.NumVal:
		return raw.String()
	case *eval.StrVal:
		b, _ := json.Marshal(raw.S)
		return string(b)
	}
	cv, ok := v.(*eval.ConVal)
	if !ok {
		return "null"
	}
	switch cv.Name {
	case "JsonNull":
		return "null"
	case "JsonBool":
		if len(cv.Args) > 0 {
			if bc, ok := cv.Args[0].(*eval.ConVal); ok && bc.Name == "True" {
				return "true"
			}
		}
		return "false"
	case "JsonNum":
		if len(cv.Args) > 0 {
			return cv.Args[0].String()
		}
		return "0"
	case "JsonStr":
		if len(cv.Args) > 0 {
			b, _ := json.Marshal(AsStr(cv.Args[0]))
			return string(b)
		}
		return `""`
	case "JsonArr":
		if len(cv.Args) > 0 {
			elems := CollectList(cv.Args[0])
			parts := make([]string, len(elems))
			for i, e := range elems {
				parts[i] = showJsonVal(e)
			}
			return "[" + strings.Join(parts, ", ") + "]"
		}
		return "[]"
	case "JsonObj":
		if len(cv.Args) > 0 {
			pairs := CollectList(cv.Args[0])
			parts := make([]string, 0, len(pairs))
			for _, p := range pairs {
				pElems := CollectList(p)
				if len(pElems) >= 2 {
					kb, _ := json.Marshal(AsStr(pElems[0]))
					parts = append(parts, string(kb)+": "+showJsonVal(pElems[1]))
				}
			}
			return "{" + strings.Join(parts, ", ") + "}"
		}
		return "{}"
	default:
		return "null"
	}
}

// lookupJsonPair finds a key in a JsonObj's association list.
func lookupJsonPair(key string, pairs eval.Value) eval.Value {
	for _, pair := range CollectList(pairs) {
		elems := CollectList(pair)
		if len(elems) >= 2 && AsStr(elems[0]) == key {
			return elems[1]
		}
	}
	return valJsonNull
}

// RegisterJson registers the Core.Data.Json native module.
func RegisterJson(env *eval.Env) {
	// Data constructors
	RegCon(env, "JsonNull", 0)
	RegCon(env, "JsonBool", 1)
	RegCon(env, "JsonNum", 1)
	RegCon(env, "JsonStr", 1)
	RegCon(env, "JsonArr", 1)
	RegCon(env, "JsonObj", 1)
	RegCon(env, "Ok", 2)
	RegCon(env, "Err", 1)

	Reg(env, "jsonOfStr", 1, func(args []eval.Value) (eval.Value, error) {
		s := AsStr(args[0])
		var raw interface{}
		if err := json.Unmarshal([]byte(s), &raw); err != nil {
			return nil, fmt.Errorf("jsonOfStr: %w", err)
		}
		return goToJson(raw), nil
	})

	Reg(env, "jsonGet", 2, func(args []eval.Value) (eval.Value, error) {
		key := AsStr(args[0])
		cv, ok := args[1].(*eval.ConVal)
		if !ok || cv.Name != "JsonObj" || len(cv.Args) == 0 {
			return valJsonNull, nil
		}
		return lookupJsonPair(key, cv.Args[0]), nil
	})

	Reg(env, "jsonGetStr", 2, func(args []eval.Value) (eval.Value, error) {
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

	Reg(env, "jsonGetNum", 2, func(args []eval.Value) (eval.Value, error) {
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

	Reg(env, "jsonGetArr", 2, func(args []eval.Value) (eval.Value, error) {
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

	// jsonIndex : Num -> Json -> Json
	Reg(env, "jsonIndex", 2, func(args []eval.Value) (eval.Value, error) {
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

	Reg(env, "showJson", 1, func(args []eval.Value) (eval.Value, error) {
		return &eval.StrVal{S: showJsonVal(args[0])}, nil
	})
}
