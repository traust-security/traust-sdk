package ops

import (
	"reflect"
	"testing"

	"github.com/traust-security/traust-sdk/go/v1/traust"
)

// Every pointer field of a regenerated RunOrder is deep-copied, so a held order
// never shares memory with the caller's (the component target fields included).
func TestCopyOrderDeepCopiesEveryPointerField(t *testing.T) {
	var order traust.RunOrder
	value := reflect.ValueOf(&order).Elem()
	for i := 0; i < value.NumField(); i++ {
		field := value.Field(i)
		if field.Kind() == reflect.Pointer {
			field.Set(reflect.New(field.Type().Elem()))
		}
	}
	copied := reflect.ValueOf(copyOrder(order))
	for i := 0; i < value.NumField(); i++ {
		name := value.Type().Field(i).Name
		if value.Field(i).Kind() != reflect.Pointer {
			continue
		}
		if copied.Field(i).IsNil() {
			t.Errorf("copyOrder dropped %s", name)
			continue
		}
		if copied.Field(i).Pointer() == value.Field(i).Pointer() {
			t.Errorf("copyOrder shares %s with the original", name)
		}
	}
	for _, name := range []string{"TargetPurl", "TargetSha", "TargetModulePath"} {
		if _, ok := value.Type().FieldByName(name); !ok {
			t.Errorf("regenerated RunOrder lacks %s", name)
		}
	}
}

// An absent optional field stays absent: copying never invents a zero value
// (an unknown component target must stay nil, not become "").
func TestCopyOrderKeepsAbsentPointerFieldsNil(t *testing.T) {
	copied := reflect.ValueOf(copyOrder(traust.RunOrder{}))
	for i := 0; i < copied.NumField(); i++ {
		field := copied.Field(i)
		if field.Kind() == reflect.Pointer && !field.IsNil() {
			t.Errorf("copyOrder invented a value for absent %s", copied.Type().Field(i).Name)
		}
	}
}
