package ast

import (
	"reflect"
	"strings"
	"sync"
)

// TypeArgs is an interned list of type arguments: equal lists are the same
// pointer, so types holding them stay comparable with ==.
type TypeArgs struct {
	list []Type
	key  string
}

var (
	internedMutex sync.Mutex
	interned      = map[string]*TypeArgs{}
)

// InternTypeArgs returns the shared TypeArgs for list (nil for none).
func InternTypeArgs(list []Type) *TypeArgs {
	if len(list) == 0 {
		return nil
	}

	names := make([]string, len(list))
	for i, t := range list {
		names[i] = t.String()
	}
	key := "<" + strings.Join(names, ", ") + ">"

	internedMutex.Lock()
	defer internedMutex.Unlock()

	if existing, ok := interned[key]; ok {
		return existing
	}

	args := &TypeArgs{list: append([]Type{}, list...), key: key}
	interned[key] = args
	return args
}

// List returns the arguments (nil for none).
func (a *TypeArgs) List() []Type {
	if a == nil {
		return nil
	}
	return a.list
}

// String formats the arguments as `<i32, string>` ("" for none).
func (a *TypeArgs) String() string {
	if a == nil {
		return ""
	}
	return a.key
}

// Substitution maps type parameter names to types.
type Substitution map[string]Type

// Apply replaces type parameters inside t.
func (s Substitution) Apply(t Type) Type {
	switch t := t.(type) {
	case nil:
		return nil
	case StructType:
		if replacement, ok := s[t.Name]; ok && t.Args == nil {
			return replacement
		}
		if t.Args == nil {
			return t
		}
		args := make([]Type, len(t.Args.List()))
		for i, arg := range t.Args.List() {
			args[i] = s.Apply(arg)
		}
		return StructType{Name: t.Name, Args: InternTypeArgs(args)}
	case PointerType:
		return NewPointer(s.Apply(t.Inner))
	case ArrayType:
		return ArrayType{Element: s.Apply(t.Element), Length: t.Length}
	case SliceType:
		return SliceType{Element: s.Apply(t.Element)}
	case FunctionType:
		args := make([]Type, len(t.Arguments))
		for i, arg := range t.Arguments {
			args[i] = s.Apply(arg)
		}
		return NewFunctionType(args, s.Apply(t.ReturnType))
	}

	return t
}

var typeInterface = reflect.TypeOf((*Type)(nil)).Elem()

// Instantiate deep-copies node (a generic declaration) with the type
// parameters replaced, producing an independent tree.
func Instantiate[T any](node T, substitution Substitution) T {
	value := reflect.ValueOf(node)
	return clone(value, substitution).Interface().(T)
}

func clone(value reflect.Value, substitution Substitution) reflect.Value {
	switch value.Kind() {
	case reflect.Pointer:
		if value.IsNil() {
			return value
		}
		copied := reflect.New(value.Elem().Type())
		copied.Elem().Set(clone(value.Elem(), substitution))
		return copied
	case reflect.Interface:
		if value.IsNil() {
			return value
		}
		if value.Type() == typeInterface {
			return reflect.ValueOf(substitution.Apply(value.Interface().(Type)))
		}
		inner := clone(value.Elem(), substitution)
		result := reflect.New(value.Type()).Elem()
		result.Set(inner)
		return result
	case reflect.Slice:
		if value.IsNil() {
			return value
		}
		copied := reflect.MakeSlice(value.Type(), value.Len(), value.Len())
		for i := range value.Len() {
			copied.Index(i).Set(clone(value.Index(i), substitution))
		}
		return copied
	case reflect.Struct:
		// types embedded by value (StructType, PointerType, ...) substitute
		if value.Type().Implements(typeInterface) {
			if t, ok := value.Interface().(Type); ok {
				replaced := reflect.ValueOf(substitution.Apply(t))
				if replaced.Type() == value.Type() {
					return replaced
				}
			}
		}
		copied := reflect.New(value.Type()).Elem()
		copied.Set(value)
		for i := range value.NumField() {
			if copied.Field(i).CanSet() {
				copied.Field(i).Set(clone(value.Field(i), substitution))
			}
		}
		return copied
	}

	return value
}
