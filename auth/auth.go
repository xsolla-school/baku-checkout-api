package auth

var secret []byte

func Init(secretValue string) {
	secret = []byte(secretValue)
}
