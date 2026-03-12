package eval

import (
	"testing"

	"github.com/ivanmolinarebolledo/mirash/ast"
)

func TestRegisterDataDeclPositional(t *testing.T) {
	env := Prelude()
	decl := &ast.DataDecl{
		Constructors: []ast.DataCon{
			{Name: "Pair", Arity: 2},
			{Name: "Unit", Arity: 0},
		},
	}
	RegisterDataDecl(env, decl)

	// Unit should be a zero-arity constructor
	thunk, ok := env.Lookup("Unit")
	if !ok {
		t.Fatal("Unit not registered")
	}
	val, err := Force(thunk)
	if err != nil {
		t.Fatal(err)
	}
	cv, ok := val.(*ConVal)
	if !ok || cv.Name != "Unit" || cv.Arity != 0 {
		t.Fatalf("expected Unit constructor, got %v", val)
	}

	// Pair should be a 2-arity builtin constructor
	thunk, ok = env.Lookup("Pair")
	if !ok {
		t.Fatal("Pair not registered")
	}
	val, err = Force(thunk)
	if err != nil {
		t.Fatal(err)
	}
	bv, ok := val.(*BuiltinVal)
	if !ok || bv.Name != "Pair" || bv.Arity != 2 {
		t.Fatalf("expected Pair builtin with arity 2, got %v", val)
	}

	// Apply Pair to two args
	result, err := bv.Apply(&NumVal{N: 1})
	if err != nil {
		t.Fatal(err)
	}
	result, err = result.(*BuiltinVal).Apply(&NumVal{N: 2})
	if err != nil {
		t.Fatal(err)
	}
	pair := result.(*ConVal)
	if pair.Name != "Pair" || len(pair.Args) != 2 {
		t.Fatalf("expected Pair with 2 args, got %v", result)
	}
}

func TestRegisterDataDeclRecord(t *testing.T) {
	env := Prelude()
	decl := &ast.DataDecl{
		Constructors: []ast.DataCon{
			{Name: "Point", Fields: []string{"x", "y"}},
		},
	}
	RegisterDataDecl(env, decl)

	thunk, ok := env.Lookup("Point")
	if !ok {
		t.Fatal("Point not registered")
	}
	val, err := Force(thunk)
	if err != nil {
		t.Fatal(err)
	}

	bv := val.(*BuiltinVal)
	r1, err := bv.Apply(&NumVal{N: 3})
	if err != nil {
		t.Fatal(err)
	}
	r2, err := r1.(*BuiltinVal).Apply(&NumVal{N: 4})
	if err != nil {
		t.Fatal(err)
	}

	rec := r2.(*RecVal)
	if rec.ConName != "Point" {
		t.Fatalf("expected Point record, got %s", rec.ConName)
	}
	if rec.Fields["x"].(*NumVal).N != 3 || rec.Fields["y"].(*NumVal).N != 4 {
		t.Fatalf("wrong field values: %v", rec.Fields)
	}
}

func TestClassInstanceDispatch(t *testing.T) {
	env := Prelude()
	topEnv := NewTopEnv(env)

	// Register class: class show 1
	topEnv.RegisterClassDecl(&ast.ClassDecl{Name: "myShow", Arity: 1})

	// Register instance for Number
	topEnv.RegisterInstanceDecl(&ast.InstanceDecl{
		ClassName:   "myShow",
		DispatchTag: "Number",
		Defs: []ast.Def{
			{
				Name:   "myShow",
				Params: []ast.Pat{&ast.PatVar{Name: "x"}},
				Body: app(v("show"), v("x")),
			},
		},
	})

	// Register instance for String (identity)
	topEnv.RegisterInstanceDecl(&ast.InstanceDecl{
		ClassName:   "myShow",
		DispatchTag: "String",
		Defs: []ast.Def{
			{
				Name:   "myShow",
				Params: []ast.Pat{&ast.PatVar{Name: "x"}},
				Body:   v("x"),
			},
		},
	})

	// Test dispatch on Number
	result, err := Eval(topEnv.Env, app(v("myShow"), num(42)))
	if err != nil {
		t.Fatalf("dispatch on Number failed: %v", err)
	}
	sv, ok := result.(*StrVal)
	if !ok || sv.S != "42" {
		t.Fatalf("expected \"42\", got %v", result)
	}

	// Test dispatch on String
	result, err = Eval(topEnv.Env, app(v("myShow"), str("hello")))
	if err != nil {
		t.Fatalf("dispatch on String failed: %v", err)
	}
	sv, ok = result.(*StrVal)
	if !ok || sv.S != "hello" {
		t.Fatalf("expected \"hello\", got %v", result)
	}
}

func TestDispatchTagOf(t *testing.T) {
	tests := []struct {
		val  Value
		want string
	}{
		{&NumVal{N: 1}, "Number"},
		{&StrVal{S: "hi"}, "String"},
		{&RecVal{Fields: map[string]Value{}}, "Record"},
		{&ConVal{Name: "Cons", Args: []Value{}, Arity: 2}, "List"},
		{&ConVal{Name: "Nil", Arity: 0}, "List"},
		{&ConVal{Name: "Just", Args: []Value{&NumVal{N: 1}}, Arity: 1}, "Just"},
		{&ConVal{Name: "True", Arity: 0}, "True"},
	}
	for _, tt := range tests {
		got := dispatchTagOf(tt.val)
		if got != tt.want {
			t.Errorf("dispatchTagOf(%v) = %s, want %s", tt.val, got, tt.want)
		}
	}
}
