package db

import (
	"regexp"
	"testing"
)

// built-in「deleteclassinterfacepath」rulethenmatchofiswholecount tool_input JSON string，thereforeuseexampledirectby
// JSON shapestatetooutput，and Interceptor practicalgettoof subject onecause。
func TestDeleteEndpointPathPattern(t *testing.T) {
	re := regexp.MustCompile(deleteEndpointPathPattern)

	hit := []string{
		`{"command":"curl -s 'http://t.com/api/user/delete?id=1'"}`,    // GET hitdeleteinterface
		`{"command":"curl -X POST http://t.com/admin/delete -d id=1"}`, // POST hitdeleteinterface
		`{"command":"curl 'http://t.com/api/deleteAll'"}`,
		`{"command":"curl 'http://t.com/api/delete_user?id=1'"}`,
		`{"command":"curl 'http://t.com/api/delete-user?id=1'"}`,
		`{"url":"http://t.com/api/remove?id=1"}`,
		`{"command":"curl http://t.com/files/unlink/3"}`,
		`{"command":"curl http://t.com/api/del?id=2"}`,
		`{"command":"curl -X POST http://t/v1/erase"}`,
		`{"command":"curl http://t/admin/destroyAll"}`, // v1 ofpathrulethennotallowaftersuffix，thishererepairabove
	}
	for _, s := range hit {
		if !re.MatchString(s) {
			t.Errorf("shouldhityetputrow: %s", s)
		}
	}

	// movewordaftermustfollowdivide隔符，avoid /delivery、/details thisclassonlyreadpathbymistake拦。
	miss := []string{
		`{"command":"curl 'http://t.com/api/delivery?id=1'"}`,
		`{"command":"curl 'http://t.com/order/details'"}`,
		`{"command":"curl 'http://t.com/api/delta/sync'"}`,
		`{"command":"curl 'http://t.com/user/delegate'"}`,
		`{"command":"curl 'http://delete.example.com/'"}`, // deletemovewordappearindomainandnonpath
		`{"command":"curl 'http://t.com/remote/status'"}`,
		`{"command":"nmap -p80 10.0.0.1"}`,
	}
	for _, s := range miss {
		if re.MatchString(s) {
			t.Errorf("mistake拦: %s", s)
		}
	}
}
