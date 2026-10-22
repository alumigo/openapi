package schema

func Default2(fileFormat string) []Schema {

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
		//NewStruct(),
		//NewFile(fileFormat),
		NewStruct(),
		NewStructDescription(),
	}
}
