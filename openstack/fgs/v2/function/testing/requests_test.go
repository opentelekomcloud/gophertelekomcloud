package testing

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/opentelekomcloud/gophertelekomcloud/openstack/fgs/v2/function"
	th "github.com/opentelekomcloud/gophertelekomcloud/testhelper"
	"github.com/opentelekomcloud/gophertelekomcloud/testhelper/client"
)

const funcUrn = "urn:fss:eu-de:0123456789abcdef:function:default:test"

func TestUpdateMaxInstancesSendsZero(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	th.Mux.HandleFunc("/fgs/functions/"+funcUrn+"/config-max-instance", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "PUT")
		th.TestJSONRequest(t, r, `{"max_instance_num": 0}`)

		w.Header().Add("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprint(w, `{"func_urn": "`+funcUrn+`", "strategy_config": {"concurrency": 0, "concurrent_num": 1}}`)
	})

	res, err := function.UpdateMaxInstances(client.ServiceClient(), function.UpdateFuncInstancesOpts{
		FuncUrn:        funcUrn,
		MaxInstanceNum: 0,
	})
	th.AssertNoErr(t, err)
	th.AssertEquals(t, 0, *res.StrategyConfig.Concurrency)
}
