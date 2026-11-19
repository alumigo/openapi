package schema

func All() []Schema {

	return []Schema{
		NewStructDescription(),
		NewTime(),
		NewPointer(),
		NewArray(),
		NewBoolean(),
		NewFloat(),
		NewInteger(),
		NewInterface(),
		NewString(),
		NewMap(),
		NewSlice(),
		NewFile(),
		NewStruct(),
		NewStructDescription(),
	}
}
