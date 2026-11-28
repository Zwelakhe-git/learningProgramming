hi everyone. today we will be looking at how you can attach a middleware to your clients' requests.
as an example we will be looking at attaching an authorization middleware.

what we will learn today:
- how to attach a key-value to the request context
- the function definition of a middleware (argument and return value types)

```golang
// middleware/auth.go
package middleware

import (
	"net/http"
	"strings"
	"server/auth"
	"context"
)
type ctxKey string
const userIDKey ctxKey = "userID"

func UserID(ctx context.Context) (int, bool){
	id, ok := ctx.Value(userIDKey).(int)
	return id, ok
}

func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){
		header := r.Header.Get("Authorization")
		token,found := strings.CutPrefix(header, "Bearer ")

		if token == "" || !found {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		userID, err := auth.VerifyToken(token)

		if err != nil {
			http.Error(w, "Server error", http.StatusInternalServerError)
			return
		}
		ctx := context.WithValue(r.Context(), userIDKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
	

}
```

the middleware takes the actual handler of the request as "next", and it returns it in case whatever check we make was successful. in this example we check if the user put the "Authorization" header in their request, and attached the authentication token. if not the we throw him a 401 and the actual request handler is never called. if the verification fails we also throw a 401, otherwise we attach the "userID" to the request context and it can be used by any handler during the session.
after attaching the id we call the actual handler, the request is with the updated context.
we created the ctxKey custom type and note it isnt exported because we intend to only use it inside this module.

the UserID function is what we will be using in handlers to get the user id from the context. its importand that we define it in this file to get access to the userIDKey constant since it is not exported. `ctx.Value` returns `any` and `.(int)` converts that to a number. `ok` will be false if this type assertion fails, so we can check whether the context has the id or not and throw a 401.
