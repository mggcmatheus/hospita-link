package auth

import (
	"errors"
	"strings"

	"github.com/labstack/echo/v4"
)

// ContextKey é uma chave para armazenar informações de autenticação no contexto
type ContextKey string

const (
	// ContextKeyUsuario é a chave para armazenar o ID do usuário no contexto
	ContextKeyUsuario ContextKey = "usuario_id"
)

var (
	// ErrTokenAusente é retornado quando o token não é fornecido
	ErrTokenAusente = errors.New("token de autenticação não fornecido")
	// ErrTokenInvalido é retornado quando o token é inválido
	ErrTokenInvalido = errors.New("token de autenticação inválido")
)

// MiddlewareAutenticacao é um middleware básico de autenticação
// Por enquanto, é uma implementação básica que pode ser expandida no futuro
// para incluir JWT ou outras formas de autenticação
func MiddlewareAutenticacao() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Por enquanto, o middleware permite todas as requisições
			// Em produção, isso deve ser implementado com JWT ou outra forma de autenticação
			// TODO: Implementar validação de token JWT

			// Verificar se há um token no header Authorization
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader != "" {
				// Extrair token do formato "Bearer <token>"
				parts := strings.Split(authHeader, " ")
				if len(parts) == 2 && parts[0] == "Bearer" {
					token := parts[1]
					// Por enquanto, apenas armazenamos o token no contexto
					// Em produção, validar o token JWT aqui
					c.Set(string(ContextKeyUsuario), token)
				}
			}

			return next(c)
		}
	}
}

// ObterUsuarioID retorna o ID do usuário do contexto
func ObterUsuarioID(c echo.Context) (int, error) {
	usuarioID, ok := c.Get(string(ContextKeyUsuario)).(int)
	if !ok {
		return 0, ErrTokenInvalido
	}
	return usuarioID, nil
}

// RequerAutenticacao é um middleware que requer autenticação
// Por enquanto, permite todas as requisições, mas pode ser expandido
func RequerAutenticacao() echo.MiddlewareFunc {
	return MiddlewareAutenticacao()
}
