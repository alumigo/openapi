package reflection_resolver

func Default(fileFormat string) Resolvers {

	return Resolvers{
		Number,
		Array,
		Boolean,
		Integer,
		String,
		File(fileFormat),
		Time,
		Object,
	}
}
