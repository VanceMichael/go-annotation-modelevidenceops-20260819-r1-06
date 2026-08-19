package policy

func EvaluateDisclosureNeedsCourtRequest(ctx Context) (Result, error) {
	contract := newDecisionContract(ctx, "court_request")
	contract.RequireTenant()
	contract.RejectWhen(!ctx.Flags["court_request_valid"], "court_request precondition failed")
	return contract.Result()
}
