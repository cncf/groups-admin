package main

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"main/groupsclient"
	"main/report"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
)

// filterSrcUserSubs takes a regular expression in re and returns an array of MemberInfo whose GroupName filed
// matches the regular expression in filter
func filterSrcUserSubs(re string, subs []groupsclient.MemberInfo) (int, []groupsclient.MemberInfo) {
	filteredList := make([]groupsclient.MemberInfo, 0)
	var subsRegExp = regexp.MustCompile(re)
	for _, sub := range subs {
		if subsRegExp.MatchString(sub.GroupName) {
			filteredList = append(filteredList, sub)
		}
	}
	return len(filteredList), filteredList
}

func main() {
	baseUrl := flag.String("baseUrl", "", "base url of the groups.io server")
	emailPtr := flag.String("srcEmail", "", "groups.io email of the source user")
	passwordPtr := flag.String("srcPass", "", "groups.io password of the source user")
	listFilterPtr := flag.String("filter", "", "RegEx to filter the lists of subscriptions that the command will work on")
	cmdPtr := flag.String("cmd", "members", "Can be one of: srcUserSubs, getUser, xferSubs, members, removeMember, groups, pendMsgs, settings, perms")
	destEmailPtr := flag.String("destEmail", "", "email of user who will acquire your subscriptions and permissions on groups.io")
	columnsPtr := flag.String("columns", "", "settings cmd: comma-separated settings keys to include, e.g. privacy,restricted; empty = all")
	outPtr := flag.String("out", "group-settings.csv", "settings cmd: output CSV file")

	flag.Parse()

	// Catch command-line mistakes before contacting groups.io, rather than after a long run.
	setFlags := map[string]bool{}
	flag.Visit(func(f *flag.Flag) { setFlags[f.Name] = true })
	opts := report.Options{
		Cmd:        *cmdPtr,
		Columns:    *columnsPtr,
		ColumnsSet: setFlags["columns"],
		OutSet:     setFlags["out"],
		Extra:      flag.Args(),
	}
	if err := opts.Validate(groupsclient.SettingsKeys()); err != nil {
		fmt.Fprintf(os.Stderr, "groups-admin: %v\n", err)
		os.Exit(2)
	}

	client := groupsclient.NewGroupsClient(*baseUrl)
	// Authenticate and get the token
	err := client.Authenticate(*emailPtr, *passwordPtr)
	if err != nil {
		fmt.Printf("main: client.Authenticate %+v", err)
		return
	}

	// Get user data associated with the user that we authorized the groups.io client.
	// For perms transfer this is the "source user", srcUser
	srcUser, err := client.GetAuthenticatedUser()
	if err != nil {
		fmt.Printf("main: Error getting user ID for %s: %v\n", *emailPtr, err)
		return
	}
	fmt.Printf("loggedInUser: %v-%v \n", srcUser.ID, srcUser.FullName)
	switch *cmdPtr {
	case "members":
		// Get the list of members where the existing user has Owner permissions
		srcUsersSubs, subscriptionCount, err := client.GetMemberInfoList()
		if err != nil {
			fmt.Printf("main: Error getting user groups for %s: %v\n", srcUser.FullName, err)
			return
		}

		if subscriptionCount == 0 {
			fmt.Printf("main: %s is not subscribed to any groups!\n", *emailPtr)
			return
		}
		fmt.Println("Writing report to members.psv")
		membershipReport(srcUsersSubs, client)
	case "srcUserSubs":
		// Get the list of subgroups where the existing user has Owner permissions
		srcUsersSubs, subscriptionCount, err := client.GetMemberInfoList()
		if err != nil {
			fmt.Printf("main: Error getting user groups for %s: %v\n", srcUser.FullName, err)
			return
		}

		if subscriptionCount == 0 {
			fmt.Printf("main: %s is not subscribed to any groups!\n", *emailPtr)
			return
		}
		if *listFilterPtr != "" {
			fmt.Printf("main: Getting user groups for %s: filtered by %s\n", srcUser.FullName, *listFilterPtr)
			filteredCount, filteredList := filterSrcUserSubs(*listFilterPtr, srcUsersSubs)
			fullSummaryReport(emailPtr, filteredCount, filteredList)
		} else {
			fullSummaryReport(emailPtr, subscriptionCount, srcUsersSubs)
		}
	case "getUser":
		if len(*destEmailPtr) > 9 {
			targetUser, err := client.SearchMemberDetails(*destEmailPtr)
			if err != nil {
				fmt.Printf("main: switch case %s: SearchMemberDetails(%s) returned %v\n", *cmdPtr, *destEmailPtr, err)
				return
			}
			userReport(targetUser)
		} else {
			fmt.Printf("main: switch case %s: --destEmail not specified.\n", *cmdPtr)
		}

	case "xferSubs":
		srcUsersSubs, subscriptionCount, err := client.GetMemberInfoList()

		if err != nil {
			fmt.Printf("main: xferSubs: Error getting user groups for %s: %v\n", srcUser.FullName, err)
			return
		}

		if subscriptionCount == 0 {
			fmt.Printf("main: xferSubs: %s is not subscribed to any groups!\n", *emailPtr)
			return
		}
		targetUser, err := client.SearchMemberDetails(*destEmailPtr)
		if err != nil {
			fmt.Printf("main: xferSubs: Error running %s: %v\n", *cmdPtr, err)
			return
		}
		if *listFilterPtr != "" {
			fmt.Printf("main: xferSubs: Getting user groups for %s: filtered by %s\n", srcUser.FullName, *listFilterPtr)
			filteredCount, filteredList := filterSrcUserSubs(*listFilterPtr, srcUsersSubs)
			targetUserSubs, err := client.GrantOwnerPermsToGroupMember(*targetUser, filteredList)
			if err != nil {
				fmt.Printf("main: xferSubs: Error granting owner perms from %s to : filtered by %s %+v \n", srcUser.FullName, *targetUser, err)
			}
			fmt.Printf("main: xferSubs: targetUser %s should be an OWNER on %d namely \n %+v\n", *targetUser, filteredCount, targetUserSubs)
		} else {
			targetUserSubs, err := client.GrantOwnerPermsToGroupMember(*targetUser, srcUsersSubs)
			if err != nil {
				fmt.Printf("Error running client.GrantOwnerPermsToGroupMember(%s, %s): %v\n", *targetUser, srcUsersSubs, err)
				return
			}
			fmt.Printf("targetUserSubs %+v\n", targetUserSubs)
		}

	case "pendMsgs":

		pendingMessages, count, err := client.GetPendingMsgList()
		if err != nil {
			fmt.Printf("groups-admin: Error returned by client.GetPendingMsgList(): %v \n", err)
			return
		}
		fmt.Printf("pendMsgs: found %d ON MAIN GROUP\n", count)

		//targetUserSubs, err := client.ReleasePendingEmail(listIds, allowedEmail)
		for i, pendingMessage := range pendingMessages {
			fmt.Printf("pendMsgs: %d, from: %+v, subject: %s\n", i, pendingMessage.Sender, pendingMessage.Subject)
		}
	case "removeMember":
		srcUsersSubs, subscriptionCount, err := client.GetMemberInfoList()

		if err != nil {
			fmt.Printf("main: xferSubs: Error getting user groups for %s: %v\n", srcUser.FullName, err)
			return
		}

		if subscriptionCount == 0 {
			fmt.Printf("main: xferSubs: %s is not subscribed to any groups!\n", *emailPtr)
			return
		}
		targetUser, err := client.SearchMemberDetails(*destEmailPtr)
		if err != nil {
			fmt.Printf("main: xferSubs: Error running %s: %v\n", *cmdPtr, err)
			return
		}
		if *listFilterPtr != "" {
			fmt.Printf("main: xferSubs: Getting user groups for %s: filtered by %s\n", srcUser.FullName, *listFilterPtr)
			_, filteredList := filterSrcUserSubs(*listFilterPtr, srcUsersSubs)
			removedCount, removedGroups, err := client.RemoveFromGroups(*targetUser, filteredList)
			if err != nil {
				fmt.Printf("main: removeMember: partial failure removing %s: %v\n", targetUser.FullName, err)
			}
			fmt.Printf("main: removeMember: %s removed from %d groups (filtered): %s\n", *targetUser, removedCount, strings.Join(removedGroups, ", "))
		} else {
			removedCount, removedGroups, err := client.RemoveFromGroups(*targetUser, srcUsersSubs)
			if err != nil {
				fmt.Printf("main: removeMember: partial failure removing %s: %v\n", targetUser.FullName, err)
			}
			fmt.Printf("main: removeMember: %s removed from %d groups: %s\n", *targetUser, removedCount, strings.Join(removedGroups, ", "))
		}
	case "settings":
		// Build a CSV of group settings for the user's subscriptions (optionally filtered).
		srcUsersSubs, subscriptionCount, err := client.GetMemberInfoList()
		if err != nil {
			fmt.Printf("main: settings: error getting user groups for %s: %v\n", srcUser.FullName, err)
			return
		}

		if subscriptionCount == 0 {
			fmt.Printf("main: settings: %s is not subscribed to any groups!\n", *emailPtr)
			return
		}

		var groups []groupsclient.MemberInfo
		if *listFilterPtr != "" {
			fmt.Printf("main: settings: groups filtered by %s\n", *listFilterPtr)
			_, groups = filterSrcUserSubs(*listFilterPtr, srcUsersSubs)
			if len(groups) == 0 {
				fmt.Printf("main: settings: no groups matched filter %s\n", *listFilterPtr)
				return
			}
		} else {
			groups = srcUsersSubs
		}

		type groupSettings struct {
			name     string
			settings map[string]interface{}
		}

		keySet := make(map[string]struct{})
		rows := make([]groupSettings, 0, len(groups))

		for _, subscription := range groups {
			gs, err := client.GetGroupSettings(subscription.GroupName, subscription.GroupID)
			if err != nil {
				fmt.Printf("main: settings: error fetching settings for %s: %v\n", subscription.GroupName, err)
				continue
			}

			b, err := json.Marshal(gs)
			if err != nil {
				fmt.Printf("main: settings: marshal error for %s: %v\n", subscription.GroupName, err)
				continue
			}

			var m map[string]interface{}
			if err := json.Unmarshal(b, &m); err != nil {
				fmt.Printf("main: settings: unmarshal error for %s: %v\n", subscription.GroupName, err)
				continue
			}

			rows = append(rows, groupSettings{
				name:     subscription.GroupName,
				settings: m,
			})
			for k := range m {
				keySet[k] = struct{}{}
			}
		}

		if len(rows) == 0 {
			fmt.Printf("main: settings: no group settings retrieved\n")
			return
		}

		keys, err := report.SelectColumns(slices.Sorted(maps.Keys(keySet)), *columnsPtr)
		if err != nil {
			fmt.Printf("main: settings: %v\n", err)
			return
		}
		header := append([]string{"list"}, keys...)

		file, err := os.Create(*outPtr)
		if err != nil {
			fmt.Printf("main: settings: unable to create %s: %v\n", *outPtr, err)
			return
		}
		defer file.Close()

		writer := csv.NewWriter(file)
		if err := writer.Write(header); err != nil {
			fmt.Printf("main: settings: write header error: %v\n", err)
			return
		}

		for _, row := range rows {
			record := make([]string, 0, len(header))
			record = append(record, row.name)
			for _, key := range keys {
				record = append(record, valueToStringCSV(row.settings[key]))
			}
			if err := writer.Write(record); err != nil {
				fmt.Printf("main: settings: write row error for %s: %v\n", row.name, err)
				return
			}
		}

		writer.Flush()
		if err := writer.Error(); err != nil {
			fmt.Printf("main: settings: flush error: %v\n", err)
			return
		}

		fmt.Printf("main: settings: wrote %d groups with %d settings columns to %s\n", len(rows), len(keys), *outPtr)
	case "perms":
		// Build a CSV focused only on the perms JSON object.
		srcUsersSubs, subscriptionCount, err := client.GetMemberInfoList()
		if err != nil {
			fmt.Printf("main: perms: error getting user groups for %s: %v\n", srcUser.FullName, err)
			return
		}

		if subscriptionCount == 0 {
			fmt.Printf("main: perms: %s is not subscribed to any groups!\n", *emailPtr)
			return
		}

		var groups []groupsclient.MemberInfo
		if *listFilterPtr != "" {
			fmt.Printf("main: perms: groups filtered by %s\n", *listFilterPtr)
			_, groups = filterSrcUserSubs(*listFilterPtr, srcUsersSubs)
			if len(groups) == 0 {
				fmt.Printf("main: perms: no groups matched filter %s\n", *listFilterPtr)
				return
			}
		} else {
			groups = srcUsersSubs
		}

		type permsRow struct {
			name  string
			perms map[string]interface{}
		}

		keySet := make(map[string]struct{})
		rows := make([]permsRow, 0, len(groups))

		for _, subscription := range groups {
			gs, err := client.GetGroupSettings(subscription.GroupName, subscription.GroupID)
			if err != nil {
				fmt.Printf("main: perms: error fetching settings for %s: %v\n", subscription.GroupName, err)
				continue
			}

			jb, err := json.Marshal(gs.Perms)
			if err != nil {
				fmt.Printf("main: perms: marshal perms error for %s: %v\n", subscription.GroupName, err)
				continue
			}

			var m map[string]interface{}
			if err := json.Unmarshal(jb, &m); err != nil {
				fmt.Printf("main: perms: unmarshal perms error for %s: %v\n", subscription.GroupName, err)
				continue
			}

			rows = append(rows, permsRow{
				name:  subscription.GroupName,
				perms: m,
			})
			for k := range m {
				keySet[k] = struct{}{}
			}
		}

		if len(rows) == 0 {
			fmt.Printf("main: perms: no permissions retrieved\n")
			return
		}

		permKeys := slices.Sorted(maps.Keys(keySet))
		header := make([]string, 0, len(permKeys)+2)
		header = append(header, "list")
		header = append(header, "Permissions ->")
		header = append(header, permKeys...)

		file, err := os.Create("group-perms.csv")
		if err != nil {
			fmt.Printf("main: perms: unable to create group-perms.csv: %v\n", err)
			return
		}
		defer file.Close()

		writer := csv.NewWriter(file)
		if err := writer.Write(header); err != nil {
			fmt.Printf("main: perms: write header error: %v\n", err)
			return
		}

		for _, row := range rows {
			record := make([]string, 0, len(header))
			record = append(record, row.name, "")
			for _, key := range permKeys {
				record = append(record, valueToStringCSV(row.perms[key]))
			}
			if err := writer.Write(record); err != nil {
				fmt.Printf("main: perms: write row error for %s: %v\n", row.name, err)
				return
			}
		}

		writer.Flush()
		if err := writer.Error(); err != nil {
			fmt.Printf("main: perms: flush error: %v\n", err)
			return
		}

		fmt.Printf("main: perms: wrote %d groups with %d perms columns to group-perms.csv\n", len(rows), len(permKeys))
	default:
		fmt.Printf("main.go: unknown sub command %s\n", *cmdPtr)
	}
}
func membershipReport(subs []groupsclient.MemberInfo, client *groupsclient.GroupsClient) {
	// Open or create members.psv for writing (overwrite file)
	file, err := os.Create("members.psv")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create members.psv: %v\n", err)
		return
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	defer writer.Flush()

	for _, sub := range subs {
		fmt.Fprintf(os.Stderr, "%s - %+v\n", sub.GroupName, sub.Perms)
		if sub.Perms.ManageMembers != true {
			fmt.Fprintf(os.Stderr, "%s - you are subscribed but have no ManageMember permission", sub.GroupName)
		} else {
			members, err := client.GetMembers(sub.GroupID)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error getting membership list for %s. Error: %v\n", sub.GroupName, err)
				continue
			}
			for _, member := range members {
				fullName := member.FullName
				if fullName == "" {
					fullName = "name missing"
				}
				// Write pipe-separated line to file
				line := fmt.Sprintf("%s | %s | %s\n", sub.NiceGroupName, fullName, member.Email)
				if _, err := writer.WriteString(line); err != nil {
					fmt.Fprintf(os.Stderr, "Failed to write member line for %s: %v\n", member.Email, err)
				}
			}
		}
	}
}

