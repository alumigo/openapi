package resolver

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

func Default2(fileFormat string) Resolver {

	return Resolvers2{
		NewPointer(),
		NewArray(),
		NewBoolean(),
		NewFloat(),
		NewInteger(),
		NewInterface(),
		NewString2(),
		NewMap(),
		NewSlice2(),
		NewTime2(),
		NewStruct2(),
		NewFile(fileFormat),
	}
}
