package jwt_encryption

/**
@Description:
@Author: MingQun Zhang
@Date: 2022/11/24
**/
import (
	"github.com/golang-jwt/jwt/v4"
)

// JwtEncode
// @Description:
// @since 2022-11-24 15:38:45
func JwtEncode(claims jwt.MapClaims, salt string) (string, error) {

	encoder := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token, err := encoder.SignedString([]byte(salt))

	return token, err
}

// JwtDecode
// @Description:
// @since 2022-11-24 15:38:47
func JwtDecode(tokenString, salt string) (jwt.MapClaims, error) {

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(salt), nil
	})
	if err != nil {
		return nil, err
	}

	return token.Claims.(jwt.MapClaims), nil
}
