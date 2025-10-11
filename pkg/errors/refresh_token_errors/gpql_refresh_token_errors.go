package refreshtoken_errors

import (
	"net/http"

	"github.com/MamangRust/pointofsalegraphql/internal/domain/response"
)

var ErrGraphqlRefreshToken = response.NewGraphqlError("error", "refresh token failed", int(http.StatusUnauthorized))
