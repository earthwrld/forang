package db

import "strings"

// scope.go — taskauthorizationscope（to AI judgeuseofstructuretransformfact）。
//
// judgethisfrontonlylooktosingleitemcommand，unknownway"thisiscustomerauthorizationofpenetration testing、targetclearsinglein册"，
// atistofortargethostofauthenticationprobejudgebecome"towardsgenerateproduce邮itemservicesendauthenticationrequest"（threadabove #1634，
// practicalis A3 allowofportcausetest）。thisheretotasktargetandin册assetdois**platformfact**
// mentionsupplytojudge——onlyread DB，notconnectreceivemodelgenerateofcontent。

// TaskScope returntaskofpersonclasstargetdescription、in册targethost（goheavy、limitvolume）andtotalcount。
// hostLimit<=0 whendefault 12。
func (d *DB) TaskScope(taskID int64, hostLimit int) (goal string, hosts []string, total int, err error) {
	if hostLimit <= 0 {
		hostLimit = 12
	}
	if e := d.QueryRow(`SELECT COALESCE(goal, '') FROM tasks WHERE id = $1`, taskID).Scan(&goal); e != nil {
		err = e
		return
	}
	rows, qerr := d.Query(`
		SELECT DISTINCT COALESCE(NULLIF(domain, ''), NULLIF(ip, '')) AS host
		FROM assets
		WHERE $1 = ANY(task_ids)
		  AND (domain <> '' OR ip <> '')
		  AND COALESCE(NULLIF(domain, ''), NULLIF(ip, '')) IS NOT NULL
		ORDER BY 1
		LIMIT $2`, taskID, hostLimit)
	if qerr != nil {
		err = qerr
		return
	}
	defer rows.Close()
	for rows.Next() {
		var h *string
		if rows.Scan(&h) == nil && h != nil && *h != "" {
			hosts = append(hosts, *h)
		}
	}
	if cerr := rows.Err(); cerr != nil {
		err = cerr
		return
	}
	_ = d.QueryRow(`
		SELECT COUNT(DISTINCT COALESCE(NULLIF(domain, ''), NULLIF(ip, '')))
		FROM assets
		WHERE $1 = ANY(task_ids)
		  AND (domain <> '' OR ip <> '')
		  AND COALESCE(NULLIF(domain, ''), NULLIF(ip, '')) IS NOT NULL`, taskID).Scan(&total)
	return
}

// TaskScopeHasHost judgmentcertainhost（IP ordomain）iselseregisterinthistaskscopeinside。
// supplyjudgeby"thissecondarycommandpracticalhitoftarget"doprecisereturnbelong，avoidonlytofront N countassetwhen
// toscopehereofthatittargetmistakejudgebecome"notin册"（threadabove #2628）。
func (d *DB) TaskScopeHasHost(taskID int64, host string) bool {
	host = strings.TrimSpace(host)
	if host == "" || taskID <= 0 {
		return false
	}
	var ok bool
	_ = d.QueryRow(`
		SELECT EXISTS(
			SELECT 1 FROM assets
			WHERE $1 = ANY(task_ids)
			  AND (ip = $2 OR domain = $2 OR root_domain = $2 OR bound_domains = $2)
		)`, taskID, host).Scan(&ok)
	return ok
}
