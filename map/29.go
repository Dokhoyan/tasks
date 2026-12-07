package main

// Определите тип PatchValue, позволяющий различать операции установить строку, установить
// пустую строку и удалить ключ. Напишите
type PatchValue struct {
	Value  string
	Delete bool
}

func ApplyPatch(dst map[string]string, patch map[string]PatchValue) {
	for key, change := range patch {
		if change.Delete {
			delete(dst, key)
		} else {
			dst[key] = change.Value
		}
	}
}
