package execctx

type Result struct {
	Code int
	Exit bool
}

func Success() Result { return Result{Code: 0} }

func Failure(code int) Result { return Result{Code: code} }

func ExitWith(code int) Result { return Result{Code: code, Exit: true} }
