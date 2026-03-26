package basic

type User struct {
	Name string
	Age  int
}

func allFieldsSet() {
	// fieldenforcer:enable
	_ = User{
		Name: "Alice",
		Age:  30,
	}
}

func missingAge() {
	// fieldenforcer:enable
	_ = User{ // want `struct literal missing field "Age"`
		Name: "Alice",
	}
}

func missingAll() {
	// fieldenforcer:enable
	_ = User{} // want `struct literal missing field "Name"` `struct literal missing field "Age"`
}

func noAnnotation() {
	_ = User{
		Name: "Alice",
	}
}

func withPointerOk() {
	// fieldenforcer:enable
	_ = &User{
		Name: "Alice",
		Age:  30,
	}
}

func withPointerMissing() {
	// fieldenforcer:enable
	_ = &User{ // want `struct literal missing field "Age"`
		Name: "Alice",
	}
}

func withVarDeclOk() {
	// fieldenforcer:enable
	var user = User{
		Name: "Alice",
		Age:  30,
	}
	_ = user
}

func withVarDeclMissing() {
	// fieldenforcer:enable
	var user = User{ // want `struct literal missing field "Age"`
		Name: "Alice",
	}
	_ = user
}
