package meta

//
//type Metas []Meta
//
//func NewMetasFromAny(values map[any]any) Metas {
//
//	meta := make(Metas, len(values))
//
//	for _, v := range values {
//
//		switch val := v.(type) {
//		case Meta:
//			meta = append(meta, val)
//		case Metas:
//			meta = append(meta, val...)
//		case *Metas:
//			meta = append(meta, *val...)
//
//		}
//
//	}
//
//	return meta
//}
//
//func (this Metas) Call(any any) {
//
//	for _, meta := range this {
//		meta(any)
//	}
//}
