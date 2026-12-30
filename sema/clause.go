package sema

// MemberClause is the LRM clause on the members and methods of a value of
// type t, for a diagnostic about one that it does not have or that is misused.
func MemberClause(t Type) string {
	switch Resolve(t).(type) {
	case *Class:
		return "8.5, 8.6"
	case *Struct:
		return "7.2"
	case *Union:
		return "7.3"
	case *Enum:
		return "6.19.5"
	case *DynamicArray:
		return "7.5, 7.12"
	case *Queue:
		return "7.10, 7.12"
	case *AssocArray:
		return "7.9, 7.12"
	case *UnpackedArray, *PackedArray:
		return "7.12"
	}
	switch Resolve(t) {
	case String:
		return "6.16"
	case Event:
		return "15.5"
	}
	return "23.7"
}

// The clause of each built-in method that has one of its own.
var (
	stringMethodClauses = map[string]string{
		"len": "6.16.1", "putc": "6.16.2", "getc": "6.16.3", "toupper": "6.16.4", "tolower": "6.16.5",
		"compare": "6.16.6", "icompare": "6.16.7", "substr": "6.16.8", "atoi": "6.16.9", "atohex": "6.16.9",
		"atooct": "6.16.9", "atobin": "6.16.9", "atoreal": "6.16.10", "itoa": "6.16.11", "hextoa": "6.16.12",
		"octtoa": "6.16.13", "bintoa": "6.16.14", "realtoa": "6.16.15",
	}
	enumMethodClauses = map[string]string{
		"first": "6.19.5.1", "last": "6.19.5.2", "next": "6.19.5.3", "prev": "6.19.5.4", "num": "6.19.5.5",
		"name": "6.19.5.6",
	}
	assocMethodClauses = map[string]string{
		"num": "7.9.1", "size": "7.9.1", "delete": "7.9.2", "exists": "7.9.3", "first": "7.9.4",
		"last": "7.9.5", "next": "7.9.6", "prev": "7.9.7",
	}
	queueMethodClauses = map[string]string{
		"size": "7.10.2.1", "insert": "7.10.2.2", "delete": "7.10.2.3", "pop_front": "7.10.2.4",
		"pop_back": "7.10.2.5", "push_front": "7.10.2.6", "push_back": "7.10.2.7",
	}
	dynamicMethodClauses = map[string]string{"size": "7.5.2", "delete": "7.5.3"}
	classMethodClauses   = map[string]string{
		"randomize": "18.6.1", "rand_mode": "18.8", "constraint_mode": "18.9", "srandom": "18.13.3",
		"get_randstate": "18.13.4", "set_randstate": "18.13.5",
	}
)

// methodClause is the LRM clause that defines the built-in method name of a
// value of type t, or MemberClause(t) for a method with none of its own.
func methodClause(t Type, name string) string {
	var table map[string]string
	switch Resolve(t).(type) {
	case *Class:
		table = classMethodClauses
	case *Enum:
		table = enumMethodClauses
	case *DynamicArray:
		table = dynamicMethodClauses
	case *Queue:
		table = queueMethodClauses
	case *AssocArray:
		table = assocMethodClauses
	default:
		if Resolve(t) == String {
			table = stringMethodClauses
		}
	}
	if c, ok := table[name]; ok {
		return c
	}
	return MemberClause(t)
}

// The clause of each system function whose arguments are counted.
var systemClauses = map[string]string{
	"$signed": "11.7", "$unsigned": "11.7", "$itor": "20.5", "$rtoi": "20.5", "$clog2": "20.8.1",
	"$realtobits": "20.5", "$bitstoreal": "20.5", "$shortrealtobits": "20.5", "$bitstoshortreal": "20.5",
	"$sqrt": "20.8.2", "$ln": "20.8.2", "$log10": "20.8.2", "$exp": "20.8.2", "$floor": "20.8.2",
	"$ceil": "20.8.2", "$sin": "20.8.2", "$cos": "20.8.2", "$tan": "20.8.2", "$pow": "20.8.2",
	"$asin": "20.8.2", "$acos": "20.8.2", "$atan": "20.8.2", "$atan2": "20.8.2", "$hypot": "20.8.2",
	"$sinh": "20.8.2", "$cosh": "20.8.2", "$tanh": "20.8.2", "$asinh": "20.8.2", "$acosh": "20.8.2", "$atanh": "20.8.2",
	"$bits": "20.6.2", "$typename": "20.6.1", "$dimensions": "20.7",
	"$unpacked_dimensions": "20.7", "$size": "20.7", "$left": "20.7", "$right": "20.7", "$low": "20.7",
	"$high": "20.7", "$increment": "20.7", "$countbits": "20.9", "$countones": "20.9", "$onehot": "20.9",
	"$onehot0": "20.9", "$isunknown": "20.9", "$urandom": "18.13.1", "$urandom_range": "18.13.2",
	"$random": "20.14.1", "$cast": "6.24.2", "$rose": "16.9.3", "$fell": "16.9.3", "$stable": "16.9.3",
	"$changed": "16.9.3", "$sampled": "16.9.3", "$past": "16.9.3", "$fopen": "21.3.1",
	"$value$plusargs": "21.6", "$test$plusargs": "21.6", "$sdf_annotate": "32.9", "$time": "20.3.1",
	"$stime": "20.3.2", "$realtime": "20.3.3", "$finish": "20.2", "$stop": "20.2", "$exit": "20.2",
}

// systemClause is the LRM clause that defines the system function name.
func systemClause(name string) string {
	if c, ok := systemClauses[name]; ok {
		return c
	}
	return "20.1"
}

// CastClause is the LRM clause that requires a cast to assign to a value of
// type target: the rule of an enum, string or class handle, or else cast
// compatibility.
func CastClause(target Type) string {
	switch Resolve(target).(type) {
	case *Enum:
		return "6.19.3"
	case *Class:
		return "8.16"
	}
	if Resolve(target) == String {
		return "6.16"
	}
	return "6.22.4"
}

// AssignClause is the LRM clause that rules out assigning a value of type
// source to one of type target: the rule of the kind of type involved, or
// else assignment compatibility.
func AssignClause(target, source Type) string {
	if Resolve(source) == Void {
		return "13.4.1"
	}
	for _, t := range []Type{Resolve(target), Resolve(source)} {
		switch t.(type) {
		case *AssocArray:
			return "7.9.9"
		case *UnpackedArray, *DynamicArray, *Queue:
			return "7.6"
		case *Class:
			return "8.14"
		case *VirtualInterface:
			return "25.9"
		}
		switch t {
		case Chandle:
			return "6.14"
		case Event:
			return "6.17"
		}
	}
	return "6.22.3"
}
