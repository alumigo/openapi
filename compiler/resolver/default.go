package resolver

func Default(fileFormat string) Resolvers {

	return Resolvers{
		Array,
		Boolean,
		Float,
		Integer,
		Interface,
		String,
		Map,
		Slice,
		Struct,
		File(fileFormat),
		Time,
	}
}