// valueToStringCSV mirrors groupsclient.valueToString for CSV output.
func valueToStringCSV(val interface{}) string {
	switch v := val.(type) {
	case string:
		return v
	case bool:
		if v {
			return "true"
		}
		return "false"
	case float64:
		if v == float64(int(v)) {
			return fmt.Sprintf("%d", int(v))
		}
		return fmt.Sprintf("%g", v)
	case nil:
		return ""
	default:
		jb, err := json.Marshal(v)
		if err != nil {
			return ""
		}
		return string(jb)
	}
}

func userReport(u interface{}) {
	fmt.Printf("User is %+v\n", u)
}

// fullSummaryReport reports on the logged-in user, showing their email, subs count and a list of their subscriptions
func fullSummaryReport(emailPtr *string, subscriptionCount int, loggedInUsersSubs []groupsclient.MemberInfo) {
	fmt.Printf("%s is subscribed to %d groups, they are...\n", *emailPtr, subscriptionCount)
	for _, sub := range loggedInUsersSubs {
		fmt.Printf("%s, %s \n", strings.ReplaceAll(sub.NiceGroupName, "CNCF |", "")+"@lists.cncf.io", sub.ModStatus)
	}
	fmt.Printf("%d lists\n", subscriptionCount)
}

// ContinuePrompt asks if user wants to continue
// if user enters y just return
// if user presses enter or n ir N then calls os.Exit(1)
func ContinuePrompt() {
	ok := YesNoPrompt("Do you want to continue? Defaults to No: [y/n] : ", false)
	if ok {
		fmt.Println("Continuing ...")
	} else {
		fmt.Println("Exiting ...")
		os.Exit(1)
	}
}

// YesNoPrompt asks yes/no questions using the label.
func YesNoPrompt(label string, def bool) bool {
	choices := "Y/n"
	if !def {
		choices = "y/N"
	}

	r := bufio.NewReader(os.Stdin)
	var s string

	for {
		fmt.Printf("%s (%s) ", label, choices)
		s, _ = r.ReadString('\n')
		s = strings.TrimSpace(s)
		if s == "" {
			return def
		}
		s = strings.ToLower(s)
		if s == "y" || s == "yes" {
			return true
		}
		if s == "n" || s == "no" {
			return false
		}
	}
}
