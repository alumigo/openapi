package schema

func Default(fileFormat string) []Schema {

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
		// TODO RE ENABLE
		//NewFile(fileFormat),
		NewStruct(),
		NewStructDescription(),
	}
}
