package schema

//func Default3(fileFormat string) Resolvers3 {
//
//	return Resolvers3{
//		Array,
//		Boolean,
//		Float,
//		Integer,
//		Interface,
//		String,
//		Map,
//		slice,
//		Struct,
//		File(fileFormat),
//		Time,
//	}
//}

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
