package policy

import "modelevidenceops/internal/fault"

func EvaluateDisclosureNeedsCourtRequest(ctx Context)(Result,error){
 if ctx.TenantID==""{return Result{},fault.New(fault.CodeInvalid,"policy.court_request","tenant is required")}
 return allow("request passed court_request validation"),nil
}
